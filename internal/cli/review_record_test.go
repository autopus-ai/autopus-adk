package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runReview runs `auto review <args>` in dir and returns its output and
// process exit code.
func runReview(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	t.Chdir(dir)
	cmd := newReviewCmd()
	cmd.SetArgs(args)
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		code = exitCodeForError(err)
	}
	return out.String(), errOut.String(), code
}

func reviewGitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return strings.TrimSpace(string(out))
}

func reviewRecordPath(t *testing.T, dir, sha string) string {
	t.Helper()
	common := reviewGitT(t, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	return filepath.Join(common, filepath.FromSlash(reviewRecordRel(sha)))
}

func reviewCommit(t *testing.T, dir, msg string) string {
	t.Helper()
	reviewGitT(t, dir, "add", "-A")
	reviewGitT(t, dir, "commit", "-qm", msg)
	return reviewGitT(t, dir, "rev-parse", "HEAD")
}

// A pass is recorded only for a commit whose tree the Stop hook's last run
// judged and passed: no run, and a run on another tree, are refused and
// write nothing; the same run is accepted once exactly that work is
// committed.
func TestReviewRecord_PassNeedsAPassingRunOnTheHeadTree(t *testing.T) {
	isolateStop(t)
	session := "review-record-pass"
	t.Cleanup(func() { resetStopState(session) })
	dir := newStopRepo(t, "package stopgate\n\nfunc Add(a, b int) int { return b + a }\n")
	base := reviewGitT(t, dir, "rev-parse", "HEAD")
	pass := []string{"record", "--head", "HEAD", "--verdict", "pass", "--evidence", "reviewer found nothing"}

	_, errOut, code := runReview(t, dir, pass...)
	assert.Equal(t, 3, code)
	assert.Contains(t, errOut, "not_run")
	assert.NoFileExists(t, reviewRecordPath(t, dir, base))

	require.Empty(t, runStop(t, dir, session).Decision)
	_, errOut, code = runReview(t, dir, pass...)
	assert.Equal(t, 3, code, "HEAD is still the base commit, not the tree that passed")
	assert.Contains(t, errOut, "other_tree")
	assert.NoFileExists(t, reviewRecordPath(t, dir, base))

	head := reviewCommit(t, dir, "fix")
	_, errOut, code = runReview(t, dir, pass...)
	require.Equal(t, 0, code, errOut)
	path := reviewRecordPath(t, dir, head)
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	var rec reviewRecord
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &rec))
	assert.Equal(t, head, rec.Head)
	assert.Equal(t, reviewGitT(t, dir, "rev-parse", "HEAD^{tree}"), rec.Tree)
	assert.Equal(t, verdictPass, rec.Verdict)
	require.NotNil(t, rec.Verification)
	assert.Equal(t, rec.Tree, rec.Verification.ContentTree)
	assert.Equal(t, lastPass, rec.Verification.Kind)
}

// A run that failed on the head's tree is not a pass; a changes verdict
// needs no run at all.
func TestReviewRecord_AFailedRunIsNotAPass(t *testing.T) {
	isolateStop(t)
	session := "review-record-fail"
	t.Cleanup(func() { resetStopState(session) })
	dir := newStopRepo(t, addMinus)
	require.Equal(t, "block", runStop(t, dir, session).Decision)
	head := reviewCommit(t, dir, "broken")

	_, errOut, code := runReview(t, dir, "record", "--head", head, "--verdict", "pass", "--evidence", "x")
	assert.Equal(t, 3, code)
	assert.Contains(t, errOut, "not_passed")
	assert.NoFileExists(t, reviewRecordPath(t, dir, head))

	_, errOut, code = runReview(t, dir, "record", "--head", head[:10], "--verdict", "changes", "--evidence", "Add subtracts")
	require.Equal(t, 0, code, errOut)
	assert.FileExists(t, reviewRecordPath(t, dir, head), "a short revision is stored under the full commit id")
}

// The record is written through the safe write helper: a symlinked
// directory or file on its path is refused, and nothing lands outside.
func TestReviewRecord_RefusesSymlinksOnTheWritePath(t *testing.T) {
	dir := newStopRepo(t, "")
	head := reviewGitT(t, dir, "rev-parse", "HEAD")
	path := reviewRecordPath(t, dir, head)
	changes := []string{"record", "--head", "HEAD", "--verdict", "changes", "--evidence", "x"}

	outside := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Dir(filepath.Dir(path)))) // <common>/autopus
	_, _, code := runReview(t, dir, changes...)
	assert.NotEqual(t, 0, code)
	entries, err := os.ReadDir(outside)
	require.NoError(t, err)
	assert.Empty(t, entries)

	require.NoError(t, os.Remove(filepath.Dir(filepath.Dir(path))))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	target := filepath.Join(outside, "victim")
	require.NoError(t, os.WriteFile(target, []byte("keep"), 0o644))
	require.NoError(t, os.Symlink(target, path))
	_, _, code = runReview(t, dir, changes...)
	assert.NotEqual(t, 0, code)
	data, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "keep", string(data))

	require.NoError(t, os.Remove(path)) // positive control: the same write lands without the links
	_, errOut, code := runReview(t, dir, changes...)
	require.Equal(t, 0, code, errOut)
	assert.FileExists(t, path)
}

