package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

func metricsRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	out, err := exec.Command("git", "init", "-q", dir).CombinedOutput()
	require.NoError(t, err, string(out))
	t.Chdir(dir)
	return dir
}

// AC-10: with nothing recorded the command succeeds with zeros and rates
// that are not available.
func TestHarnessMetrics_Empty(t *testing.T) {
	metricsRepo(t)
	out, err := runAuto(t, "harness", "metrics")
	require.NoError(t, err)
	assert.Contains(t, out, "auto context 제안: 승인 0, 거절 0, 대기 0 (승인율 n/a, 거절율 n/a)")
	assert.Contains(t, out, "역할 중복(capability debt) 차단: 0, 그중 선언으로 풀린 오탐 0 (오탐율 n/a)")
	assert.Contains(t, out, "은퇴한 사실: 0")
}

// AC-6, AC-8, AC-9: approvals, rejections and retirements of auto context
// are counted as they happen, and add up across runs.
func TestHarnessMetrics_ContextDecisions(t *testing.T) {
	dir := metricsRepo(t)
	store, err := projctx.Open(t.Context(), dir)
	require.NoError(t, err)
	_, err = store.Record([]projctx.Fact{{ID: "fact-a", Claim: "A.", Evidence: []string{"a:1"}},
		{ID: "fact-b", Claim: "B.", Evidence: []string{"b:1"}}, {ID: "fact-c", Claim: "C.", Evidence: []string{"c:1"}}},
		projctx.SourceScan, projctx.RecordParams{})
	require.NoError(t, err)
	_, err = runAuto(t, "context", "approve", "fact-a")
	require.NoError(t, err)
	_, err = runAuto(t, "context", "reject", "fact-b")
	require.NoError(t, err)
	out, err := runAuto(t, "harness", "metrics")
	require.NoError(t, err)
	assert.Contains(t, out, "auto context 제안: 승인 1, 거절 1, 대기 1 (승인율 50.0%, 거절율 50.0%)")
	_, err = runAuto(t, "context", "approve", "fact-c")
	require.NoError(t, err)
	out, err = runAuto(t, "context", "status")
	require.NoError(t, err)
	assert.Contains(t, out, "제안 결정 (누적): 승인 2, 거절 1")
}

// AC-7: a capability block counts once; lifted by a declaration it is a
// false positive; resolved by changing code it is not.
func TestCountDebtBlocks(t *testing.T) {
	dir := metricsRepo(t)
	useStopStateDir(t, t.TempDir())
	git, err := harnessfb.GitDir(dir)
	require.NoError(t, err)
	write := func(rel, text string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, rel), []byte(text), 0o644))
	}
	write("jobs/cron.go", "package jobs\n")
	write("mail/send.go", "package mail\n")
	cron := debt.Item{Kind: debt.KindCapability, File: "jobs/cron.go", Line: 1, Key: "scheduler|jobs"}
	mail := debt.Item{Kind: debt.KindCapability, File: "mail/send.go", Line: 1, Key: "notification|mail"}
	countDebtBlocks(dir, "s1", []debt.Item{cron, mail})
	countDebtBlocks(dir, "s1", []debt.Item{cron, mail})
	write("jobs/cron.go", "package jobs\n\n// autopus:capability scheduler new\n")
	write("mail/send.go", "package mail\n\n// rewritten to use the existing sender\n")
	countDebtBlocks(dir, "s1", nil)
	s := fieldmetrics.Summarize(fieldmetrics.Load(git), time.Time{}, 0, 0)
	assert.Equal(t, 2, s.DebtBlocks.Total, "a block repeated at the next stop counts once")
	assert.Equal(t, 1, s.DebtBlocks.FalsePositives, "only the one a declaration lifted")
}

// AC-7 through the real gate: three stops on one undeclared notification
// path count one block; declaring it lifts it and counts one false
// positive; a path removed instead counts none.
func TestDebtGate_CountsBlocksAndDeclarations(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	git, err := harnessfb.GitDir(dir)
	require.NoError(t, err)
	gate := func(session string) bool {
		block, _ := debtGate(t.Context(), stopHookInput{SessionID: session}, dir, []string{"chat/hook.go"})
		return block != nil
	}
	writeFile(t, dir, "chat/hook.go", secondPath)
	for i := 0; i < 3; i++ {
		require.True(t, gate("m1"))
	}
	writeFile(t, dir, "chat/hook.go", "// autopus:capability notification-path extends=mail\n"+secondPath)
	require.False(t, gate("m1"))
	s := fieldmetrics.Summarize(fieldmetrics.Load(git), time.Time{}, 0, 0)
	assert.Equal(t, 1, s.DebtBlocks.Total)
	assert.Equal(t, 1, s.DebtBlocks.FalsePositives)

	writeFile(t, dir, "chat/hook.go", secondPath)
	require.True(t, gate("m2"))
	require.NoError(t, os.Remove(filepath.Join(dir, "chat/hook.go")))
	require.False(t, gate("m2"))
	s = fieldmetrics.Summarize(fieldmetrics.Load(git), time.Time{}, 0, 0)
	assert.Equal(t, 2, s.DebtBlocks.Total)
	assert.Equal(t, 1, s.DebtBlocks.FalsePositives, "a path removed is not a false positive")
}
