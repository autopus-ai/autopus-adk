package diskspace

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// branchRepo builds a repository with origin/main (written with update-ref,
// so nothing is fetched) and branches covering every branch reclaim rule.
// The main worktree is on cur, merged; wt-branch is merged and checked out in
// a linked worktree.
func branchRepo(t *testing.T) (repo string, tips map[string]string) {
	t.Helper()
	repo = filepath.Join(canonicalTempDir(t), "repo")
	require.NoError(t, os.MkdirAll(repo, 0o755))
	gitT(t, repo, "init", "--initial-branch=main")
	gitT(t, repo, "remote", "add", "origin", filepath.Join(filepath.Dir(repo), "unreachable.git"))
	writeFile(t, filepath.Join(repo, "a.txt"), "a\n")
	gitT(t, repo, "add", ".")
	gitT(t, repo, "commit", "-m", "seed")
	commit := func(branch, file string) {
		gitT(t, repo, "checkout", "-q", "-b", branch, "main")
		writeFile(t, filepath.Join(repo, file), branch+"\n")
		gitT(t, repo, "add", file)
		gitT(t, repo, "commit", "-m", branch)
	}
	commit("merged-1", "m.txt")
	gitT(t, repo, "checkout", "-q", "main")
	gitT(t, repo, "merge", "-q", "--ff-only", "merged-1")
	gitT(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	commit("pushed-1", "p.txt")
	gitT(t, repo, "update-ref", "refs/remotes/origin/pushed-1", "pushed-1")
	commit("ahead-1", "h.txt")
	gitT(t, repo, "update-ref", "refs/remotes/origin/ahead-1", "ahead-1")
	writeFile(t, filepath.Join(repo, "h2.txt"), "more\n")
	gitT(t, repo, "add", "h2.txt")
	gitT(t, repo, "commit", "-m", "more")
	commit("local-only-1", "l.txt")
	gitT(t, repo, "branch", "wt-branch", "main")
	gitT(t, repo, "worktree", "add", filepath.Join(filepath.Dir(repo), "wt"), "wt-branch")
	gitT(t, repo, "checkout", "-q", "-b", "cur", "main")
	gitT(t, repo, "config", "branch.pushed-1.remote", "origin")
	gitT(t, repo, "config", "branch.pushed-1.merge", "refs/heads/pushed-1")
	tips = map[string]string{}
	for _, name := range []string{"main", "merged-1", "pushed-1", "ahead-1", "local-only-1", "wt-branch", "cur"} {
		tips[name] = strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/"+name))
	}
	return repo, tips
}

func branchNames(cands []BranchCandidate) map[string]string {
	out := map[string]string{}
	for _, c := range cands {
		out[c.Name] = c.Reason
	}
	return out
}

func TestScanBranches_SelectsOnlyBranchesWithNoUniqueCommits(t *testing.T) {
	t.Parallel()
	repo, _ := branchRepo(t)
	scan := ScanBranches(context.Background(), hermeticRunner, repo)
	require.True(t, scan.Root.Available())
	assert.Equal(t, "origin/main", scan.Base)
	assert.Equal(t, map[string]string{"merged-1": ReasonBranchMerged, "pushed-1": ReasonBranchPushed}, branchNames(scan.Candidates))
	assert.Equal(t, map[string]int{SkipBranchCheckedOut: 2, SkipBranchDefault: 1, SkipBranchLocalOnly: 2}, scan.Skipped)
}

func TestApplyBranches_DeletesSelectedKeepsTheRest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, tips := branchRepo(t)
	scan := ScanBranches(ctx, hermeticRunner, repo)

	counters := ApplyBranches(ctx, hermeticRunner, scan, nil)
	assert.Equal(t, BranchCounters{Deleted: 2}, counters)
	list := gitT(t, repo, "for-each-ref", "--format=%(refname:short) %(objectname)", "refs/heads")
	for _, gone := range []string{"merged-1", "pushed-1"} {
		assert.NotContains(t, list, gone+" ")
	}
	for _, kept := range []string{"main", "ahead-1", "local-only-1", "wt-branch", "cur"} {
		assert.Contains(t, list, kept+" "+tips[kept])
	}
	config := gitT(t, repo, "config", "--list", "--local")
	assert.NotContains(t, config, "branch.pushed-1.")
	assert.Contains(t, strings.TrimSpace(gitT(t, repo, "symbolic-ref", "HEAD")), "refs/heads/cur")
}

