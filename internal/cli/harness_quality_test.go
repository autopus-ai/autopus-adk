package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

func metricsGit(t *testing.T, dir string) string {
	t.Helper()
	git, err := harnessfb.GitDir(dir)
	require.NoError(t, err)
	return git
}

// AC-8, AC-10, AC-15: nothing recorded is zero reviews with the baseline
// note, no flakes, and the note that CI reruns were not read.
func TestHarnessMetrics_QualityEmpty(t *testing.T) {
	metricsRepo(t)
	out, err := runAuto(t, "harness", "metrics")
	require.NoError(t, err)
	assert.Contains(t, out, "리뷰 지적 (구현 체크리스트 효과): 리뷰 0개, 지적 0개, 리뷰당 n/a")
	assert.Contains(t, out, "기준선: 기록된 리뷰가 0개라 추세를 읽기엔 적습니다 (10개부터")
	assert.Contains(t, out, "불안정 테스트: 2회 이상 기록된 테스트가 없습니다")
	assert.Contains(t, out, "CI 재실행은 확인하지 않았습니다")
}

// AC-1..AC-7, AC-17: the observation records a finished review from the
// transcript with its tagged classes; metrics list it per review and per
// class, name a repeating checklist class as a lint candidate and a
// repeating "other" label as a checklist-item candidate, and list a test
// with two flakes.
func TestHarnessMetrics_ReviewsAndFlakes(t *testing.T) {
	dir := metricsRepo(t)
	report := "Verdict: REQUEST_CHANGES\n" +
		"1. [class: external-format] pkg/a/a.go:10 reads YAML by hand\n" +
		"2. [class: other(race in temp cleanup)] pkg/a/b.go:20 removes a shared dir\n" +
		"3. pkg/a/c.go:30 follows a symlink\n"
	esc := strings.ReplaceAll(report, "\n", `\n`)
	t0 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	day := func(t time.Time) string { return t.Local().Format(time.DateOnly) }
	recs := []string{
		`{"type":"user","timestamp":"T0","cwd":"` + dir + `","message":{"role":"user","content":"go"}}`,
		`{"type":"assistant","timestamp":"T1","message":{"content":[{"type":"tool_use","id":"r1","name":"Agent","input":{"subagent_type":"reviewer","description":"Review it"}}]}}`,
		`{"type":"user","timestamp":"T2","message":{"content":[{"type":"tool_result","tool_use_id":"r1","content":"` + esc + `"}]}}`,
	}
	for i := range recs {
		recs[i] = strings.Replace(recs[i], "T"+string(rune('0'+i)), t0.Add(time.Duration(i)*time.Minute).Format(time.RFC3339), 1)
	}
	transcript := filepath.Join(t.TempDir(), "s.jsonl")
	require.NoError(t, os.WriteFile(transcript, []byte(strings.Join(recs, "\n")+"\n"), 0o600))
	_, err := runAuto(t, "harness", "observe", "--no-propose", "--session-id", "s1", "--transcript", transcript)
	require.NoError(t, err)

	git := metricsGit(t, dir)
	require.NoError(t, fieldmetrics.Record(git, fieldmetrics.ReviewEvents([]harnessfb.ReviewTally{{
		Key: "s2:x", At: t0.Add(time.Hour), Verdict: harnessfb.VerdictChanges, Findings: 2,
		Classes: map[string]int{"external-format": 1, "other": 1}, Other: []string{"race in temp cleanup"}}})...))
	test := "example.com/m/pkg/debt.TestLists_LongBraceLineIsLinear"
	require.NoError(t, fieldmetrics.Record(git,
		fieldmetrics.FlakeEvent(t0, test, "4aff543", fieldmetrics.FlakeCI, "1/1", "ci", 1.03),
		fieldmetrics.FlakeEvent(t0.Add(48*time.Hour), test, "0cd2b4a", fieldmetrics.FlakeLocal, "2", "head", 1.2),
		fieldmetrics.FlakeEvent(t0, "example.com/m.TestOnce", "abc", fieldmetrics.FlakeLocal, "3", "head", 0)))

	out, err := runAuto(t, "harness", "metrics")
	require.NoError(t, err)
	assert.Contains(t, out, "리뷰 2개, 지적 5개, 리뷰당 2.5")
	assert.Contains(t, out, "기준선: 기록된 리뷰가 2개라")
	assert.Contains(t, out, "changes 지적 3 (external-format 1, other 1, unclassified 1)")
	assert.Contains(t, out, "external-format (Misreading external formats): 지적 2, 리뷰 2 ← 체크리스트가 있어도 여러 리뷰에서 나옴: lint 후보")
	assert.Contains(t, out, "symlink-write (Writes that follow symbolic links): 지적 0, 리뷰 0\n")
	assert.Contains(t, out, "unclassified: 지적 1, 리뷰 1 (class 태그가 없는 지적")
	assert.Contains(t, out, "race in temp cleanup: 리뷰 2 ← 새 체크리스트 항목 후보")
	assert.Contains(t, out, "- "+test+": 2회, 처음 "+day(t0)+", 마지막 "+day(t0.Add(48*time.Hour))+", 커밋 4aff543 0cd2b4a, 출처 ci+local, 실패 실행 최대 1.20s")
	assert.NotContains(t, out, "TestOnce", "one flake is not listed")

	// Observing the same transcript again records nothing new.
	require.NoError(t, os.Remove(filepath.Join(dir, filepath.FromSlash(harnessfb.SessionsDir), "s1.json")))
	_, err = runAuto(t, "harness", "observe", "--no-propose", "--session-id", "s1", "--transcript", transcript)
	require.NoError(t, err)
	out, err = runAuto(t, "harness", "metrics", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `"reviews": 2,`)
	st, err := exec.Command("git", "-C", dir, "status", "--porcelain", "-uall").Output()
	require.NoError(t, err)
	assert.NotContains(t, string(st), "events.jsonl", "the ledger stays out of the work tree (AC-19)")
	assert.FileExists(t, filepath.Join(git, filepath.FromSlash(fieldmetrics.LogRel)), "the ledger is in the git directory")
}

