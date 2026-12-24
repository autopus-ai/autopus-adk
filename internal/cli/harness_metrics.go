package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

// fieldSummary reads the field metrics of the repository dir is in.
func fieldSummary(ctx context.Context, dir string, since time.Time) (fieldmetrics.Summary, error) {
	git, err := harnessfb.GitDir(dir)
	if err != nil {
		return fieldmetrics.Summary{}, errors.New("git 저장소가 아니어서 현장 지표가 없습니다: 지표는 저장소의 git 디렉터리에 쌓입니다")
	}
	top := worktreeTop(ctx, dir)
	contextPending := 0
	var retired []projctx.Retired
	if store, err := projctx.Open(ctx, top); err == nil {
		if p, err := store.Pending(); err == nil {
			contextPending = len(p)
		}
		retired, _ = store.RetiredFacts()
	}
	s := fieldmetrics.Summarize(fieldmetrics.Load(git), since, contextPending, fieldmetrics.PendingConcepts(top))
	for _, r := range retired {
		if since.IsZero() || !r.RetiredAt.Before(since) {
			s.Retired++
			s.RetiredByRung[string(r.Rung)]++
		}
	}
	return s, nil
}

// observeConcepts records the role suggestions a person decided since the
// last stop in this work tree and branch; the Stop hook's observation runs
// it, reading the metrics never does.
func observeConcepts(ctx context.Context, dir string) {
	git, err := harnessfb.GitDir(dir)
	if err != nil {
		return
	}
	top := worktreeTop(ctx, dir)
	branch, _ := exec.CommandContext(ctx, "git", "-C", top, "rev-parse", "--abbrev-ref", "HEAD").Output()
	_, _ = fieldmetrics.ObserveConcepts(top, top+"\x00"+strings.TrimSpace(string(branch)), git, harnessNow())
}

func newHarnessMetricsCmd() *cobra.Command {
	var asJSON bool
	var since time.Duration
	cmd := &cobra.Command{
		Use:   "metrics",
		Short: "Field metrics: suggestions approved and rejected, false-positive blocks, facts retired, across sessions",
		Long: "Counts what the harness's suggestions and blocks came to in real sessions of this repository: auto context " +
			"proposals and capability-debt role suggestions a person approved or rejected (with rates), capability-debt blocks " +
			"and how many a declaration lifted (counted as false positives), facts retired by moving up, shared-path compliance from explicit Structure verdicts and symptom-fix findings, the findings of each " +
			"independent review per implementation-checklist class (from the reviewer's class tags; untagged findings are " +
			"unclassified), tests recorded as flaky at least twice (see auto verify flakes), and the UX-first counts " +
			"(prototypes served, revision rounds after notes, approvals, waivers and exemption comments, UX gate blocks), and test runs the test gate refused or let through with a reason. Events are kept in " +
			"the git common directory, shared by worktrees, never committed. --since limits them to a recent period.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			var from time.Time
			if since > 0 {
				from = time.Now().Add(-since)
			}
			s, err := fieldSummary(cmd.Context(), cwd, from)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), s)
			}
			printFieldSummary(cmd.OutOrStdout(), s)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().DurationVar(&since, "since", 0, "Count only events this recent (for example 720h); all when zero")
	return cmd
}

func printFieldSummary(w io.Writer, s fieldmetrics.Summary) {
	period := "기록된 전체 기간"
	if !s.Since.IsZero() {
		period = s.Since.Local().Format("2006-01-02 15:04") + " 이후"
	}
	fmt.Fprintf(w, "현장 지표 (%s, 사건 %d개)\n", period, s.EventsRecorded)
	sug := func(name string, g fieldmetrics.Suggestions) {
		fmt.Fprintf(w, "- %s 제안: 승인 %d, 거절 %d, 대기 %d (승인율 %s, 거절율 %s)\n",
			name, g.Approved, g.Rejected, g.Pending, g.ApprovalRate, g.RejectRate)
	}
	sug("auto context", s.Context)
	sug("역할 중복(capability debt)", s.Debt)
	b := s.DebtBlocks
	fmt.Fprintf(w, "- 역할 중복(capability debt) 차단: %d, 그중 선언으로 풀린 오탐 %d (오탐율 %s); auto context는 막지 않는다\n",
		b.Total, b.FalsePositives, b.FalseRate)
	var rungs []string
	for _, r := range projctx.Rungs() {
		rungs = append(rungs, fmt.Sprintf("%s %d", r, s.RetiredByRung[string(r)]))
	}
	fmt.Fprintf(w, "- 은퇴한 사실: %d (%s)\n", s.Retired, strings.Join(rungs, ", "))
	u := s.UX
	fmt.Fprintf(w, "- UX first(auto ux): 레퍼런스 조사 완료 %d, 면제 %d, 차단 %d\n",
		u.Researched, u.Waivers, u.Blocks)
	fmt.Fprintf(w, "- 테스트 게이트: 중복 실행 차단 %d, 사유를 적고 실행 %d\n", s.TestGate.Refused, s.TestGate.WithReason)
	printReviewSummary(w, s.Reviews)
	printFlakes(w, s.Flakes, fieldmetrics.MinFlakes)
	fmt.Fprintln(w, "  "+flakesNoCI)
}
