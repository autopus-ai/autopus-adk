package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

func stubReviewState(t *testing.T, st harnessfb.ReviewState) *int {
	t.Helper()
	calls := 0
	old := currentReviewState
	currentReviewState = func(string, string, string) harnessfb.ReviewState { calls++; return st }
	t.Cleanup(func() { currentReviewState = old })
	return &calls
}

const smallStopChange = "package stopgate\n\n// Add sums.\nfunc Add(a, b int) int { return b + a }\n"

func stopWith(t *testing.T, dir, session string, extra map[string]any) stopHookOutput {
	t.Helper()
	payload := map[string]any{"session_id": session, "cwd": dir, "transcript_path": "/t/session.jsonl"}
	for k, v := range extra {
		payload[k] = v
	}
	return runStopPayload(t, payload)
}

// The round's review step states what the hook counted in the transcript.
func TestVerifyStop_RoundStatesTheCountedReviewNeed(t *testing.T) {
	at := time.Now().Add(time.Hour) // after HEAD's commit: the review is of this change
	prose := "If an independent review of this same change already ran"
	cases := []struct {
		name string
		st   harnessfb.ReviewState
		want string
		no   string
	}{
		{"none yet", harnessfb.ReviewState{Known: true}, "No independent review of this change has run", prose},
		{"fixed after changes", harnessfb.ReviewState{Known: true, Reviews: 1, Verdict: harnessfb.VerdictChanges, EditedAfter: true, LastEnd: at}, "already had its independent review", "Run the reviewer agent"},
		{"approved, unchanged", harnessfb.ReviewState{Known: true, Reviews: 1, Verdict: harnessfb.VerdictApprove, LastEnd: at}, "already had its independent review", "Run the reviewer agent"},
		{"changes not made", harnessfb.ReviewState{Known: true, Reviews: 1, Verdict: harnessfb.VerdictChanges, LastEnd: at}, "make them; do not start another review", "Run the reviewer agent"},
		{"unreadable", harnessfb.ReviewState{}, prose, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			optInFollowup(t, "")
			session := "review-need-" + tc.name
			t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "followup")) })
			stubReviewState(t, tc.st)
			out := stopWith(t, newStopRepo(t, smallStopChange), session, nil)
			require.Equal(t, "block", out.Decision)
			assert.Contains(t, out.Reason, tc.want)
			if tc.no != "" {
				assert.NotContains(t, out.Reason, tc.no)
			}
			assert.Contains(t, out.Reason, "The fixes do not get another review")
		})
	}
}

// After the round, fixes to what the review asked for do not send the
// session back for another review.
func TestVerifyStop_FixesAfterTheRoundGetNoSecondReview(t *testing.T) {
	optInFollowup(t, "")
	session := "no-rereview"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "followup")) })
	dir := newStopRepo(t, smallStopChange)
	stubReviewState(t, harnessfb.ReviewState{Known: true})
	require.Equal(t, "block", stopWith(t, dir, session, nil).Decision, "the round")

	at := time.Now().Add(time.Hour) // after HEAD's commit: the review is of this change
	stubReviewState(t, harnessfb.ReviewState{Known: true, Reviews: 1, Verdict: harnessfb.VerdictChanges, EditedAfter: true, LastEnd: at})
	require.NoError(t, os.WriteFile(filepath.Join(dir, "add.go"), []byte(smallStopChange+"\n// Sub subtracts.\nfunc Sub(a, b int) int { return a - b }\n"), 0o644))
	assert.Equal(t, stopHookOutput{}, stopWith(t, dir, session, nil))
}

// A Codex stop points at a rollout the parser cannot read: the prose applies.
func TestVerifyStop_CodexKeepsTheProsePolicy(t *testing.T) {
	optInFollowup(t, "")
	session := "review-codex"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "followup")) })
	calls := stubReviewState(t, harnessfb.ReviewState{Known: true})
	out := stopWith(t, newStopRepo(t, smallStopChange), session, map[string]any{"turn_id": "t1"})
	assert.Contains(t, out.Reason, "If an independent review of this same change already ran")
	assert.Zero(t, *calls)
}

