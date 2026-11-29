package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The verification round names the parallel copies the change adds, for
// the reviewer to judge.
func TestVerifyStop_RoundNamesParallelCopies(t *testing.T) {
	optInFollowup(t, "")
	session := "parallel-hint"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "followup")) })
	dir := newStopRepo(t, "package stopgate\n\n// Add sums.\nfunc Add(a, b int) int { return b + a }\n")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "roles.go"), []byte("package stopgate\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n"), 0o644))
	cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "x")
	cmd.Dir = dir
	_ = cmd.Run()
	add := exec.Command("git", "add", "roles.go")
	add.Dir = dir
	require.NoError(t, add.Run())
	commit := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "roles")
	commit.Dir = dir
	require.NoError(t, commit.Run())
	require.NoError(t, os.WriteFile(filepath.Join(dir, "agents.go"), []byte("package stopgate\n\nvar agentRoles = []string{\"planner\", \"executor\", \"reviewer\"}\n"), 0o644))
	out := runStop(t, dir, session)
	require.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "parallel copies elsewhere: agents.go:3")
	assert.Contains(t, out.Reason, "roles.go:3")
}
