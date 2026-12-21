package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func checkReview(t *testing.T, dir string, args ...string) (reviewCheckResult, int) {
	t.Helper()
	out, errOut, code := runReview(t, dir, append([]string{"check", "--json"}, args...)...)
	var res reviewCheckResult
	if code != 1 {
		require.NoError(t, json.Unmarshal([]byte(out), &res), out+errOut)
	}
	return res, code
}

func putReview(t *testing.T, dir, sha, verdict string) {
	t.Helper()
	repo, err := openReviewRepo(context.Background(), dir)
	require.NoError(t, err)
	tree, err := repo.tree(context.Background(), sha)
	require.NoError(t, err)
	rec := reviewRecord{Head: sha, Tree: tree, Verdict: verdict, Evidence: "e", RecordedAt: time.Now()}
	if verdict == verdictPass {
		rec.Verification = &reviewVerification{ContentTree: tree, Kind: lastPass}
	}
	require.NoError(t, repo.write(rec))
}

func writeAndCommit(t *testing.T, dir, name, body string) string {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
	return reviewCommit(t, dir, name)
}

// The merge check follows the path from origin/main to the head: no record,
// a changes verdict and a change grown past a full round since the reviewed
// commit each fail with their own reason; a pass with small fixes after it
// is mergeable.
func TestReviewCheck_ReasonsAlongThePath(t *testing.T) {
	dir := newStopRepo(t, "")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	reviewed := writeAndCommit(t, dir, "add.go", "package stopgate\n\nfunc Add(a, b int) int { return b + a }\n")

	res, code := checkReview(t, dir)
	assert.Equal(t, 3, code)
	assert.Equal(t, "no_review", res.Reason)

	putReview(t, dir, reviewed, verdictChanges)
	res, code = checkReview(t, dir)
	assert.Equal(t, 3, code)
	assert.Equal(t, "changes", res.Reason)

	putReview(t, dir, reviewed, verdictPass)
	res, code = checkReview(t, dir)
	assert.Equal(t, 0, code, res.Message)
	assert.Equal(t, reviewed, res.ReviewedCommit)

	writeAndCommit(t, dir, "add.go", "package stopgate\n\n// Add sums.\nfunc Add(a, b int) int { return a + b }\n")
	res, code = checkReview(t, dir)
	assert.Equal(t, 0, code, res.Message)
	assert.Equal(t, reviewed, res.ReviewedCommit, "the nearest reviewed ancestor is used")
	assert.Positive(t, res.LinesSince)

	var big strings.Builder
	big.WriteString("package stopgate\n\n")
	for i := 0; i < followupFullLines; i++ {
		fmt.Fprintf(&big, "var v%d = %d\n", i, i)
	}
	head := writeAndCommit(t, dir, "big.go", big.String())
	res, code = checkReview(t, dir)
	assert.Equal(t, 3, code)
	assert.Equal(t, "grown", res.Reason)
	assert.GreaterOrEqual(t, res.LinesSince, followupFullLines)
	assert.Equal(t, head, res.Head)

	res, code = checkReview(t, dir, "--head", reviewed)
	assert.Equal(t, 0, code, "the reviewed commit itself still checks: %s", res.Message)
}

// The newest record on the path decides: a changes verdict after a pass
// fails the check even though an older commit passed.
func TestReviewCheck_TheNewestRecordDecides(t *testing.T) {
	dir := newStopRepo(t, "")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	first := writeAndCommit(t, dir, "add.go", "package stopgate\n\nfunc Add(a, b int) int { return b + a }\n")
	second := writeAndCommit(t, dir, "add.go", "package stopgate\n\nfunc Add(a, b int) int { return a + b + 0 }\n")
	putReview(t, dir, first, verdictPass)
	putReview(t, dir, second, verdictChanges)
	res, code := checkReview(t, dir)
	assert.Equal(t, 3, code)
	assert.Equal(t, "changes", res.Reason)
	assert.Equal(t, second, res.ReviewedCommit)
}

// A base that does not resolve is a usage failure (exit 1), not a verdict.
func TestReviewCheck_NoBaseIsAUsageFailure(t *testing.T) {
	dir := newStopRepo(t, "")
	_, code := checkReview(t, dir)
	assert.Equal(t, 1, code, "no origin/main or origin/HEAD")
	_, code = checkReview(t, dir, "--base", "HEAD")
	assert.Equal(t, 3, code, "with a base the same repository gets a verdict")
}

