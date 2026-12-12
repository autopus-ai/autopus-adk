package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gitIn runs git in dir without the developer's configuration.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t.test"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	out, err := cmd.Output()
	require.NoError(t, err, "git %v", args)
	return string(out)
}

// AC-9, AC-10: `auto disk reclaim --branches` lists merged and pushed
// branches as a dry run, and --apply deletes only them.
func TestDiskReclaimBranches_DryRunThenApply(t *testing.T) {
	rf := newReclaimFixture(t)
	repo := rf.repo
	gitIn(t, repo, "remote", "add", "origin", filepath.Join(filepath.Dir(repo), "unreachable.git"))
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	gitIn(t, repo, "branch", "merged-1", "main")
	for _, name := range []string{"pushed-1", "local-only-1"} {
		gitIn(t, repo, "checkout", "-q", "-b", name, "main")
		require.NoError(t, os.WriteFile(filepath.Join(repo, name+".txt"), []byte(name), 0o644))
		gitIn(t, repo, "add", name+".txt")
		gitIn(t, repo, "commit", "-q", "-m", name)
	}
	gitIn(t, repo, "update-ref", "refs/remotes/origin/pushed-1", "pushed-1")
	gitIn(t, repo, "checkout", "-q", "main")
	localTip := strings.TrimSpace(gitIn(t, repo, "rev-parse", "local-only-1"))

	dry := runDiskCLI(t, "disk", "reclaim", "--branches", "--dir", repo)
	require.Equal(t, 0, dry.code, dry.stderr)
	assert.Contains(t, dry.stdout, "branch merged-1 reason=merged")
	assert.Contains(t, dry.stdout, "branch pushed-1 reason=pushed")
	assert.NotContains(t, dry.stdout, "local-only-1 reason")
	assert.Contains(t, dry.stdout, "dry-run; pass --apply")
	for _, name := range []string{"merged-1", "pushed-1", "local-only-1"} {
		assert.Contains(t, gitIn(t, repo, "branch", "--list", name), name, "a dry run deletes nothing")
	}

	applied := runDiskCLI(t, "disk", "reclaim", "--branches", "--apply", "--json", "--dir", repo)
	require.Equal(t, 0, applied.code, applied.stderr)
	var env struct {
		Data diskBranchData `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(applied.stdout), &env), applied.stdout)
	require.NotNil(t, env.Data.Result)
	assert.Equal(t, 2, env.Data.Result.Deleted)
	assert.Empty(t, gitIn(t, repo, "branch", "--list", "merged-1", "pushed-1"))
	assert.Equal(t, localTip, strings.TrimSpace(gitIn(t, repo, "rev-parse", "refs/heads/local-only-1")))
	// The fixture's worktree branches are checked out: never deleted.
	assert.Contains(t, gitIn(t, repo, "branch", "--list", "done"), "done")
	assert.DirExists(t, rf.harness, "--branches touches no worktree")
}

func TestDiskReclaimBranches_RefusesAutoAndOutsideRepo(t *testing.T) {
	rf := newReclaimFixture(t)
	bad := runDiskCLI(t, "disk", "reclaim", "--branches", "--auto", "--dir", rf.repo)
	assert.Equal(t, 1, bad.code)
	assert.Contains(t, bad.stderr, "--branches cannot be combined")

	outside := runDiskCLI(t, "disk", "reclaim", "--branches", "--dir", rf.plain)
	assert.Equal(t, 1, outside.code)
	assert.Contains(t, outside.stderr, "not in a git repository")
}

// A squash-merged branch is listed with its reason and restore command, and
// --apply logs the restore command to `auto disk log` before deleting it.
func TestDiskReclaimBranches_SquashMergedIsLoggedAndRestorable(t *testing.T) {
	rf := newReclaimFixture(t)
	repo := rf.repo
	gitIn(t, repo, "remote", "add", "origin", filepath.Join(filepath.Dir(repo), "unreachable.git"))
	gitIn(t, repo, "checkout", "-q", "-b", "squashed-1", "main")
	require.NoError(t, os.WriteFile(filepath.Join(repo, "s.txt"), []byte("s\n"), 0o644))
	gitIn(t, repo, "add", "s.txt")
	gitIn(t, repo, "commit", "-q", "-m", "s")
	gitIn(t, repo, "checkout", "-q", "main")
	gitIn(t, repo, "merge", "-q", "--squash", "squashed-1")
	gitIn(t, repo, "commit", "-q", "-m", "squash")
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	tip := strings.TrimSpace(gitIn(t, repo, "rev-parse", "squashed-1"))

	dry := runDiskCLI(t, "disk", "reclaim", "--branches", "--dir", repo)
	require.Equal(t, 0, dry.code, dry.stderr)
	assert.Contains(t, dry.stdout, "branch squashed-1 reason=squash_merged")
	assert.Contains(t, gitIn(t, repo, "branch", "--list", "squashed-1"), "squashed-1", "a dry run deletes nothing")

	applied := runDiskCLI(t, "disk", "reclaim", "--branches", "--apply", "--json", "--dir", repo)
	require.Equal(t, 0, applied.code, applied.stderr)
	var env struct {
		Data diskBranchData `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(applied.stdout), &env), applied.stdout)
	require.NotNil(t, env.Data.Result)
	require.Len(t, env.Data.Result.Restores, 1)
	assert.Empty(t, gitIn(t, repo, "branch", "--list", "squashed-1"))

	log := runDiskCLI(t, "disk", "log")
	require.Equal(t, 0, log.code, log.stderr)
	assert.Contains(t, log.stdout, env.Data.Result.Restores[0], "the restore command is in the event log")

	out, err := exec.Command("sh", "-c", "cd \"$1\" && "+env.Data.Result.Restores[0], "sh", repo).CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Equal(t, tip, strings.TrimSpace(gitIn(t, repo, "rev-parse", "refs/heads/squashed-1")))
}
