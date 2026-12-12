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

// squashRepo builds, with real git, a repository whose origin/main holds
// squash merges, and branches covering every squash rule. Each branch name is
// what it is: squashed, squashed-then-edited (main later edited another line
// of the same file), bundle-a and bundle-b (merged into a bundle branch that
// was squash-merged), unmerged, reverted (squashed then reverted on main),
// partial (main changed both its files, but not as it did), empty (an empty
// commit), conflict (squashed, then main rewrote the same
// line), and ancestor (merged by fast-forward).
func squashRepo(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(canonicalTempDir(t), "repo")
	require.NoError(t, os.MkdirAll(repo, 0o755))
	gitT(t, repo, "init", "--initial-branch=main")
	gitT(t, repo, "remote", "add", "origin", filepath.Join(filepath.Dir(repo), "unreachable.git"))
	for _, f := range []string{"s", "e", "r", "c", "p"} {
		writeFile(t, filepath.Join(repo, f+".txt"), "one\ntwo\nthree\nfour\nfive\n")
	}
	gitT(t, repo, "add", ".")
	gitT(t, repo, "commit", "-m", "seed")
	branch := func(name string, edit func()) {
		gitT(t, repo, "checkout", "-q", "-b", name, "main")
		edit()
		gitT(t, repo, "add", "-A")
		gitT(t, repo, "commit", "-q", "-m", name+" 1")
		writeFile(t, filepath.Join(repo, name+".new"), name+"\n")
		gitT(t, repo, "add", "-A")
		gitT(t, repo, "commit", "-q", "-m", name+" 2")
		gitT(t, repo, "checkout", "-q", "main")
	}
	line2 := func(file, text string) func() {
		return func() { writeFile(t, filepath.Join(repo, file), "one\n"+text+"\nthree\nfour\nfive\n") }
	}
	squash := func(name string) {
		gitT(t, repo, "merge", "-q", "--squash", name)
		gitT(t, repo, "commit", "-q", "-m", "squash "+name)
	}
	branch("squashed", line2("s.txt", "TWO"))
	branch("squashed-then-edited", line2("e.txt", "TWO"))
	branch("reverted", line2("r.txt", "TWO"))
	branch("conflict", line2("c.txt", "TWO"))
	branch("partial", line2("p.txt", "TWO"))
	branch("unmerged", func() { writeFile(t, filepath.Join(repo, "u.txt"), "u\n") })
	branch("bundle-a", func() { writeFile(t, filepath.Join(repo, "a.txt"), "a\n") })
	branch("bundle-b", func() { writeFile(t, filepath.Join(repo, "b.txt"), "b\n") })
	gitT(t, repo, "checkout", "-q", "-b", "bundle", "bundle-a")
	gitT(t, repo, "merge", "-q", "--no-edit", "bundle-b")
	gitT(t, repo, "checkout", "-q", "main")
	for _, name := range []string{"squashed", "squashed-then-edited", "reverted", "conflict", "bundle"} {
		squash(name)
	}
	gitT(t, repo, "revert", "--no-edit", "HEAD~2")                              // reverts the squash of reverted
	writeFile(t, filepath.Join(repo, "e.txt"), "one\nTWO\nthree\nfour\nFIVE\n") // same file, another line
	writeFile(t, filepath.Join(repo, "c.txt"), "one\n2\nthree\nfour\nfive\n")   // the same line again
	writeFile(t, filepath.Join(repo, "p.txt"), "one\ntwo\nthree\nfour\nFIVE\n") // partial's file, not its change
	writeFile(t, filepath.Join(repo, "partial.new"), "partial\n")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "later edits")
	gitT(t, repo, "checkout", "-q", "-b", "empty", "main")
	gitT(t, repo, "commit", "-q", "--allow-empty", "-m", "nothing")
	gitT(t, repo, "checkout", "-q", "main")
	gitT(t, repo, "checkout", "-q", "-b", "ancestor", "main")
	writeFile(t, filepath.Join(repo, "f.txt"), "ff\n")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-q", "-m", "ancestor")
	gitT(t, repo, "checkout", "-q", "main")
	gitT(t, repo, "merge", "-q", "--ff-only", "ancestor")
	gitT(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	gitT(t, repo, "checkout", "-q", "--detach")
	return repo
}

// looseObjects counts the repository's loose and packed object files.
func looseObjects(t *testing.T, repo string) int {
	t.Helper()
	n := 0
	require.NoError(t, filepath.Walk(filepath.Join(repo, ".git", "objects"), func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			n++
		}
		return err
	}))
	return n
}

func TestSquashMerged_RealGitFixtures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := squashRepo(t)
	base := "refs/remotes/origin/main"
	before := looseObjects(t, repo)
	want := map[string]bool{
		"squashed": true, "squashed-then-edited": true, "bundle-a": true, "bundle-b": true, "bundle": true,
		"unmerged": false, "reverted": false, "partial": false, "empty": false, "conflict": false, "ancestor": false,
	}
	for name, squashed := range want {
		assert.Equal(t, squashed, squashMerged(ctx, hermeticRunner, repo, "refs/heads/"+name, base), name)
		// A candidate selected as merged never passes on a squash merge.
		assert.Equal(t, name == "ancestor", inBase(ctx, hermeticRunner, repo, "refs/heads/"+name, base, MergeAncestor), name)
		assert.Equal(t, squashed || name == "ancestor", inBase(ctx, hermeticRunner, repo, "refs/heads/"+name, base, MergeSquash), name)
	}
	assert.Equal(t, before, looseObjects(t, repo), "merge-tree writes only to its quarantine")

	// The conflict branch merges cleanly into the base as it was before the
	// later edit: the conflict alone keeps it.
	assert.True(t, squashMerged(ctx, hermeticRunner, repo, "refs/heads/conflict", "HEAD~2"))
	assert.False(t, inBase(ctx, hermeticRunner, repo, "refs/heads/squashed", "refs/remotes/origin/nosuch", MergeSquash),
		"a git failure is never merged")
}

func TestRestoreCommand_RecreatesTheBranchFromAnywhere(t *testing.T) {
	t.Parallel()
	repo := squashRepo(t)
	elsewhere := canonicalTempDir(t)
	tip := strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/squashed"))
	for _, name := range []string{"we$ird;name", "-dash", "HEAD"} {
		cmd := restoreCommand(repo, name, tip)
		out, err := hermeticRunner(context.Background(), elsewhere, nil, "sh", "-c", cmd)
		require.NoError(t, err, "%s: %s", cmd, out)
		assert.Equal(t, tip, strings.TrimSpace(gitT(t, repo, "rev-parse", "refs/heads/"+name)), cmd)
	}
}