// recordHeadFlakes records the Stop hook's flaky-on-HEAD tests with the
// HEAD commit; nothing is recorded for none.
func TestHarnessMetrics_HeadFlakesRecorded(t *testing.T) {
	dir := metricsRepo(t)
	for _, args := range [][]string{{"commit", "-q", "--allow-empty", "-m", "x"}} {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@e"}, args...)...)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	git := metricsGit(t, dir)
	recordHeadFlakes(t.Context(), dir, nil)
	assert.Empty(t, fieldmetrics.Load(git))
	f := verifygate.FlakyTest{Test: "m.TestA", Failed: 1, Passed: 1, FailedSeconds: 1.027}
	recordHeadFlakes(t.Context(), dir, []verifygate.FlakyTest{f})
	recordHeadFlakes(t.Context(), dir, []verifygate.FlakyTest{f})
	got := fieldmetrics.Flakes(fieldmetrics.Load(git), time.Time{}, 2)
	require.Len(t, got, 1, "two stops that saw it are two sightings")
	assert.Equal(t, []string{fieldmetrics.FlakeLocal}, got[0].Sources)
	require.Len(t, got[0].Commits, 1)
	assert.NotEmpty(t, got[0].Commits[0])
}

// AC-14, AC-16: --ci records the reruns gh shows; scanning twice counts
// each failed attempt once; the test that flaked in two runs is listed.
func TestVerifyFlakes_CIReruns(t *testing.T) {
	fixtures, err := filepath.Abs(filepath.Join("..", "..", "pkg", "projctx", "testdata", "cireruns"))
	require.NoError(t, err)
	metricsRepo(t)
	saved := contextGH
	t.Cleanup(func() { contextGH = saved })
	contextGH = func(_ context.Context, args ...string) ([]byte, error) {
		if args[1] == "list" {
			return os.ReadFile(filepath.Join(fixtures, "runlist.json"))
		}
		return os.ReadFile(filepath.Join(fixtures, args[2]+"-"+args[4]+".log"))
	}
	for range 2 {
		out, err := runAuto(t, "verify", "flakes", "--ci")
		require.NoError(t, err)
		assert.Contains(t, out, "CI 실행 5개를 읽고 실패한 시도 4개의 로그에서 같은 커밋의 불안정 테스트 4건을 찾았습니다")
		assert.Contains(t, out, "- github.com/insajin/autopus-adk/pkg/adapter/omp.TestOMPNativeTaskHubLiveSmoke: 2회, 처음 ")
		assert.NotContains(t, out, "TestLists_LongBraceLineIsLinear: ", "one flake is below --min")
	}
	out, err := runAuto(t, "verify", "flakes", "--min", "1")
	require.NoError(t, err)
	assert.Contains(t, out, "pkg/debt.TestLists_LongBraceLineIsLinear: 1회")
	assert.Contains(t, out, "실패 실행 최대 1.03s")
	assert.Contains(t, out, "커밋 4aff543,", "commits are shown at 7 characters")
	assert.Contains(t, out, "internal/companionmanifest: 1회")
	assert.Contains(t, out, "CI 재실행은 확인하지 않았습니다")
}

// AC-15: without gh the command still succeeds, says CI was not read, and
// lists what is recorded locally.
func TestVerifyFlakes_WithoutGH(t *testing.T) {
	dir := metricsRepo(t)
	saved := contextGH
	t.Cleanup(func() { contextGH = saved })
	contextGH = func(context.Context, ...string) ([]byte, error) { return nil, errors.New("gh: not found") }
	git := metricsGit(t, dir)
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	require.NoError(t, fieldmetrics.Record(git,
		fieldmetrics.FlakeEvent(at, "m.TestA", "abc", fieldmetrics.FlakeLocal, "1", "", 0),
		fieldmetrics.FlakeEvent(at.Add(time.Hour), "m.TestA", "abc", fieldmetrics.FlakeLocal, "2", "", 0)))
	out, err := runAuto(t, "verify", "flakes", "--ci")
	require.NoError(t, err)
	assert.Contains(t, out, "CI 재실행을 확인하지 않았습니다")
	assert.Contains(t, out, "- m.TestA: 2회")
}