// A session that passed a tree, broke it, and reverted to it can still
// record the pass: the reused pass is the last run again.
func TestReviewRecord_ARevertedTreeKeepsItsPass(t *testing.T) {
	isolateStop(t)
	session := "review-record-revert"
	t.Cleanup(func() { resetStopState(session) })
	good := "package stopgate\n\nfunc Add(a, b int) int { return b + a }\n"
	dir := newStopRepo(t, good)
	require.Empty(t, runStop(t, dir, session).Decision)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "add.go"), []byte(addMinus), 0o644))
	require.Equal(t, "block", runStop(t, dir, session).Decision)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "add.go"), []byte(good), 0o644))
	require.Empty(t, runStop(t, dir, session).Decision)
	reviewCommit(t, dir, "fix")
	_, errOut, code := runReview(t, dir, "record", "--verdict", "pass", "--evidence", "ok")
	assert.Equal(t, 0, code, errOut)
}

func TestReviewRecordTestFirstEvidence(t *testing.T) {
	dir := newStopRepo(t, "package stopgate\n\nfunc Add(a,b int) int { return b+a }\n")
	tddProject(t, dir, "tdd", true)
	base := reviewGitT(t, dir, "rev-parse", "HEAD")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "wait_test.go"), []byte("package stopgate\nimport \"testing\"\nfunc TestWait(t *testing.T){if Add(1,2)!=3{t.Fatal(\"sum\")}}\n"), 0644))
	got := runStopReply(t, dir, "manual-replay", "")
	require.Contains(t, got.Reason, "also pass")
	head := reviewCommit(t, dir, "wait for the sum")
	pass := []string{"record", "--verdict", "pass", "--evidence", "repeated the timing case"}
	const reason = "the wait stabilizes the existing assertion, reproduced under load"
	manual := append(pass, "--test-first-evidence", reason)
	_, msg, code := runReview(t, dir, pass...)
	require.Equal(t, 3, code)
	require.Contains(t, msg, "--test-first-evidence")
	for _, s := range []string{"", "   ", "first\nsecond"} {
		_, msg, code = runReview(t, dir, append(pass, "--test-first-evidence", s)...)
		require.NotZero(t, code, msg)
	}
	_, msg, code = runReview(t, dir, append(manual, "--head", base)...)
	require.Equal(t, 3, code)
	require.Contains(t, msg, "other_tree")
	require.NoFileExists(t, reviewRecordPath(t, dir, head))
	_, msg, code = runReview(t, dir, manual...)
	require.Zero(t, code, msg)
	out, msg, code := runReview(t, dir, "check", "--base", base, "--json")
	require.Zero(t, code, msg)
	require.Contains(t, out, reason)
	require.Contains(t, out, "test_first_evidence")
	last, ok := readLastRun(reviewGitT(t, dir, "rev-parse", "--show-toplevel"))
	require.True(t, ok)
	require.Equal(t, "testfirst", last.Kind)
}

func TestReviewRecordCannotOverrideIncompleteVerification(t *testing.T) {
	isolateStop(t)
	dir := newStopRepo(t, "")
	dir = reviewGitT(t, dir, "rev-parse", "--show-toplevel")
	tree := reviewGitT(t, dir, "rev-parse", "HEAD^{tree}")
	args := []string{"record", "--verdict", "pass", "--evidence", "checked", "--test-first-evidence", "reviewed the skip"}
	for _, kind := range []string{"block", "testfirst", "partial", "unverified"} {
		persistStopResult(dir, lastRun{Tree: "fingerprint", ContentTree: tree, Kind: kind, Result: "test-first was not checked"})
		_, msg, code := runReview(t, dir, args...)
		require.Equal(t, 3, code, msg)
		require.Contains(t, msg, "not_passed")
	}
	persistStopResult(dir, lastRun{Tree: "fingerprint", ContentTree: tree, Kind: "pass"})
	_, msg, code := runReview(t, dir, args[:5]...)
	require.Zero(t, code, msg)
}

func TestReviewTestFirstGapStillRequiresQA(t *testing.T) {
	isolateStop(t)
	dir := newStopRepo(t, "")
	dir = reviewGitT(t, dir, "rev-parse", "--show-toplevel")
	tree := reviewGitT(t, dir, "rev-parse", "HEAD^{tree}")
	run := lastRun{Tree: "fingerprint", ContentTree: tree, Kind: "partial", TestFirstGap: "node_replay"}
	pass := []string{"record", "--verdict", "pass", "--evidence", "reviewed", "--test-first-evidence", "ran live cases separately"}
	writeStopState(followupTreeKey(dir), "qa-required", tree)
	persistStopResult(dir, run)
	_, msg, code := runReview(t, dir, pass...)
	require.Equal(t, 3, code, msg)
	require.Contains(t, msg, "Full QA unverified")
	writeStopState(followupTreeKey(dir), "qa-required", "different-tree")
	persistStopResult(dir, run)
	_, msg, code = runReview(t, dir, pass...)
	require.Zero(t, code, msg)
}
