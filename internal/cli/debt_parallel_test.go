package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
)

func parallelRepo(t *testing.T) string {
	t.Helper()
	dir := newStopRepo(t, "package stopgate\n\n// Add sums.\nfunc Add(a, b int) int { return b + a }\n")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "roles.go"), []byte("package stopgate\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n"), 0o644))
	items, err := debt.Scan(context.Background(), dir, 0)
	require.NoError(t, err)
	_, _, err = debt.WriteBaseline(dir, items, false)
	require.NoError(t, err)
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "roles"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		require.NoError(t, cmd.Run())
	}
	return dir
}

func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
}

// The verification round names the parallel copies the change adds, for
// the reviewer to judge, after the ratchet's one block.
func TestVerifyStop_RoundNamesParallelCopies(t *testing.T) {
	optInFollowup(t, "")
	session := "parallel-hint"
	t.Cleanup(func() {
		resetStopState(session)
		_ = os.Remove(stopStateFile(session, "followup"))
		_ = os.Remove(stopStateFile(session, "debt"))
	})
	dir := parallelRepo(t)
	writeFile(t, dir, "agents/agents.go", "package agents\n\nvar agentRoles = []string{\"planner\", \"executor\", \"reviewer\"}\n")
	out := runStop(t, dir, session)
	require.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "extend the existing list or type", "the ratchet blocks the new copy first")
	out = runStop(t, dir, session)
	require.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "parallel copies elsewhere: agents/agents.go:3")
	assert.Contains(t, out.Reason, "roles.go:3")
}

func TestParallelHint_OffWithTheRatchetOrWithoutBaseline(t *testing.T) {
	isolateStop(t)
	dir := parallelRepo(t)
	writeFile(t, dir, "agents/agents.go", "package agents\n\nvar agentRoles = []string{\"planner\", \"executor\", \"reviewer\"}\n")
	assert.NotEmpty(t, parallelHint(context.Background(), dir))
	t.Setenv("AUTOPUS_DEBT_STOP", "off")
	assert.Empty(t, parallelHint(context.Background(), dir))
	t.Setenv("AUTOPUS_DEBT_STOP", "")
	require.NoError(t, os.Remove(filepath.Join(dir, filepath.FromSlash(debt.BaselinePath))))
	assert.Empty(t, parallelHint(context.Background(), dir))
}

func TestDebtGate_ParallelCopyBlocksAndAGrownListWarns(t *testing.T) {
	isolateStop(t)
	dir := parallelRepo(t)
	session := "parallel-gate"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "debt")) })
	// A second list next to the original, in the same file, is a new copy.
	writeFile(t, dir, "roles.go", "package stopgate\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n\nvar reviewRoles = []string{\"planner\", \"executor\", \"reviewer\"}\n")
	block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"roles.go"})
	require.NotNil(t, block)
	assert.Contains(t, block.Reason, "roles.go:5 parallel")

	// Extending a known list past twice its size is not a new copy.
	writeFile(t, dir, "roles.go", "package stopgate\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\", \"a1\", \"a2\", \"a3\", \"a4\", \"a5\"}\n")
	block, _ = debtGate(context.Background(), stopHookInput{SessionID: session + "2"}, dir, []string{"roles.go"})
	assert.Nil(t, block)
	t.Cleanup(func() { resetStopState(session + "2"); _ = os.Remove(stopStateFile(session+"2", "debt")) })
}

// A copy of a list the baseline already records as parallel is new, next
// to the original or in a file that sorts before it.
func TestDebtGate_CopyOfAKnownParallelListBlocks(t *testing.T) {
	isolateStop(t)
	dir := newStopRepo(t, "package stopgate\n\n// Add sums.\nfunc Add(a, b int) int { return b + a }\n")
	writeFile(t, dir, "roles/roles.go", "package roles\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n")
	writeFile(t, dir, "team/team.go", "package team\n\nvar Team = []string{\"planner\", \"executor\", \"reviewer\"}\n")
	items, err := debt.Scan(context.Background(), dir, 0)
	require.NoError(t, err)
	_, _, err = debt.WriteBaseline(dir, items, false)
	require.NoError(t, err)
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		require.NoError(t, cmd.Run())
	}
	for i, tc := range []struct{ file, body, want string }{
		{"a/copy.go", "package a\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n", "a/copy.go:3 parallel"},
		{"roles/roles.go", "package roles\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n\nvar more = []string{\"planner\", \"executor\", \"reviewer\"}\n", "roles/roles.go:5 parallel"},
	} {
		session := fmt.Sprintf("known-copy-%d", i)
		t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "debt")) })
		reset := exec.Command("git", "checkout", "--", ".")
		reset.Dir = dir
		require.NoError(t, reset.Run())
		_ = os.RemoveAll(filepath.Join(dir, "a"))
		writeFile(t, dir, tc.file, tc.body)
		block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{tc.file})
		require.NotNil(t, block, tc.file)
		assert.Contains(t, block.Reason, tc.want)
	}
}

// A copy in another language never blocks; the round asks the reviewer
// whether both should come from one definition.
func TestVerifyStop_MirrorInAnotherLanguageIsAHintOnly(t *testing.T) {
	optInFollowup(t, "")
	session := "mirror-hint"
	t.Cleanup(func() {
		resetStopState(session)
		_ = os.Remove(stopStateFile(session, "followup"))
		_ = os.Remove(stopStateFile(session, "debt"))
	})
	dir := parallelRepo(t)
	writeFile(t, dir, "scripts/run.py", "ROLES = [\"planner\", \"executor\", \"reviewer\"]\n\n\ndef main():\n    return ROLES\n")
	out := runStop(t, dir, session)
	require.Equal(t, "block", out.Decision, "the verification round")
	assert.NotContains(t, out.Reason, "extend the existing list or type", "a mirror does not block")
	assert.Contains(t, out.Reason, "mirrored in another language: scripts/run.py:1")
	assert.Contains(t, out.Reason, "one definition")
}
