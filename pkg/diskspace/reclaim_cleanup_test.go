package diskspace

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cleanupRepo builds a repository whose default remote branch is origin/main
// (written with update-ref, so nothing is fetched) and harness worktrees that
// exercise regenerable QA output and pushed-but-unmerged branches.
func cleanupRepo(t *testing.T) (string, map[string]string) {
	t.Helper()
	repo := filepath.Join(canonicalTempDir(t), "repo")
	require.NoError(t, os.MkdirAll(repo, 0o755))
	gitT(t, repo, "init", "--initial-branch=main")
	writeFile(t, filepath.Join(repo, "tracked.txt"), "seed\n")
	writeFile(t, filepath.Join(repo, ".autopus", "qa", "hunt", "tracked.md"), "tracked\n")
	writeFile(t, filepath.Join(repo, ".autopus", "qa", "test-scenarios", "INTENT-seed.yaml"), "seed\n")
	gitT(t, repo, "add", ".")
	gitT(t, repo, "commit", "-m", "seed")
	gitT(t, repo, "remote", "add", "origin", filepath.Join(filepath.Dir(repo), "unreachable.git"))
	gitT(t, repo, "update-ref", "refs/remotes/origin/main", "main")
	names := []string{"output", "intent", "notes", "modified", "link", "pushed", "upstream", "ahead", "local", "recent"}
	wt := map[string]string{}
	for _, name := range names {
		wt[name] = filepath.Join(repo, ".claude", "worktrees", name)
		gitT(t, repo, "worktree", "add", "-b", "br-"+name, wt[name], "main")
	}
	output := func(dir string) {
		writeFile(t, filepath.Join(dir, ".autopus", "qa", "generate", "INTENT-x", "rejected-reply.txt"), "r\n")
		writeFile(t, filepath.Join(dir, ".autopus", "qa", "hunt", "findings", "f1", "repro.sh"), "exit 1\n")
		writeFile(t, filepath.Join(dir, ".autopus", "qa", "test-scenarios", "candidates", "INTENT-x.yaml"), "c\n")
		writeFile(t, filepath.Join(dir, ".autopus", "qa", "scenarios", "candidates", "s1.yaml"), "c\n")
	}
	for _, name := range []string{"output", "intent", "notes", "modified", "link", "pushed"} {
		output(wt[name])
	}
	writeFile(t, filepath.Join(wt["intent"], ".autopus", "qa", "test-scenarios", "INTENT-login.yaml"), "authored\n")
	writeFile(t, filepath.Join(wt["notes"], "notes.txt"), "mine\n")
	writeFile(t, filepath.Join(wt["modified"], ".autopus", "qa", "hunt", "tracked.md"), "changed\n")
	require.NoError(t, os.Symlink(filepath.Join(repo, "tracked.txt"), filepath.Join(wt["link"], ".autopus", "qa", "hunt", "link")))
	for _, name := range []string{"pushed", "upstream", "ahead", "local", "recent"} {
		writeFile(t, filepath.Join(wt[name], "exp.txt"), name+"\n")
		gitT(t, wt[name], "add", "exp.txt")
		gitT(t, wt[name], "commit", "-m", "exp")
	}
	// pushed and recent match refs/remotes/origin/<branch>; upstream has a
	// configured upstream under another name; ahead has one commit more.
	gitT(t, repo, "update-ref", "refs/remotes/origin/br-pushed", "br-pushed")
	gitT(t, repo, "update-ref", "refs/remotes/origin/br-recent", "br-recent")
	gitT(t, repo, "update-ref", "refs/remotes/origin/elsewhere", "br-upstream")
	gitT(t, repo, "config", "branch.br-upstream.remote", "origin")
	gitT(t, repo, "config", "branch.br-upstream.merge", "refs/heads/elsewhere")
	gitT(t, repo, "update-ref", "refs/remotes/origin/br-ahead", "br-ahead")
	writeFile(t, filepath.Join(wt["ahead"], "more.txt"), "more\n")
	gitT(t, wt["ahead"], "add", "more.txt")
	gitT(t, wt["ahead"], "commit", "-m", "more")
	// recent was written 10 minutes before the clock cleanupNow sets.
	recent := cleanupNow.Add(-10 * time.Minute)
	require.NoError(t, os.Chtimes(filepath.Join(wt["recent"], "exp.txt"), recent, recent))
	return repo, wt
}