// A light round escalated by growth asks for a review of the grown change,
// even when the transcript shows the earlier review.
func TestVerifyStop_EscalatedRoundReviewsTheGrowth(t *testing.T) {
	optInFollowup(t, "")
	session := "review-grown"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "followup")) })
	dir := newStopRepo(t, smallStopChange)
	stubReviewState(t, harnessfb.ReviewState{Known: true})
	require.Equal(t, "block", stopWith(t, dir, session, nil).Decision, "the light round")

	at := time.Now().Add(time.Hour) // after HEAD's commit: the review is of this change
	stubReviewState(t, harnessfb.ReviewState{Known: true, Reviews: 1, Verdict: harnessfb.VerdictApprove, EditedAfter: true, LastEnd: at})
	grown := smallStopChange
	for i := 0; i < 50; i++ {
		grown += fmt.Sprintf("\n// F%d returns %d.\nfunc F%d() int { return %d }\n", i, i, i, i)
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "add.go"), []byte(grown), 0o644))
	out := stopWith(t, dir, session, nil)
	require.Equal(t, "block", out.Decision, "the escalated round")
	assert.Contains(t, out.Reason, "grew after its independent review")
}

// A commit the transcript could not prove still moved HEAD: a review older
// than HEAD's commit was of that commit, so the change under work has none.
func TestVerifyStop_ReviewOlderThanHEADIsOfTheCommit(t *testing.T) {
	optInFollowup(t, "")
	session := "review-before-head"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "followup")) })
	stubReviewState(t, harnessfb.ReviewState{Known: true, Reviews: 1, Verdict: harnessfb.VerdictApprove, LastEnd: time.Now().Add(-time.Hour)})
	out := stopWith(t, newStopRepo(t, smallStopChange), session, nil)
	require.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "No independent review of this change has run since the last user turn or commit")
}

// An escalated round whose review already saw the grown change skips it.
func TestVerifyStop_EscalatedRoundAfterAReviewOfTheGrowthSkips(t *testing.T) {
	optInFollowup(t, "")
	session := "review-grown-seen"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "followup")) })
	dir := newStopRepo(t, smallStopChange)
	stubReviewState(t, harnessfb.ReviewState{Known: true})
	require.Equal(t, "block", stopWith(t, dir, session, nil).Decision, "the light round")
	stubReviewState(t, harnessfb.ReviewState{Known: true, Reviews: 1, Verdict: harnessfb.VerdictApprove, LastEnd: time.Now().Add(time.Hour)})
	grown := smallStopChange
	for i := 0; i < 50; i++ {
		grown += fmt.Sprintf("\n// G%d returns %d.\nfunc G%d() int { return %d }\n", i, i, i, i)
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "add.go"), []byte(grown), 0o644))
	out := stopWith(t, dir, session, nil)
	require.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "already had its independent review")
}

// Pulling or cherry-picking after the review is not a commit of the
// reviewed change: the reflog names them apart, so the review stands.
func TestVerifyStop_PullOrCherryPickAfterTheReviewKeepsIt(t *testing.T) {
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	for _, how := range []string{"pull", "cherry-pick"} {
		t.Run(how, func(t *testing.T) {
			optInFollowup(t, "")
			session := "review-kept-" + how
			t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "followup")) })
			dir := newStopRepo(t, smallStopChange)
			up := filepath.Join(t.TempDir(), "up")
			git(dir, "clone", "-q", dir, up)
			require.NoError(t, os.WriteFile(filepath.Join(up, "README.md"), []byte("upstream\n"), 0o644))
			git(up, "add", "README.md")
			git(up, "commit", "-q", "-m", "upstream")
			time.Sleep(1100 * time.Millisecond) // the review ends after the setup's own commits
			stubReviewState(t, harnessfb.ReviewState{Known: true, Reviews: 1, Verdict: harnessfb.VerdictApprove, LastEnd: time.Now()})
			time.Sleep(1100 * time.Millisecond)
			if how == "pull" {
				git(dir, "pull", "-q", "--ff-only", up, "HEAD")
			} else {
				git(dir, "fetch", "-q", up, "HEAD")
				git(dir, "cherry-pick", "FETCH_HEAD")
			}
			out := stopWith(t, dir, session, nil)
			require.Equal(t, "block", out.Decision)
			assert.Contains(t, out.Reason, "already had its independent review")
		})
	}
}
