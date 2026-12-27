package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// followupFullLines is the size, in changed product code lines, from which a
// change gets the full round. Below it a behavior change still gets the light
// round, the review alone: a one-line logic edit can break a written policy
// as surely as a large one, so size decides how deep verification goes,
// never whether it happens.
const followupFullLines = 40

// A session gets one round, with one exception: a session whose light round
// came early (an interactive session that grows a feature over several
// turns) is escalated once to the full round when its change grows by
// another followupFullLines product code lines or gains a product file.
// Pilot C (2026-11-07) measured a repeated round on the same change costing
// about $10 without fixing anything the first round had not, so fixes made
// after a round never start another one on their own.

type followupTier string

const (
	followupNone  followupTier = ""
	followupLight followupTier = "light"
	followupFull  followupTier = "full"
)

// followupTierFor picks the round for a passing change. Tests, comments,
// documentation, configuration and generated files get none; new product
// files or a large change get the full round, whose scenario QA and hunt
// still run only for a user-runnable, security or data-loss change.
func followupTierFor(b verifygate.Behavior) followupTier {
	switch {
	case b.None():
		return followupNone
	case verifygate.QARisk(b.Paths) || b.Unmeasured || len(b.NewFiles) > 0 || b.Lines >= followupFullLines:
		return followupFull
	}
	return followupLight
}

// followupChecklist closes the harness lesson loop: the project's approved
// conditional checks run on the change, and a defect the earlier checks
// passed becomes a lesson without the user writing it down.
const followupChecklist = `

Also run ` + "`auto checklist run`" + ` (skip it when the project has no .autopus/checklist): an enforce check that fails is a blocker, and each "리뷰 기준" line is a criterion for the reviewer. When this round or the user found a defect that the earlier checks (tests, review, a SPEC) had passed, record its verified fix with ` + "`auto checklist record --source user --cause <stable-id> --resolution <verified-fix> --pattern <defect> --missed-by <the check that passed> --when-path <glob> [--when-keyword <added text>]`" + ` using ` + "`--source review`" + ` for review findings, plus ` + "`--evidence-command <repro> --evidence-before-exit <n> --evidence-after-exit 0`" + ` when a repro script failed before the fix and passes after it, then run ` + "`auto checklist propose`" + ` and ` + "`auto checklist refute --all`" + `. Approving a candidate is the user's decision; do not run approve, promote or retire yourself.`

const followupAsk = `

If a fix needs a decision only the user can make (product behavior, scope, a policy conflict), ask it as a multiple-choice question (in Claude Code with AskUserQuestion; elsewhere as numbered options, then end the turn): say what you found, give each option a description of what it changes and what it costs, and put your recommendation first. Do not ask an open question. Otherwise do not ask; proceed and state your assumption.`

func reviewClassTags() string {
	var tags []string
	for _, c := range harnessfb.DefectClasses {
		tags = append(tags, "`class: "+c.ID+"`")
	}
	return strings.Join(tags, ", ") + ", or `class: other(<short label>)`"
}

// followupReview is the step every round starts with. Pilot C measured the
// independent review as the only step that changed results, and found most
// of its misses in code that models an external program; the reviewer found
// them only by running that program. Findings were lost when the agent ended
// its turn while the reviewer still ran, so the review runs in the foreground.
// Pilot C v4 (2026-11-26) found the agent reviewing on its own, as the
// autonomy rule asks, and then a second time when this round arrived: the
// second pass was 41-58% of trial wall time and fixed nothing new, so a
// review already run on the same change counts as this step.
// Pilot C v6, measured again on a quiet machine (2026-11-30), found a
// second review of the fixes (#390) left the score where v5 had it (31 of
// 56) and took 18% longer, so a change still gets one review.
var followupReview = `1. If an independent review of this same change already ran in this session and the diff changed since only by its fixes, do not start another review: state its result and go on. Otherwise run the reviewer agent on ` + reviewHowText

