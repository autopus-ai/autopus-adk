package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// withUpdateNotInCI runs the behind check even when the suite runs in CI.
func withUpdateNotInCI(t *testing.T) {
	t.Helper()
	previous := updateBehindInCI
	updateBehindInCI = func() bool { return false }
	t.Cleanup(func() { updateBehindInCI = previous })
}

// behindRepo is a repository on main with origin/main (written with
// update-ref, nothing fetched) ahead of it by behind commits, and HEAD ahead
// of origin/main by ahead commits.
func behindRepo(t *testing.T, dir string, behind, ahead int) {
	t.Helper()
	gitIn(t, dir, "init", "-q", "--initial-branch=main")
	gitIn(t, dir, "remote", "add", "origin", filepath.Join(filepath.Dir(dir), "unreachable.git"))
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "seed")
	for i := 0; i < behind; i++ {
		gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "upstream")
	}
	gitIn(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	if behind > 0 {
		gitIn(t, dir, "reset", "-q", "--hard", "HEAD~"+itoa(behind))
	}
	for i := 0; i < ahead; i++ {
		gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "local")
	}
	gitIn(t, dir, "branch", "-q", "--set-upstream-to=origin/main")
}

func TestDetectUpdateBehind(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cases := []struct {
		name          string
		behind, ahead int
		want          bool
	}{
		{"level", 0, 0, false},
		{"ahead only", 0, 2, false},
		{"behind", 3, 0, true},
		{"diverged", 1, 1, true},
	}
	for _, tc := range cases {
		dir := t.TempDir()
		behindRepo(t, dir, tc.behind, tc.ahead)
		state, got := detectUpdateBehind(ctx, dir)
		assert.Equal(t, tc.want, got, tc.name)
		if tc.want {
			assert.Equal(t, updateBehind{Branch: "main", Upstream: "origin/main", Ahead: tc.ahead, Behind: tc.behind}, state, tc.name)
		}
	}

	// Nothing to compare: outside git, no upstream, detached HEAD.
	_, got := detectUpdateBehind(ctx, t.TempDir())
	assert.False(t, got, "outside git")
	noUpstream := t.TempDir()
	behindRepo(t, noUpstream, 2, 0)
	gitIn(t, noUpstream, "branch", "--unset-upstream")
	_, got = detectUpdateBehind(ctx, noUpstream)
	assert.False(t, got, "no upstream")
	detached := t.TempDir()
	behindRepo(t, detached, 2, 0)
	gitIn(t, detached, "checkout", "-q", "--detach")
	_, got = detectUpdateBehind(ctx, detached)
	assert.False(t, got, "detached HEAD")
}

// A shallow clone level with its upstream proceeds; once the upstream has
// moved past it, it is behind like any other checkout.
func TestDetectUpdateBehind_ShallowClone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	src := t.TempDir()
	behindRepo(t, src, 0, 3)
	clone := filepath.Join(t.TempDir(), "clone")
	gitIn(t, src, "clone", "-q", "--depth", "1", "file://"+src, clone)
	require.FileExists(t, filepath.Join(clone, ".git", "shallow"))
	_, got := detectUpdateBehind(ctx, clone)
	assert.False(t, got, "level shallow clone")

	gitIn(t, src, "commit", "-q", "--allow-empty", "-m", "next")
	gitIn(t, clone, "fetch", "-q", "--depth", "1", "origin")
	state, got := detectUpdateBehind(ctx, clone)
	assert.True(t, got, "shallow clone behind its fetched upstream")
	assert.Equal(t, updateBehind{Branch: "main", Upstream: "origin/main", Behind: 1}, state,
		"the grafted commit is not reported as a local one")
}

func TestUpdateBehindInCI(t *testing.T) {
	for value, want := range map[string]bool{"": false, "false": false, "0": false, "true": true, "1": true} {
		t.Setenv("CI", value)
		assert.Equal(t, want, updateBehindInCI(), "CI=%q", value)
	}
}

