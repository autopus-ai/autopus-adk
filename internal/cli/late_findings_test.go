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

const (
	dedupeGo = `package stopgate

type Recipient struct {
	Number    string
	Variables map[string]string
	ContactID string
}

func Deduplicate(in []Recipient) []Recipient {
	seen := map[string]bool{}
	out := make([]Recipient, 0, len(in))
	for _, r := range in {
		if seen[r.Number] {
			continue
		}
		seen[r.Number] = true
		out = append(out, Recipient{Number: r.Number, Variables: r.Variables})
	}
	return out
}
`
	dedupeTest = `package stopgate

import (
	"os"
	"testing"
)

func TestAGoneContactGetsNothing(t *testing.T) {
	if os.Getenv("SCHEMA") != "190" {
		t.Skip("needs schema 190")
	}
	got := Deduplicate([]Recipient{{Number: "1", ContactID: "gone"}})
	if got[0].ContactID != "gone" {
		t.Fatalf("lost the contact: %+v", got)
	}
}
`
)

// The case of issue #500: a copy drops the new field, and the test that
// would show it skips itself. Both gates used to call this clean.
func TestReportedCopyAndSkippedTest(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	base := reviewGitT(t, dir, "rev-parse", "HEAD")
	writeFile(t, dir, "dedupe.go", dedupeGo)
	writeFile(t, dir, "dedupe_test.go", dedupeTest)

	out, err := runDebtCheckArgs(t, dir, "--base", base)
	require.Error(t, err, out)
	assert.Contains(t, out, "without ContactID")
	assert.Contains(t, out, "TestAGoneContactGetsNothing can skip itself")

	cmd := exec.Command("go", "test", "-json", ".")
	cmd.Dir = dir
	log, err := cmd.Output()
	require.NoError(t, err)
	logFile := filepath.Join(t.TempDir(), "test.json")
	require.NoError(t, os.WriteFile(logFile, log, 0o600))
	fixed := bytes.Replace([]byte(dedupeGo), []byte("Recipient{Number: r.Number, Variables: r.Variables}"), []byte("r"), 1)
	writeFile(t, dir, "dedupe.go", string(fixed))
	out, err = runDebtCheckArgs(t, dir, "--base", base)
	require.NoError(t, err, out)
	out, err = runDebtCheckArgs(t, dir, "--base", base, "--test-log", logFile)
	require.Error(t, err, out)
	assert.Contains(t, out, "needs schema 190")

	// The log of a real run proves the same test.
	cmd = exec.Command("go", "test", "-json", ".")
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "SCHEMA=190")
	log, err = cmd.Output()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(logFile, log, 0o600))
	out, err = runDebtCheckArgs(t, dir, "--base", base, "--test-log", logFile)
	require.NoError(t, err, out)
}

func TestVerifyStop_SkippedTestIsNotAPass(t *testing.T) {
	dir := newStopRepo(t, "")
	writeFile(t, dir, "dedupe.go", dedupeGo)
	writeFile(t, dir, "dedupe_test.go", dedupeTest)
	t.Cleanup(func() { resetStopState("late") })

	out := runStop(t, dir, "late")
	require.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "without ContactID")

	writeFile(t, dir, "dedupe.go", string(bytes.Replace([]byte(dedupeGo), []byte("Recipient{Number: r.Number, Variables: r.Variables}"), []byte("r"), 1)))
	out = runStop(t, dir, "late")
	require.Equal(t, "block", out.Decision, out.SystemMessage)
	assert.Contains(t, out.Reason, "needs schema 190")
	last, ok := readLastRun(worktreeTop(t.Context(), dir))
	require.True(t, ok)
	assert.NotEqual(t, lastPass, last.Kind)

	// Run for real, it proves the change and the stop goes through.
	t.Setenv("SCHEMA", "190")
	writeFile(t, dir, "note.go", "package stopgate\n")
	out = runStop(t, dir, "late")
	assert.Empty(t, out.Decision, out.Reason)
	assert.Empty(t, out.SystemMessage)
}

