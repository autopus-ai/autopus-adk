package cli

import (
	"fmt"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
	"github.com/spf13/cobra"
)

// verifyChanged builds and tests the changed files, then applies the
// test-first and follow-up rounds.
func verifyChanged(cmd *cobra.Command, in stopHookInput, root string, changed []string, budget time.Duration, followup bool) (out stopHookOutput) {
	defer func() {
		if out.Decision == "" && followupEnabled(followup) && backgroundWriters(in) == 0 {
			out = checkPendingQA(cmd, in, root, out)
		}
	}()
	steps := verifygate.StopPlan(root, changed)
	if n := backgroundWriters(in); n > 0 {
		if len(steps) == 0 {
			return stopHookOutput{}
		}
		return stopHookOutput{SystemMessage: fmt.Sprintf(
			"auto verify stop: %d background agent task(s) may still be changing the work tree; verification runs at the next stop", n)}
	}
	if len(steps) == 0 {
		// Nothing to build, but a changed shell script or Java class is
		// still behavior the user will run.
		return followupRound(cmd, in, root, followup, statusUnbuilt)
	}
	steps, ci := stopCI(cmd.Context(), root, changed, steps, budget)
	if in.attempt != nil {
		in.attempt.reusedGo = ci.tree != ""
	}
	defer func() { out = withSecretWarning(out, ci.note) }()
	if ci.tree != "" && followupEnabled(followup) {
		if err := armCIProof(cmd.Context(), in, root); err != nil {
			return stopHookOutput{Decision: "block", Reason: "Cannot record required QA for CI verification."}
		}
	}
	fingerprint := verifygate.TreeHash(cmd.Context(), root, budget.String()+ci.key())
	if readStopState(in.SessionID, "pass") == fingerprint {
		notePassReused(in.SessionID, root, fingerprint, budget, ci)
		return stopHookOutput{}
	}
	if note, ok := recordedNote(in.SessionID, "budget", fingerprint); ok {
		// Not run again, but not passed either: the note is repeated.
		return stopHookOutput{SystemMessage: note}
	}
	if note, ok := recordedNote(in.SessionID, "baseline", fingerprint); ok {
		// Passed except for failures HEAD has too: not run again, not passed.
		return stopHookOutput{SystemMessage: note}
	}
	if note, ok := recordedNote(in.SessionID, "hang", fingerprint); ok {
		// The stop that lets a hang-suspected tree through: not run again,
		// not passed, and the verification round the block withheld is due
		// now (once per session, like every round).
		return withBudgetNote(followupRound(cmd, in, root, followup, statusHangSuspected), note)
	}
	if out, ok := reuseLastRun(cmd, in, root, changed, fingerprint, budget, followup); ok {
		return out
	}
	started := time.Now()
	verifygate.BaselineCacheDir, verifygate.BaselineCacheSession = stopStateDir, in.SessionID
	// Go test failures that HEAD has too are not charged to the change; the
	// note says which, or why they could not be checked.
	run := runChargedNotingFlakes(cmd.Context(), root, changed, steps, budget)
	if ci.tree != "" && verifygate.ContentTree(cmd.Context(), root) != ci.tree {
		return stopHookOutput{Decision: "block", Reason: "The work tree changed after checking CI evidence. Run verification again."}
	}
	out = judgeRun(cmd, in, root, changed, fingerprint, run, started, budget, followup)
	out.ci = ci
	if note := run.Note(); note != "" {
		out = withBudgetNote(out, note)
	}
	// A tree edited while it ran is not the tree that was judged.
	same := verifygate.TreeHash(cmd.Context(), root, budget.String()+ci.key()) == fingerprint
	return recordLastRun(in.SessionID, root, fingerprint, budget, run, out, same)
}
