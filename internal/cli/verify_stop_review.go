package cli

import (
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// reviewNeed is what the transcript says the change under work needs from
// an independent review. A change gets one; its fixes do not get another
// (Pilot C v6, 2026-11-30: a second review left the score unchanged and
// took 18% longer).
type reviewNeed string

const (
	reviewUnknown  reviewNeed = ""          // the transcript could not say: the prose policy applies
	reviewFirst    reviewNeed = "first"     // no review of this change yet
	reviewSettled  reviewNeed = "settled"   // a review ran: state its result
	reviewFixFirst reviewNeed = "fix-first" // the review asked for changes not made yet
	reviewGrown    reviewNeed = "grown"     // a review ran, then the change grew into a larger round
)

// currentReviewState reads the transcript; tests replace it.
var currentReviewState = harnessfb.CurrentReviewState

// reviewStateFor reads what the transcript says about the change. Only a
// Claude Code transcript can be read: Codex's Stop payload carries a
// turn_id and points at a rollout of another format.
func reviewStateFor(in stopHookInput, root string) harnessfb.ReviewState {
	if in.TurnID != "" || in.TranscriptPath == "" {
		return harnessfb.ReviewState{}
	}
	st := currentReviewState(root, in.SessionID, in.TranscriptPath)
	if st.Known && st.Reviews > 0 && headCommittedAfter(root, st.LastEnd) {
		// A commit the transcript could not prove (a quiet commit chained
		// with a push that failed) is in the reflog: the review was of it.
		return harnessfb.ReviewState{Known: true}
	}
	return st
}

// headCommittedAfter reports whether this machine made a commit after t:
// a commit entry of HEAD's reflog, which records when the commit was made
// here. A pull, merge or cherry-pick is another entry, and a fetched
// commit's own date is not used; a rejected commit leaves none.
func headCommittedAfter(root string, t time.Time) bool {
	out, err := exec.Command("git", "-C", root, "reflog", "-n", "50", "--date=unix", "--format=%gd %gs").Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		sel, subject, ok := strings.Cut(line, " ")
		if !ok || !strings.HasPrefix(subject, "commit") {
			continue
		}
		open, end := strings.Index(sel, "@{"), strings.LastIndex(sel, "}")
		if open < 0 || end <= open+2 {
			continue
		}
		if sec, err := strconv.ParseInt(sel[open+2:end], 10, 64); err == nil && time.Unix(sec, 0).After(t) {
			return true
		}
	}
	return false
}

func decideReview(st harnessfb.ReviewState) reviewNeed {
	switch {
	case !st.Known:
		return reviewUnknown
	case st.Reviews == 0:
		return reviewFirst
	case st.Verdict == harnessfb.VerdictChanges && !st.EditedAfter:
		return reviewFixFirst
	}
	return reviewSettled
}

// reviewStep is the round's first step for need. The hook has counted the
// reviews, so the step states the decision instead of asking the agent to
// count; reviewUnknown keeps the prose policy.
func reviewStep(need reviewNeed) string {
	switch need {
	case reviewFirst:
		return "1. No independent review of this change has run since the last user turn or commit. Run the reviewer agent on " + reviewHowText
	case reviewGrown:
		return "1. This change grew after its independent review, past what that review saw. Run the reviewer agent once on " + reviewHowText
	case reviewSettled:
		return "1. This change already had its independent review: do not start another; state its result and go on."
	case reviewFixFirst:
		return "1. The review of this change asked for changes that are not made yet: make them; do not start another review."
	}
	return followupReview
}

// roundReason is the round text with its review step chosen by need.
func roundReason(reason string, need reviewNeed) string {
	if need == reviewUnknown {
		return reason
	}
	return strings.Replace(reason, followupReview, reviewStep(need), 1)
}

// reviewModelNote names the reviewer's model in the round: the model the
// review of this change ran on when the transcript records it, otherwise
// the model the reviewer agent is set to run on.
func reviewModelNote(need reviewNeed, st harnessfb.ReviewState, root string) string {
	if (need == reviewSettled || need == reviewFixFirst) && st.Model != "" {
		return "\n\nThe review of this change ran on " + st.Model + "; say so when you state its result."
	}
	if note := reviewerRunsOn(root); note != "" {
		return "\n\nReviewer model" + note + "."
	}
	return ""
}