// reviewHowText is how the review runs, shared by the prose policy and the
// steps the Stop hook chooses from the transcript.
var reviewHowText = `` + "`git diff HEAD`" + ` (and new files) against what the user asked for, in the foreground: wait for its result in this turn, and do not end the turn while it runs. (Where sub-agents run only in the background, as in Antigravity, end the turn instead and act on the review when its result arrives.) Before handing off, remove proven duplicate paths and redundant branches within scope, then rerun the affected checks after any edit. Replay the failing case across affected entry points and check that distinct contracts survive consolidation. On a separate line report Structure: PASS only after verifying the shared implementation and executing related paths, Structure: FAIL for a confirmed violation, or Structure: N/A otherwise. Give evidence below it. Require differential checking: where the changed code models or parses an external program or format (shell grammar, CLI flags, git, file formats, protocols), the reviewer runs the real program on the same inputs and compares it with the new code. Where it classifies or parses inputs that users or sessions produce (shell commands, log lines, requests), the reviewer also writes a small driver that calls the changed code on each input and never runs the input itself (one JSON string per line in, one decision per line out) and runs ` + "`auto qa replay --driver '<driver>'`" + ` over this repository's recorded Bash commands (or ` + "`--input <file>`" + ` for other inputs), then reads the decisions that changed against the base and the examples under each. It reports only blockers reproduced by execution (wrong behavior, missing cases, security or data-loss risk), each with file, line and the command that shows it, and with its implementation-checklist class on the same line: ` + reviewClassTags() + ` (` + "`auto harness metrics`" + ` counts findings per class; an untagged finding is counted as unclassified). You and the reviewer run only the narrowest tests that cover the change (` + "`auto verify plan`" + ` prints them); never start a whole package or suite run with a long timeout and poll it: the Stop hook already ran the changed packages, and ` + "`auto verify stop --last`" + ` prints that result. When that result lists surviving mutants or files no changed test proves (` + "`auto verify mutate`" + `), give them to the reviewer: each is a changed line the changed tests do not check, so it gets the reviewer's closest reading.`

const followupFix = ` Apply every confirmed finding, rerun the narrowest tests that cover the fixes (the next stop runs the packages whole), and finish with a short summary of what was checked and fixed. The fixes do not get another review.`

// followupFullReason is the round for a large change: the review, and
// scenario QA plus the hunt only when the change has something a user runs.
var followupFullReason = `This is a large change. Before finishing, verify it without asking the user to start it:

` + followupReview + `
2. Only if the change touches something a user can run (a command, UI or API), a security or data-loss path, or the user asked for QA: check it against the user's request too. Use the SPEC id that covers it, or save the user's original request verbatim, run ` + "`auto qa intent --request-file <file> --format json`" + `, ask its questions, and record the answers with ` + "`auto qa intent answer`" + `. The change is uncommitted, so run ` + "`auto qa go <id> --auto --no-loop`" + ` and then ` + "`auto qa exec --all`" + ` (plus ` + "`auto qa run --lane <lane>`" + ` when GUI scenarios were compiled) on the working tree; the loop without --no-loop refuses uncommitted changes. Then run the qa-explorer agent in hunt mode on the changed behavior and ` + "`auto qa hunt verify`" + ` (bugs, policy_mismatch with a quoted policy, measured inefficiency). Otherwise skip this step.
3.` + followupFix + followupChecklist + followupAsk

// followupLightReason is the round for a small behavior change: the review
// alone.
var followupLightReason = `This is a small behavior change; before finishing, review it without asking the user to start it:

` + followupReview + `
2.` + followupFix + followupChecklist + followupAsk

// followupEnabled reports whether the follow-up round runs. It is on by
// default: the harness's job is verification, and the tiers keep a change
// with no runnable behavior free. AUTOPUS_FOLLOWUP=off turns it off; the
// --followup flag and AUTOPUS_FOLLOWUP=on are kept for older settings.
func followupEnabled(_ bool) bool {
	switch strings.ToLower(os.Getenv("AUTOPUS_FOLLOWUP")) {
	case "off", "0", "false":
		return false
	}
	return true
}

// nextFollowup decides whether this tree goes on to review and QA, and how
// deep. Fixing a round's findings does not start another; a tree another
// session already sent round is not sent again, so a fresh session that only
// asks a question is not blocked by someone else's uncommitted work. When
// the round cannot be recorded the hook fails open: an unrecorded round
// would block every stop forever.
func nextFollowup(session, root, fingerprint string, b verifygate.Behavior) followupTier {
	tier := followupTierFor(b)
	if tier == followupNone {
		return followupNone
	}
	prev := readSessionRound(session)
	switch {
	case prev.tier == followupFull:
		return followupNone
	case prev.tier == followupLight && !prev.escalates(b):
		return followupNone
	case fingerprint != "" && readStopState(followupTreeKey(root), "followup") == fingerprint:
		return followupNone
	}
	if prev.tier == followupLight {
		tier = followupFull
	}
	round := sessionRound{tier: tier, lines: b.Lines, newFiles: len(b.NewFiles)}
	if err := saveStopState(session, "followup", round.String()); err != nil {
		return followupNone
	}
	_ = saveStopState(followupTreeKey(root), "followup", fingerprint)
	return tier
}

// sessionRound is the round a session last ran and the size it was run on.
type sessionRound struct {
	tier     followupTier
	lines    int
	newFiles int
}

