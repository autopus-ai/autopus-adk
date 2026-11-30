package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A driver whose decision depends on a file the change edits: the replay
// shows the input whose decision moved, and leaves the repository as it was.
func TestQAReplay_ShowsChangedDecisionsAndLeavesTheRepo(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	run("init", "-q")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "deny.txt"), []byte("rm\n"), 0o644))
	run("add", "-A")
	run("commit", "-qm", "base")
	base := run("rev-parse", "HEAD")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "deny.txt"), []byte("rm\nls\n"), 0o644))
	in := filepath.Join(t.TempDir(), "in.txt")
	require.NoError(t, os.WriteFile(in, []byte("ls -la\nrm -rf x\ngit status\n"), 0o644))
	driver := `while IFS= read -r l; do w=$(printf '%s' "$l" | tr -d '"' | cut -d' ' -f1); if grep -qx "$w" deny.txt; then echo deny; else echo allow; fi; done`
	before := run("status", "--porcelain") + run("worktree", "list") + run("stash", "list")

	cmd := newQAReplayCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--driver", driver, "--input", in, "--base", base[:len(base)-1], "--project-dir", dir})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "changed: 1 of 3 inputs")
	assert.Contains(t, out.String(), "allow → deny: 1")
	assert.Contains(t, out.String(), "ls -la")
	assert.NotContains(t, out.String(), "git status")
	assert.Equal(t, before, run("status", "--porcelain")+run("worktree", "list")+run("stash", "list"))
}