// Merges: a branch merged into the reviewed one brings its own records,
// which do not count for this change, and code a branch update brings from
// the base is not growth since the review.
func TestReviewCheck_MergesDoNotLendRecordsOrGrowth(t *testing.T) {
	dir := newStopRepo(t, "")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	reviewGitT(t, dir, "branch", "other")
	reviewed := writeAndCommit(t, dir, "add.go", "package stopgate\n\nfunc Add(a, b int) int { return b + a }\n")
	putReview(t, dir, reviewed, verdictChanges)
	reviewGitT(t, dir, "checkout", "-q", "other")
	passed := writeAndCommit(t, dir, "other.go", "package stopgate\n\nfunc Other() int { return 1 }\n")
	putReview(t, dir, passed, verdictPass)
	reviewGitT(t, dir, "checkout", "-q", "-")
	reviewGitT(t, dir, "merge", "-q", "--no-edit", "other")
	res, code := checkReview(t, dir)
	assert.Equal(t, 3, code, res.Message)
	assert.Equal(t, "changes", res.Reason, "the merged branch's pass is not this branch's review")

	putReview(t, dir, reviewed, verdictPass)
	reviewGitT(t, dir, "checkout", "-q", "-B", "upstream", "refs/remotes/origin/main")
	var big strings.Builder
	big.WriteString("package stopgate\n\n")
	for i := 0; i < 2*followupFullLines; i++ {
		fmt.Fprintf(&big, "var w%d = %d\n", i, i)
	}
	writeAndCommit(t, dir, "base.go", big.String())
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	reviewGitT(t, dir, "checkout", "-q", "-")
	reviewGitT(t, dir, "merge", "-q", "--no-edit", "upstream")
	res, code = checkReview(t, dir)
	assert.Equal(t, 0, code, res.Message)
	assert.Less(t, res.LinesSince, followupFullLines, "the base's own code is not growth")
}

// A pass record that does not name a verification run on its own tree (one
// written by hand, or for another commit's tree) is not a pass.
func TestReviewCheck_APassWithoutItsRunIsUnverified(t *testing.T) {
	dir := newStopRepo(t, "")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	reviewed := writeAndCommit(t, dir, "add.go", "package stopgate\n\nfunc Add(a, b int) int { return b + a }\n")
	repo, err := openReviewRepo(context.Background(), dir)
	require.NoError(t, err)
	require.NoError(t, repo.write(reviewRecord{Head: reviewed, Verdict: verdictPass, Evidence: "e", RecordedAt: time.Now()}))
	res, code := checkReview(t, dir)
	assert.Equal(t, 3, code)
	assert.Equal(t, "unverified", res.Reason)
	putReview(t, dir, reviewed, verdictPass) // positive control: the same pass with its run
	_, code = checkReview(t, dir)
	assert.Equal(t, 0, code)
}

func TestReviewCheck_RepeatedStructuralCauseNeedsExplicitResolution(t *testing.T) {
	isolateStop(t)
	dir := newStopRepo(t, "")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	record := func(args ...string) {
		t.Helper()
		_, msg, code := runReview(t, dir, append([]string{"record", "--verdict"}, args...)...)
		require.Equal(t, 0, code, msg)
	}
	writeAndCommit(t, dir, "a.md", "first")
	record("changes", "--evidence", "class: symptom-fix cause: turn-identity missing run")
	record("changes", "--structure", "fail", "--cause", "turn-identity", "--evidence", "same report")
	first, status := checkReview(t, dir)
	require.Equal(t, 3, status)
	require.Equal(t, "changes", first.Reason, "a single commit is one occurrence")
	writeAndCommit(t, dir, "a.md", "second")
	record("changes", "--structure", "FAIL", "--class", "symptom-fix", "--cause", "turn-identity", "--evidence", "missing origin")
	res, code := checkReview(t, dir)
	require.Equal(t, 3, code)
	require.Equal(t, "repeated_cause", res.Reason)
	session := "review-structural-fix"
	t.Cleanup(func() { resetStopState(session) })
	require.NoError(t, os.WriteFile(filepath.Join(dir, "add.go"), []byte("package stopgate\n\nfunc Add(a, b int) int { return b + a }\n"), 0o644))
	require.Empty(t, runStop(t, dir, session).Decision)
	reviewCommit(t, dir, "fix")
	record("pass", "--evidence", "tests passed", "--resolves-cause", "unrelated")
	res, code = checkReview(t, dir)
	require.Equal(t, 3, code)
	require.Contains(t, res.Message, "turn-identity")
	record("pass", "--evidence", "checked both entry points", "--resolves-cause", "turn-identity")
	res, code = checkReview(t, dir)
	require.Equal(t, 0, code, res.Message)
	_, _, code = runReview(t, dir, "record", "--verdict", "pass", "--evidence", "class: symptom-fix cause: turn-identity")
	require.Equal(t, 1, code)
}
