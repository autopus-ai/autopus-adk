package diskspace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// squashReclaimRepo builds a repository whose origin/main squash-merged the
// harness worktree "squashed" and the branch "sq-branch", merged the harness
// worktree "ancestor" by fast-forward, and holds neither the worktree nor
// the branch named unmerged.
func squashReclaimRepo(t *testing.T) (string, map[string]string) {
	t.Helper()
	repo := filepath.Join(canonicalTempDir(t), "repo")
	require.NoError(t, os.MkdirAll(repo, 0o755))
	gitT(t, repo, "init", "--initial-branch=main")
	gitT(t, repo, "remote", "add", "origin", filepath.Join(filepath.Dir(repo), "unreachable.git"))
	writeFile(t, filepath.Join(repo, "shared.txt"), "one\ntwo\nthree\nfour\nfive\n")
	writeFile(t, filepath.Join(repo, ".gitignore"), ".claude/\n")
	gitT(t, repo, "add", ".")
	gitT(t, repo, "commit", "-m", "seed")
	wt := map[string]string{}
	for _, name := range []string{"squashed", "ancestor", "unmerged"} {
		wt[name] = filepath.Join(repo, ".claude", "worktrees", name)
		gitT(t, repo, "worktree", "add", "-b", "wt-"+name, wt[name], "main")
		writeFile(t, filepath.Join(wt[name], name+".txt"), name+"\n")
		gitT(t, wt[name], "add", ".")
		gitT(t, wt[name], "commit", "-m", name)
	}
	// The same squash-merged commit, detached: removing it would leave the
	// commit unreachable, so only the branch one qualifies.
	wt["detached"] = filepath.Join(repo, ".claude", "worktrees", "detached")
	gitT(t, repo, "worktree", "add", "--detach", wt["detached"], "wt-squashed")
	gitT(t, repo, "branch", "sq-branch", "main")
	gitT(t, repo, "branch", "unmerged-branch", "wt-unmerged")
	gitT(t, repo, "checkout", "-q", "sq-branch")
	writeFile(t, filepath.Join(repo, "shared.txt"), "one\nTWO\nthree\nfour\nfive\n")
	gitT(t, repo, "commit", "-q", "-am", "sq")
	gitT(t, repo, "checkout", "-q", "main")
	gitT(t, repo, "merge", "-q", "--ff-only", "wt-ancestor")
	for _, name := range []string{"wt-squashed", "sq-branch"} {
		gitT(t, repo, "merge", "-q", "--squash", name)
		gitT(t, repo, "commit", "-q", "-m", "squash "+name)
	}
	// main edits the file the squashed branch changed, on a line not next to
	// its change (git conflicts on adjacent lines).
	writeFile(t, filepath.Join(repo, "shared.txt"), "one\nTWO\nthree\nfour\nFIVE\n")
	gitT(t, repo, "commit", "-q", "-am", "later")
	gitT(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	return repo, wt
}

func squashReclaimInput(repo string) WorktreeReclaimInput {
	return WorktreeReclaimInput{Run: hermeticRunner, ProjectDir: repo, Cwd: repo, Now: time.Now().Add(400 * time.Minute),
		IdleMinutes: 360, UID: os.Getuid()}
}

func TestScanWorktreeReclaim_SquashMergedWorktree(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, wt := squashReclaimRepo(t)
	scan := ScanWorktreeReclaim(ctx, squashReclaimInput(repo))
	merges := map[string]string{}
	for _, c := range scan.Candidates {
		assert.Equal(t, ReasonMergedIdle, c.Reason, c.Path)
		merges[c.Path] = c.Merge
	}
	assert.Equal(t, map[string]string{wt["squashed"]: MergeSquash, wt["ancestor"]: MergeAncestor}, merges)
	assert.Equal(t, 2, scan.Skipped[SkipUnmerged], "the unmerged and the detached squash-merged worktrees are kept")

	counters := ApplyWorktrees(ctx, hermeticRunner, scan.Candidates, nil, os.Getuid(), nil)
	assert.Equal(t, 2, counters.Worktrees, counters.Failures)
	assert.NoDirExists(t, wt["squashed"])
	assert.DirExists(t, wt["unmerged"])
	assert.DirExists(t, wt["detached"])
	gitT(t, repo, "rev-parse", "--verify", "refs/heads/wt-squashed") // the branch is kept
}

func TestApplyWorktrees_SquashUndoneSinceScanIsKept(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, wt := squashReclaimRepo(t)
	scan := ScanWorktreeReclaim(ctx, squashReclaimInput(repo))
	var squashed []ReclaimCandidate
	for _, c := range scan.Candidates {
		if c.Path == wt["squashed"] {
			squashed = append(squashed, c)
		}
	}
	require.Len(t, squashed, 1)
	// The base moves back before the squash: the change is no longer in it.
	gitT(t, repo, "update-ref", "refs/remotes/origin/main", "main~3")
	counters := ApplyWorktrees(ctx, hermeticRunner, squashed, nil, os.Getuid(), nil)
	assert.Equal(t, 1, counters.SkippedChanged)
	assert.DirExists(t, wt["squashed"])
}

func TestBranches_SquashMergedIsLoggedThenDeleted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, _ := squashReclaimRepo(t)
	tip := strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/sq-branch"))
	scan := ScanBranches(ctx, hermeticRunner, repo)
	byName := map[string]BranchCandidate{}
	for _, c := range scan.Candidates {
		byName[c.Name] = c
	}
	require.Contains(t, byName, "sq-branch")
	assert.Equal(t, ReasonBranchSquashMerged, byName["sq-branch"].Reason)
	assert.Equal(t, restoreCommand(repo, "sq-branch", tip), byName["sq-branch"].Restore)
	assert.NotContains(t, byName, "unmerged-branch")
	assert.Equal(t, 1, scan.Skipped[SkipBranchLocalOnly], "unmerged-branch is kept")

	failing := func(BranchCandidate) error { return errors.New("state dir unavailable") }
	kept := ApplyBranches(ctx, hermeticRunner, scan, failing)
	assert.Equal(t, 1, kept.Failed)
	assert.Equal(t, tip, strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/sq-branch")), "an unlogged branch is kept")

	var logged []BranchCandidate
	deleted := ApplyBranches(ctx, hermeticRunner, scan, func(c BranchCandidate) error {
		logged = append(logged, c)
		_, err := hermeticRunner(ctx, repo, nil, "git", "rev-parse", "--verify", "refs/heads/"+c.Name)
		require.NoError(t, err, "the record is written while the branch still exists")
		return nil
	})
	assert.Equal(t, 1, deleted.Deleted, deleted.Failures)
	require.Len(t, logged, 1)
	assert.Equal(t, []string{logged[0].Restore}, deleted.Restores)
	_, err := hermeticRunner(ctx, repo, nil, "git", "rev-parse", "--verify", "refs/heads/sq-branch")
	require.Error(t, err)

	out, err := hermeticRunner(ctx, repo, nil, "sh", "-c", deleted.Restores[0])
	require.NoError(t, err, string(out))
	assert.Equal(t, tip, strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/sq-branch")))
}