// A branch that moved, or whose remote-tracking ref went away, after the scan
// is kept: the re-check and the compare-and-swap both refuse.
func TestApplyBranches_RecheckKeepsChangedBranches(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, tips := branchRepo(t)
	scan := ScanBranches(ctx, hermeticRunner, repo)
	require.Len(t, scan.Candidates, 2)
	gitT(t, repo, "update-ref", "-d", "refs/remotes/origin/pushed-1")
	gitT(t, repo, "update-ref", "refs/heads/merged-1", tips["local-only-1"])

	counters := ApplyBranches(ctx, hermeticRunner, scan, nil)
	assert.Equal(t, BranchCounters{SkippedChanged: 2}, counters)
	assert.Equal(t, tips["pushed-1"], strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/pushed-1")))
	assert.Equal(t, tips["local-only-1"], strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/merged-1")))
}

// A symbolic branch ref is never selected, and neither is the branch it names:
// deleting through it would delete the current or the default branch.
func TestScanBranches_SymbolicRefsKeepTheirTargets(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, tips := branchRepo(t)
	gitT(t, repo, "symbolic-ref", "refs/heads/alias", "refs/heads/cur")
	gitT(t, repo, "symbolic-ref", "refs/heads/trunk", "refs/heads/main")
	gitT(t, repo, "symbolic-ref", "refs/heads/pin", "refs/heads/merged-1")

	scan := ScanBranches(ctx, hermeticRunner, repo)
	assert.Equal(t, map[string]string{"pushed-1": ReasonBranchPushed}, branchNames(scan.Candidates))
	assert.Equal(t, 3, scan.Skipped[SkipBranchSymref])

	assert.Equal(t, BranchCounters{Deleted: 1}, ApplyBranches(ctx, hermeticRunner, scan, nil))
	for _, kept := range []string{"cur", "main", "merged-1"} {
		assert.Equal(t, tips[kept], strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/"+kept)), kept)
	}
}

// A branch held by an in-progress rebase or bisect is in use although its
// worktree lists only a detached HEAD; git branch -D refuses it too.
func TestScanBranches_RebaseAndBisectKeepTheirBranches(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := filepath.Join(canonicalTempDir(t), "repo")
	require.NoError(t, os.MkdirAll(repo, 0o755))
	gitT(t, repo, "init", "--initial-branch=main")
	gitT(t, repo, "remote", "add", "origin", filepath.Join(filepath.Dir(repo), "unreachable.git"))
	writeFile(t, filepath.Join(repo, "a.txt"), "seed\n")
	gitT(t, repo, "add", ".")
	gitT(t, repo, "commit", "-m", "seed")
	seed := strings.TrimSpace(gitT(t, repo, "rev-parse", "HEAD"))
	gitT(t, repo, "branch", "feat")
	for _, n := range []string{"1", "2", "3", "4"} {
		writeFile(t, filepath.Join(repo, "a.txt"), "main "+n+"\n")
		gitT(t, repo, "commit", "-am", "main "+n)
	}
	gitT(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	gitT(t, repo, "branch", "topic", "main")
	gitT(t, repo, "branch", "done", "main")
	wt := filepath.Join(filepath.Dir(repo), "wt")
	gitT(t, repo, "worktree", "add", wt, "feat")
	writeFile(t, filepath.Join(wt, "a.txt"), "feat\n")
	gitT(t, wt, "commit", "-am", "feat")
	gitT(t, repo, "update-ref", "refs/remotes/origin/feat", "feat")
	_, rebaseErr := hermeticRunner(ctx, wt, nil, "git", "rebase", "origin/main")
	require.Error(t, rebaseErr, "the rebase stops on its conflict")
	gitT(t, repo, "checkout", "-q", "topic")
	gitT(t, repo, "bisect", "start", "HEAD", seed)
	require.Contains(t, gitT(t, repo, "worktree", "list", "--porcelain"), "detached")

	scan := ScanBranches(ctx, hermeticRunner, repo)
	assert.Equal(t, map[string]string{"done": ReasonBranchMerged}, branchNames(scan.Candidates))
	assert.Equal(t, BranchCounters{Deleted: 1}, ApplyBranches(ctx, hermeticRunner, scan, nil))
	assert.Contains(t, gitT(t, repo, "branch", "--list", "feat", "topic"), "feat")
	assert.Contains(t, gitT(t, repo, "branch", "--list", "feat", "topic"), "topic")
}

func TestScanBranches_OutsideARepository(t *testing.T) {
	t.Parallel()
	scan := ScanBranches(context.Background(), hermeticRunner, canonicalTempDir(t))
	assert.Equal(t, ReasonNotAGitRepository, scan.Root.Reason)
	assert.Empty(t, scan.Candidates)
	assert.Equal(t, BranchCounters{}, ApplyBranches(context.Background(), hermeticRunner, scan, nil))
}