// AC-15, AC-16: update refuses a behind checkout without writing, and
// --allow-behind writes.
func TestUpdateCmd_RefusesBehindCheckout(t *testing.T) {
	withUpdateNotInCI(t)
	dir := t.TempDir()
	initCmd := NewRootCmd()
	initCmd.SetOut(&bytes.Buffer{})
	initCmd.SetArgs([]string{"init", "--dir", dir, "--project", "behind-proj", "--platforms", "claude-code"})
	require.NoError(t, initCmd.Execute())
	behindRepo(t, dir, 2, 0)
	dropIgnoreLine(t, dir)
	before := gitIn(t, dir, "status", "--porcelain")

	var out bytes.Buffer
	update := NewRootCmd()
	update.SetOut(&out)
	update.SetErr(&out)
	update.SetArgs([]string{"update", "--dir", dir, "--yes"})
	err := update.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "branch main is 2 commit(s) behind origin/main")
	assert.Contains(t, err.Error(), "--allow-behind")
	assert.Equal(t, before, gitIn(t, dir, "status", "--porcelain"), "a refused update writes nothing")
	assert.NotContains(t, readIgnore(t, dir), runsIgnore)

	allowed := NewRootCmd()
	allowed.SetOut(&out)
	allowed.SetArgs([]string{"update", "--dir", dir, "--yes", "--allow-behind"})
	require.NoError(t, allowed.Execute(), out.String())
	assert.Contains(t, readIgnore(t, dir), runsIgnore, "--allow-behind writes the harness files")
}

// AC-17: a level checkout updates as before.
func TestUpdateCmd_LevelCheckoutUpdates(t *testing.T) {
	withUpdateNotInCI(t)
	dir := t.TempDir()
	initCmd := NewRootCmd()
	initCmd.SetOut(&bytes.Buffer{})
	initCmd.SetArgs([]string{"init", "--dir", dir, "--project", "level-proj", "--platforms", "claude-code"})
	require.NoError(t, initCmd.Execute())
	behindRepo(t, dir, 0, 1)
	dropIgnoreLine(t, dir)

	var out bytes.Buffer
	update := NewRootCmd()
	update.SetOut(&out)
	update.SetArgs([]string{"update", "--dir", dir, "--yes"})
	require.NoError(t, update.Execute(), out.String())
	assert.Contains(t, readIgnore(t, dir), runsIgnore)
}

// runsIgnore is a managed .gitignore line update restores; its return shows
// that update wrote.
const runsIgnore = ".autopus/qa/runs/\n"

func readIgnore(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	require.NoError(t, err)
	return string(data)
}

func dropIgnoreLine(t *testing.T, dir string) {
	t.Helper()
	content := readIgnore(t, dir)
	require.Contains(t, content, runsIgnore)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(strings.Replace(content, runsIgnore, "", 1)), 0o644))
}

// A workspace refuses a behind target in preflight, before any repository is
// written, and passes --allow-behind on to each nested update.
func TestUpdateWorkspace_BehindTargetAndAllowBehind(t *testing.T) {
	withUpdateNotInCI(t)
	dir := t.TempDir()
	behindRepo(t, dir, 1, 0)
	cmd := newUpdateCmd()
	cmd.SetOut(&bytes.Buffer{})
	err := preflightWorkspaceTargetBehind(context.Background(), cmd, workspaceUpdateTarget{Path: "child", AbsPath: dir}, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "behind origin/main")

	assert.Equal(t, []string{"update"}, appendAllowBehind(cmd, []string{"update"}))
	require.NoError(t, cmd.Flags().Set(updateAllowBehindFlag, "true"))
	assert.Equal(t, []string{"update", "--allow-behind"}, appendAllowBehind(cmd, []string{"update"}))
	assert.NoError(t, guardUpdateBehind(cmd, dir))
}
