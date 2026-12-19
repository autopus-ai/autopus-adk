package cli

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// recordReviews counts the finished reviews the observation read into the
// field metrics. Counting never fails the observation.
func recordReviews(dir string, s harnessfb.Session) {
	if len(s.Reviewed) == 0 {
		return
	}
	if git, err := harnessfb.GitDir(dir); err == nil {
		_ = fieldmetrics.Record(git, fieldmetrics.ReviewEvents(s.Reviewed)...)
	}
}

// runChargedNotingFlakes is verifygate.RunCharged that records the tests
// its HEAD check saw both fail and pass; the run's verdict is unchanged.
func runChargedNotingFlakes(ctx context.Context, root string, changed []string, steps []verifygate.Step,
	budget time.Duration) verifygate.ChargedRun {
	run := verifygate.RunCharged(ctx, root, changed, steps, budget)
	recordHeadFlakes(ctx, root, run.Flaky)
	return run
}

// recordHeadFlakes records the tests the Stop hook's run on HEAD saw both
// fail and pass. Report only: the run's verdict is not changed by it.
func recordHeadFlakes(ctx context.Context, root string, flaky []verifygate.FlakyTest) {
	if len(flaky) == 0 {
		return
	}
	git, err := harnessfb.GitDir(root)
	if err != nil {
		return
	}
	out, _ := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "HEAD").Output()
	commit, now := strings.TrimSpace(string(out)), harnessNow()
	var events []fieldmetrics.Event
	for _, f := range flaky {
		ref := fmt.Sprintf("go test on HEAD: %d failed, %d passed", f.Failed, f.Passed)
		key := fmt.Sprintf("%s/%d", commit, now.UnixNano())
		events = append(events, fieldmetrics.FlakeEvent(now, f.Test, commit, fieldmetrics.FlakeLocal, key, ref, f.FailedSeconds))
	}
	_ = fieldmetrics.Record(git, events...)
}

func printReviewSummary(w io.Writer, r fieldmetrics.ReviewSummary) {
	per := "n/a"
	if r.PerReview != nil {
		per = fmt.Sprintf("%.1f", *r.PerReview)
	}
	fmt.Fprintf(w, "\n리뷰 지적 (구현 체크리스트 효과): 리뷰 %d개, 지적 %d개, 리뷰당 %s\n", r.Reviews, r.Findings, per)
	c := r.Structure
	rate := "N/A"
	if c.Percent != nil {
		rate = fmt.Sprintf("%.1f%%", *c.Percent)
	}
	fmt.Fprintf(w, "  공통 경로 준수율 (독립 리뷰 기준) %s · 준수 %d/%d · 위반 %d · 미판정 %d\n", rate, c.Passed, c.Checked, c.Failed, c.Unknown)
	if r.Baseline {
		fmt.Fprintf(w, "  기준선: 기록된 리뷰가 %d개라 추세를 읽기엔 적습니다 (%d개부터 앞뒤 절반을 비교합니다). "+
			"이 기록을 쌓기 전의 리뷰는 세지 않았으므로 체크리스트 이전과의 비교 기준은 없습니다.\n", r.Reviews, r.MinReviews)
	} else {
		fmt.Fprintf(w, "  추세: 앞쪽 절반 리뷰당 %.1f → 뒤쪽 절반 리뷰당 %.1f\n", *r.Earlier, *r.Later)
	}
	if len(r.Rows) > 0 {
		fmt.Fprintf(w, "- 리뷰별 (오래된 순, 최근 %d개):\n", len(r.Rows))
		for _, row := range r.Rows {
			fmt.Fprintf(w, "  %s %s 지적 %d%s\n", row.At.Local().Format("2006-01-02 15:04"), row.Verdict, row.Findings, classList(row.Classes))
		}
	}
	fmt.Fprintln(w, "- 분류별 (리뷰어가 지적 줄에 쓴 class 태그):")
	for _, c := range r.Classes {
		line := fmt.Sprintf("  %s: 지적 %d, 리뷰 %d", c.Class, c.Findings, c.Reviews)
		if c.Name != c.Class {
			line = fmt.Sprintf("  %s (%s): 지적 %d, 리뷰 %d", c.Class, c.Name, c.Findings, c.Reviews)
		}
		switch {
		case c.Candidate:
			line += " ← 체크리스트가 있어도 여러 리뷰에서 나옴: lint 후보"
		case c.Class == harnessfb.ClassUnclassified && c.Findings > 0:
			line += " (class 태그가 없는 지적: 추측해 나누지 않음)"
		}
		fmt.Fprintln(w, line)
	}
	if len(r.Other) > 0 {
		fmt.Fprintln(w, "- other 라벨:")
		for _, l := range r.Other {
			line := fmt.Sprintf("  %s: 리뷰 %d", l.Label, l.Reviews)
			if l.Candidate {
				line += " ← 새 체크리스트 항목 후보"
			}
			fmt.Fprintln(w, line)
		}
	}
}

func classList(classes map[string]int) string {
	if len(classes) == 0 {
		return ""
	}
	var parts []string
	for _, id := range harnessfb.ClassIDs() {
		if n := classes[id]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", id, n))
		}
	}
	var unknown []string
	for id, n := range classes {
		if !slices.Contains(harnessfb.ClassIDs(), id) && n > 0 {
			unknown = append(unknown, fmt.Sprintf("%s %d", id, n))
		}
	}
	sort.Strings(unknown)
	return " (" + strings.Join(append(parts, unknown...), ", ") + ")"
}

func printFlakes(w io.Writer, flakes []fieldmetrics.Flake, min int) {
	if len(flakes) == 0 {
		fmt.Fprintf(w, "\n불안정 테스트: %d회 이상 기록된 테스트가 없습니다\n", min)
		return
	}
	fmt.Fprintf(w, "\n불안정 테스트 (같은 커밋에서 실패 후 통과, %d회 이상, %d개; 보고만 하고 격리하지 않습니다):\n", min, len(flakes))
	for _, f := range flakes {
		secs := ""
		if f.MaxSeconds > 0 {
			secs = fmt.Sprintf(", 실패 실행 최대 %.2fs", f.MaxSeconds)
		}
		fmt.Fprintf(w, "- %s: %d회, 처음 %s, 마지막 %s, 커밋 %s, 출처 %s%s\n", f.Test, f.Count,
			f.First.Local().Format(time.DateOnly), f.Last.Local().Format(time.DateOnly),
			shortCommits(f.Commits), strings.Join(f.Sources, "+"), secs)
	}
}

// shortCommits shows commits by their first seven characters; the ledger
// keeps them whole so a local and a CI sighting of one commit agree.
func shortCommits(commits []string) string {
	out := make([]string, 0, len(commits))
	for _, c := range commits {
		out = append(out, c[:min(len(c), 7)])
	}
	return strings.Join(out, " ")
}