// cleanupNow runs the reclaim clock 400 minutes ahead of the fixture files.
var cleanupNow = time.Now().Add(400 * time.Minute)

func cleanupInput(repo string, wt map[string]string, now time.Time) WorktreeReclaimInput {
	return WorktreeReclaimInput{Run: hermeticRunner, ProjectDir: repo, Cwd: repo, Now: now, IdleMinutes: 360,
		UID: os.Getuid(), Cwds: func(context.Context) ([]string, error) { return nil, nil }}
}

func TestScanWorktreeReclaim_HarnessOutputAndPushed(t *testing.T) {
	t.Parallel()
	repo, wt := cleanupRepo(t)
	scan := ScanWorktreeReclaim(context.Background(), cleanupInput(repo, wt, cleanupNow))
	got := reasons(scan.Candidates)
	assert.Equal(t, map[string]string{
		wt["output"]: ReasonMergedIdle, wt["pushed"]: ReasonPushedIdle, wt["upstream"]: ReasonPushedIdle,
	}, got)
	// intent, notes, modified, and link are dirty; ahead and local unmerged.
	assert.Equal(t, map[string]int{SkipDirty: 4, SkipUnmerged: 2, SkipRecent: 1}, scan.Skipped)
	for _, c := range scan.Candidates {
		if c.Path == wt["output"] || c.Path == wt["pushed"] {
			assert.Len(t, c.harnessOutput, 4, c.Path)
		}
	}
}

func TestApplyWorktrees_RemovesHarnessOutputAndPushedKeepsBranches(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, wt := cleanupRepo(t)
	pushedTip := strings.TrimSpace(gitT(t, repo, "rev-parse", "br-pushed"))
	scan := ScanWorktreeReclaim(ctx, cleanupInput(repo, wt, cleanupNow))

	counters := ApplyWorktrees(ctx, hermeticRunner, scan.Candidates, nil, os.Getuid(), nil)
	assert.Equal(t, 3, counters.Worktrees, counters.Failures)
	assert.Zero(t, counters.Failed)
	for _, name := range []string{"output", "pushed", "upstream"} {
		assert.NoDirExists(t, wt[name])
	}
	for _, name := range []string{"intent", "notes", "modified", "link", "ahead", "local", "recent"} {
		assert.DirExists(t, wt[name])
	}
	assert.FileExists(t, filepath.Join(wt["intent"], ".autopus", "qa", "test-scenarios", "INTENT-login.yaml"))
	assert.FileExists(t, filepath.Join(wt["intent"], ".autopus", "qa", "hunt", "findings", "f1", "repro.sh"))
	assert.Equal(t, pushedTip, strings.TrimSpace(gitT(t, repo, "rev-parse", "br-pushed")), "the branch is kept")
	assert.NotContains(t, gitT(t, repo, "worktree", "list", "--porcelain"), wt["output"])
}

// A file added under harness output after the scan, or a remote ref that
// moved, keeps the worktree: the re-check compares file for file.
func TestApplyWorktrees_RecheckRefusesChangedOutputOrRemote(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, wt := cleanupRepo(t)
	scan := ScanWorktreeReclaim(ctx, cleanupInput(repo, wt, cleanupNow))
	require.Len(t, scan.Candidates, 3)
	writeFile(t, filepath.Join(wt["output"], ".autopus", "qa", "hunt", "late.txt"), "late\n")
	gitT(t, repo, "update-ref", "-d", "refs/remotes/origin/br-pushed")

	// Make the activity old again so only the changed facts can refuse.
	old := time.Now().Add(-time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(wt["output"], ".autopus", "qa", "hunt", "late.txt"), old, old))
	counters := ApplyWorktrees(ctx, hermeticRunner, scan.Candidates, nil, os.Getuid(), nil)
	assert.Equal(t, 1, counters.Worktrees)
	assert.Equal(t, 2, counters.SkippedChanged)
	assert.DirExists(t, wt["output"])
	assert.FileExists(t, filepath.Join(wt["output"], ".autopus", "qa", "hunt", "findings", "f1", "repro.sh"))
	assert.DirExists(t, wt["pushed"])
	assert.NoDirExists(t, wt["upstream"])
}

