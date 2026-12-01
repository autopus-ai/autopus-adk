package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	assert.NotContains(t, out, "auto context 차단")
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

// F3: deleting the blocked code in a file that already had an unrelated
// valid declaration is not a false positive, and failed declaration
// attempts count no extra blocks: one block, one lift.
func TestDebtGate_LiftedOnlyByCoveringDeclaration(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	git, err := harnessfb.GitDir(dir)
	require.NoError(t, err)
	gate := func(session string, changed ...string) bool {
		block, _ := debtGate(t.Context(), stopHookInput{SessionID: session}, dir, changed)
		return block != nil
	}
	sum := func() fieldmetrics.Summary { return fieldmetrics.Summarize(fieldmetrics.Load(git), time.Time{}, 0, 0) }

	// (b) two declarations that do not hold, then one that does.
	writeFile(t, dir, "chat/hook.go", secondPath)
	require.True(t, gate("f3b", "chat/hook.go"))
	writeFile(t, dir, "chat/hook.go", "// autopus:capability notification-path extends=nowhere\n"+secondPath)
	require.True(t, gate("f3b", "chat/hook.go"))
	writeFile(t, dir, "chat/hook.go", "// autopus:capability scheduler new\n"+secondPath)
	require.True(t, gate("f3b", "chat/hook.go"))
	writeFile(t, dir, "chat/hook.go", "// autopus:capability notification-path extends=mail\n"+secondPath)
	require.False(t, gate("f3b", "chat/hook.go"))
	assert.Equal(t, 1, sum().DebtBlocks.Total, "failed attempts are not more blocks")
	assert.Equal(t, 1, sum().DebtBlocks.FalsePositives)

	// (a) the blocked code deleted, the file keeping a declaration.
	writeFile(t, dir, "chat/more.go", "package chat\n\nimport \"net/http\"\n\n"+
		"type Third struct{ WebhookURL string }\n\nfunc (p Third) Post() { req, _ := http.NewRequest(http.MethodPost, p.WebhookURL, nil); _ = req }\n")
	require.True(t, gate("f3a", "chat/more.go"))
	writeFile(t, dir, "chat/more.go", "package chat\n\n// autopus:capability notification-path extends=mail\n")
	require.False(t, gate("f3a", "chat/more.go"))
	assert.Equal(t, 2, sum().DebtBlocks.Total)
	assert.Equal(t, 1, sum().DebtBlocks.FalsePositives, "removed code is not lifted by the declaration beside it")
}

// F2, and the message outside git: reading the metrics records nothing;
// outside a repository the command says why there are none.
func TestHarnessMetrics_ReadOnlyAndOutsideGit(t *testing.T) {
	dir := metricsRepo(t)
	git, err := harnessfb.GitDir(dir)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".autopus"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".autopus", "concepts.yaml"), []byte("roles:\n  - name: queue\n    owner: q\n    draft: true\n"), 0o644))
	out, err := runAuto(t, "harness", "metrics")
	require.NoError(t, err)
	assert.Contains(t, out, "역할 중복(capability debt) 제안: 승인 0, 거절 0, 대기 1")
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".autopus", "concepts.yaml"), []byte("roles: []\n"), 0o644))
	out, err = runAuto(t, "harness", "metrics")
	require.NoError(t, err)
	assert.Contains(t, out, "역할 중복(capability debt) 제안: 승인 0, 거절 0, 대기 0", "a deleted draft seen by a read is not a rejection")
	assert.NoFileExists(t, filepath.Join(git, filepath.FromSlash(fieldmetrics.LogRel)), "reading recorded nothing")

	t.Chdir(t.TempDir())
	_, err = runAuto(t, "harness", "metrics")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "현장 지표")
	assert.NotContains(t, err.Error(), "반증")
}

// F6: retired facts are counted from auto context's ledger, the same
// count status shows, and --since filters them by when they retired.
func TestHarnessMetrics_RetiredFromTheLedger(t *testing.T) {
	dir := contextRepo(t, true)
	_, err := runAuto(t, "context", "scan")
	require.NoError(t, err)
	_, err = runAuto(t, "context", "approve", "ci-go-test-race")
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".githooks"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".githooks/pre-push"), []byte("#!/bin/sh\ngo test -race ./...\n"), 0o755))
	contextNow = func() time.Time { return time.Now().Add(-48 * time.Hour) }
	t.Cleanup(func() { contextNow = time.Now })
	_, err = runAuto(t, "context", "retire", "ci-go-test-race")
	require.NoError(t, err)
	out, err := runAuto(t, "harness", "metrics")
	require.NoError(t, err)
	assert.Contains(t, out, "은퇴한 사실: 1 (eliminate 0, enforce 1, inform 0)")
	status, err := runAuto(t, "context", "status")
	require.NoError(t, err)
	assert.Contains(t, status, "칸이 올라가 은퇴한 사실: 1")
	out, err = runAuto(t, "harness", "metrics", "--since", "24h")
	require.NoError(t, err)
	assert.Contains(t, out, "은퇴한 사실: 0", "retired two days ago is outside the last day")
}