func (r sessionRound) String() string {
	return fmt.Sprintf("%s %d %d", r.tier, r.lines, r.newFiles)
}

// escalates reports whether a change that already had the light round has
// grown enough since to need the full one: another followupFullLines code
// lines, or a product file it did not have.
func (r sessionRound) escalates(b verifygate.Behavior) bool {
	return followupTierFor(b) == followupFull &&
		(verifygate.QARisk(b.Paths) || b.Unmeasured || b.Lines >= r.lines+followupFullLines || len(b.NewFiles) > r.newFiles)
}

// readSessionRound reads the session's last round. A record from the
// one-round format ("1 light") or one it cannot read counts as a full round
// already run, so an upgrade never sends a session round twice.
func readSessionRound(session string) sessionRound {
	f := strings.Fields(readStopState(session, "followup"))
	if len(f) == 0 {
		return sessionRound{}
	}
	if len(f) == 3 && followupTier(f[0]) == followupLight {
		r := sessionRound{tier: followupLight}
		_, errL := fmt.Sscanf(f[1], "%d", &r.lines)
		_, errN := fmt.Sscanf(f[2], "%d", &r.newFiles)
		if errL == nil && errN == nil {
			return r
		}
	}
	return sessionRound{tier: followupFull}
}

// followupTreeKey names the per-repository record of the last tree a round
// was run on.
func followupTreeKey(root string) string {
	sum := sha256.Sum256([]byte(root))
	return "tree-" + hex.EncodeToString(sum[:8])
}

// recordSessionTree marks the tree a session stops on after its round as
// that session's: its fixes, and work it added after the round, are not sent
// round again to the next session. The next session that changes product
// code gets a round over the whole uncommitted diff, which includes them.
func recordSessionTree(root string, paths []string) {
	_ = saveStopState(followupTreeKey(root), "followup", verifygate.Fingerprint(root, paths))
}

// followupRound runs after a passing build, or after a change no build
// toolchain covers (shell, Java, Swift ...), whose behavior still needs the
// user's eyes even though nothing could be compiled. status is the sentence
// the round tells the agent about what the gate ran: statusPassed,
// statusUnbuilt, or what did not finish within the budget.
func followupRound(cmd *cobra.Command, in stopHookInput, root string, flag bool, status string) stopHookOutput {
	if !followupEnabled(flag) {
		return stopHookOutput{}
	}
	prev := readSessionRound(in.SessionID)
	if prev.tier == followupFull {
		recordSessionTree(root, verifygate.ProductPaths(cmd.Context(), root))
		return stopHookOutput{}
	}
	b := verifygate.BehaviorChange(cmd.Context(), root)
	if tier := nextFollowup(in.SessionID, root, verifygate.Fingerprint(root, b.Paths), b); tier != followupNone {
		out := followupOutput(b, tier, status, prev.tier == followupLight)
		st := reviewStateFor(in, root) // read only when a round is sent
		need := decideReview(st)
		if prev.tier == followupLight && need == reviewSettled && st.EditedAfter {
			need = reviewGrown // escalated: the change grew past what was reviewed
		}
		out.Reason = roundReason(out.Reason, need) + reviewModelNote(need, st, root) + parallelHint(cmd.Context(), root)
		if tier == followupFull {
			writeStopState(in.SessionID, "qa-pending", followupTreeKey(root))
			out.Reason += "\n" + proofInstructions
		}
		return out
	}
	if prev.tier != followupNone {
		recordSessionTree(root, b.Paths)
	}
	return stopHookOutput{}
}

// The status sentences of a verification round.
const (
	statusPassed  = "The build and tests pass."
	statusUnbuilt = "No build or test toolchain covers these files, so nothing was compiled or tested."
	// statusHangSuspected is the round after a suspected hang was let through.
	statusHangSuspected = "The build passes; the tests were suspected hung when the budget ran out and are not verified: " +
		"leave the full run to CI rather than starting it yourself with a longer -timeout, and do not call the change verified before it passes."
)

func followupOutput(b verifygate.Behavior, tier followupTier, status string, escalated bool) stopHookOutput {
	reason := followupLightReason
	if tier == followupFull {
		reason = followupFullReason
	}
	head := fmt.Sprintf("%d changed product code lines", b.Lines)
	if len(b.NewFiles) > 0 {
		head += fmt.Sprintf(", %d new product file(s)", len(b.NewFiles))
	}
	if escalated {
		head += " (grown since this session's light round)"
	}
	return stopHookOutput{Decision: "block", Reason: fmt.Sprintf("%s; %s verification round. %s %s", head, tier, status, reason)}
}