func TestUnderHarnessOutput(t *testing.T) {
	t.Parallel()
	for rel, want := range map[string]bool{
		".autopus/qa/hunt/report.md":                   true,
		".autopus/qa/generate/X/rejected-reply.txt":    true,
		".autopus/qa/test-scenarios/candidates/a.yaml": true,
		".autopus/qa/test-scenarios/INTENT-a.yaml":     false,
		".autopus/qa/hunt/":                            false,
		".autopus/qa/hunt/../../x":                     false,
		".autopus/qa/scenarios/candidates/sub/":        false,
		".autopus/qa/journeys/a.yaml":                  false,
		"src/.autopus/qa/hunt/report.md":               false,
		".autopus/qa/runs/x.json":                      false,
	} {
		assert.Equal(t, want, underHarnessOutput(rel, false), rel)
	}
	assert.True(t, underHarnessOutput(".autopus/qa/scenarios/candidates/sub/", true))
	assert.False(t, underHarnessOutput(".autopus/qa/", true))
}

// A worktree outside the harness directories whose only untracked files are
// harness output inside a wholly untracked .autopus/ is not held back as
// ignored_files; another untracked file still keeps it.
func TestScanWorktreeReclaim_WideHarnessOutputOnly(t *testing.T) {
	t.Parallel()
	repo, wt := wideRepo(t)
	writeFile(t, filepath.Join(wt["merged"], ".autopus", "qa", "hunt", "f.md"), "finding\n")
	none := func(context.Context) ([]string, error) { return nil, nil }
	scan := ScanWorktreeReclaim(context.Background(), wideInput(repo, wt, time.Now().Add(400*time.Minute), none))
	assert.Equal(t, ReasonMergedLinked, reasons(scan.Candidates)[wt["merged"]])

	writeFile(t, filepath.Join(wt["merged"], ".autopus", "notes.md"), "mine\n")
	scan = ScanWorktreeReclaim(context.Background(), wideInput(repo, wt, time.Now().Add(400*time.Minute), none))
	assert.NotContains(t, reasons(scan.Candidates), wt["merged"])
}

// A harness output file that cannot be deleted fails the worktree loudly
// instead of counting it as changed.
func TestApplyWorktrees_HarnessOutputRemovalFailureIsReported(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, wt := cleanupRepo(t)
	scan := ScanWorktreeReclaim(ctx, cleanupInput(repo, wt, cleanupNow))
	var output []ReclaimCandidate
	for _, c := range scan.Candidates {
		if c.Path == wt["output"] {
			output = append(output, c)
		}
	}
	require.Len(t, output, 1)
	hunt := filepath.Join(wt["output"], ".autopus", "qa", "hunt", "findings", "f1")
	require.NoError(t, os.Chmod(hunt, 0o555))
	t.Cleanup(func() { _ = os.Chmod(hunt, 0o755) })

	counters := ApplyWorktrees(ctx, hermeticRunner, output, nil, os.Getuid(), nil)
	assert.Equal(t, 1, counters.Failed)
	assert.NotEmpty(t, counters.Failures)
	assert.DirExists(t, wt["output"])
}

// An agent-locked worktree whose locking process is gone qualifies when it is
// pushed, not only when merged; an unpushed one stays.
func TestScanWorktreeReclaim_AgentLockedPushed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, wt := cleanupRepo(t)
	gitT(t, repo, "worktree", "lock", "--reason", agentReason("upstream", "111"), wt["upstream"])
	gitT(t, repo, "worktree", "lock", "--reason", agentReason("local", "111"), wt["local"])
	in := cleanupInput(repo, wt, cleanupNow)
	in.Alive = fakeAlive

	scan := ScanWorktreeReclaim(ctx, in)
	got := reasons(scan.Candidates)
	assert.Equal(t, ReasonAgentDead, got[wt["upstream"]])
	assert.NotContains(t, got, wt["local"])

	counters := ApplyWorktrees(ctx, hermeticRunner, scan.Candidates, nil, os.Getuid(), nil)
	assert.Equal(t, len(scan.Candidates), counters.Worktrees, counters.Failures)
	assert.NoDirExists(t, wt["upstream"])
	assert.DirExists(t, wt["local"])
}