// An integration branch is only as reviewed as the branches merged into it.
func TestReviewCheck_MergedBranchNeedsItsOwnReview(t *testing.T) {
	dir := newStopRepo(t, "")
	base := reviewGitT(t, dir, "rev-parse", "HEAD")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", base)
	reviewGitT(t, dir, "checkout", "-qb", "feature")
	feature := writeAndCommit(t, dir, "feature.go", "package stopgate\n\nfunc Feature() int { return 1 }\n")
	reviewGitT(t, dir, "checkout", "-qb", "integration", base)
	own := writeAndCommit(t, dir, "own.go", "package stopgate\n\nfunc Own() int { return 1 }\n")
	putReview(t, dir, own, verdictPass)
	res, code := checkReview(t, dir)
	require.Equal(t, 0, code, res.Message)

	reviewGitT(t, dir, "merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	res, code = checkReview(t, dir)
	assert.Equal(t, 3, code)
	assert.Equal(t, "unreviewed_merge", res.Reason)
	assert.Contains(t, res.Message, shortSHA(feature))

	putReview(t, dir, feature, verdictChanges)
	res, _ = checkReview(t, dir)
	assert.Equal(t, "unreviewed_merge", res.Reason)

	putReview(t, dir, feature, verdictPass)
	res, code = checkReview(t, dir)
	assert.Equal(t, 0, code, res.Message)
}

// A main branch is a line of merges: when each merged branch was reviewed,
// bringing main into a feature asks for nothing more. A direct commit does.
func TestReviewCheck_MergedMainlineOfReviewedBranches(t *testing.T) {
	dir := newStopRepo(t, "")
	base := reviewGitT(t, dir, "rev-parse", "HEAD")
	reviewGitT(t, dir, "branch", "release")
	reviewGitT(t, dir, "checkout", "-qb", "trunk")
	reviewGitT(t, dir, "checkout", "-qb", "pr")
	putReview(t, dir, writeAndCommit(t, dir, "pr.go", "package stopgate\n\nfunc PR() int { return 1 }\n"), verdictPass)
	reviewGitT(t, dir, "checkout", "-q", "trunk")
	reviewGitT(t, dir, "merge", "-q", "--no-ff", "-m", "merge pr", "pr")
	reviewGitT(t, dir, "checkout", "-qb", "feature", base)
	putReview(t, dir, writeAndCommit(t, dir, "own.go", "package stopgate\n\nfunc Own() int { return 1 }\n"), verdictPass)
	reviewGitT(t, dir, "merge", "-q", "--no-ff", "-m", "update", "trunk")
	res, code := checkReview(t, dir, "--base", "release")
	assert.Equal(t, 0, code, res.Message)

	// Code written in the merge commit itself had no review.
	reviewGitT(t, dir, "checkout", "-qb", "evil", "trunk")
	writeFile(t, dir, "evil.go", "package stopgate\n\nfunc Evil() int { return 1 }\n")
	reviewGitT(t, dir, "add", "-A")
	reviewGitT(t, dir, "commit", "-q", "--amend", "--no-edit")
	reviewGitT(t, dir, "checkout", "-qb", "with-evil", "feature~1")
	reviewGitT(t, dir, "merge", "-q", "--no-ff", "-m", "update", "evil")
	res, _ = checkReview(t, dir, "--base", "release")
	assert.Equal(t, "unreviewed_merge", res.Reason)

	reviewGitT(t, dir, "checkout", "-q", "trunk")
	writeAndCommit(t, dir, "direct.go", "package stopgate\n\nfunc Direct() int { return 1 }\n")
	reviewGitT(t, dir, "checkout", "-q", "feature")
	reviewGitT(t, dir, "merge", "-q", "--no-ff", "-m", "update again", "trunk")
	res, _ = checkReview(t, dir, "--base", "release")
	assert.Equal(t, "unreviewed_merge", res.Reason)
}

// Bringing the base up to date, or merging documents, asks for no review.
func TestReviewCheck_BaseAndDocumentMergesPass(t *testing.T) {
	dir := newStopRepo(t, "")
	base := reviewGitT(t, dir, "rev-parse", "HEAD")
	reviewGitT(t, dir, "checkout", "-qb", "docs")
	writeAndCommit(t, dir, "NOTES.md", "notes\n")
	reviewGitT(t, dir, "checkout", "-qb", "up", base)
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", writeAndCommit(t, dir, "main.go", "package stopgate\n\nfunc FromMain() {}\n"))
	reviewGitT(t, dir, "checkout", "-qb", "work", base)
	putReview(t, dir, writeAndCommit(t, dir, "own.go", "package stopgate\n\nfunc Own() int { return 1 }\n"), verdictPass)
	reviewGitT(t, dir, "merge", "-q", "--no-ff", "-m", "update", "up")
	reviewGitT(t, dir, "merge", "-q", "--no-ff", "-m", "docs", "docs")
	res, code := checkReview(t, dir)
	assert.Equal(t, 0, code, res.Message)
}

func TestVerifyRed_ExitStatus(t *testing.T) {
	dir := newStopRepo(t, "")
	writeFile(t, dir, "broken.txt", "package stopgate\n\nfunc Add(a, b int) int { return a - b }\n")
	t.Chdir(dir)
	for _, tc := range []struct {
		expect string
		code   int
	}{{"Add(1, 2) != 3", 0}, {"another message", 4}, {"", 2}} {
		cmd := newVerifyRedCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"--test", "TestAdd", "--overlay", "add.go=broken.txt", "--expect", tc.expect})
		code := 0
		if err := cmd.Execute(); err != nil {
			code = exitCodeForError(err)
		}
		assert.Equal(t, tc.code, code, out.String())
	}
}
