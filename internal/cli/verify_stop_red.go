package cli

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/content"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// tddExempt is the line a reply ends with when a source change has no
// behavior to test, such as a pure refactor or a generated file.
var tddExempt = regexp.MustCompile(`(?m)^\s*TDD-exempt:\s*\S`)

// minRedBudget is the least time worth giving the before-the-change run.
const minRedBudget = 30 * time.Second

// tddEnforced reports whether the project asks for test-first work:
// methodology.mode tdd with enforce: true, unless AUTOPUS_TDD_STOP=off.
func tddEnforced(root string) bool {
	if strings.EqualFold(os.Getenv("AUTOPUS_TDD_STOP"), "off") {
		return false
	}
	cfg := nearestConfig(root)
	return cfg != nil && cfg.Methodology.Enforce && content.NormalizeMethodologyMode(cfg.Methodology.Mode) == "tdd"
}

// redGate runs after the tests pass on the changed tree. It returns nil when
// the tree may be recorded as passing; otherwise the output to return, and
// the tree is checked again at the next stop.
func redGate(ctx context.Context, in stopHookInput, root string, changed []string, budget time.Duration) (*stopHookOutput, string) {
	reused := in.attempt != nil && in.attempt.reusedGo
	if !reused && (!tddEnforced(root) || tddExempt.MatchString(in.LastAssistantMessage)) {
		return nil, ""
	}
	// A missing test is known without running anything, so it is judged
	// even when the build and tests spent the whole budget.
	res, decided := verifygate.PrecheckRedAt(ctx, root, changed)
	if !decided {
		if budget < minRedBudget {
			return &stopHookOutput{SystemMessage: "auto verify stop: no time left to run the changed tests against the code before the change; test-first was not checked"}, ""
		}
		res = verifygate.CheckRed(ctx, root, changed, budget)
	}
	return redDecision(in, root, res, reused)
}

// Stop before an expensive build if all candidate tests were deleted.
// Other test-first checks still run only after current results are known.
func deletedTestGate(ctx context.Context, in stopHookInput, root string, changed []string) *stopHookOutput {
	if !tddEnforced(root) || tddExempt.MatchString(in.LastAssistantMessage) || backgroundWriters(in) > 0 {
		return nil
	}
	pre, decided := verifygate.PrecheckRedAt(ctx, root, changed)
	if !decided || pre.Verdict != verifygate.RedNoTest || len(pre.DeletedTests) == 0 {
		return nil
	}
	out, _ := redDecision(in, root, pre, false)
	return out
}

func redDecision(in stopHookInput, root string, res verifygate.RedResult, reused bool) (*stopHookOutput, string) {
	var reason string
	evidence := terminalSafe(res.Detail)
	var gap string
	if res.Reviewable {
		if res.Verdict == verifygate.RedPassesBefore {
			gap = gapPassedBefore
		} else if res.Verdict == verifygate.RedUnavailable {
			gap = gapNodeReplay
		}
	}
	switch res.Verdict {
	case verifygate.RedNotApplicable, verifygate.RedProven:
		if reused && res.Verdict == verifygate.RedProven {
			evidence = joinWarnings(evidence, "Local test-first comparison verified against HEAD.")
		}
		return nil, evidence
	case verifygate.RedUnavailable:
		return &stopHookOutput{testFirstGap: gap, SystemMessage: "auto verify stop: could not run the changed tests against the code before the change (" +
			evidence + "); test-first was not checked"}, ""
	case verifygate.RedNoTest:
		reason = fmt.Sprintf("Test-first (methodology: tdd): product source changed (%s) but no test changed for that target. "+
			"Add a test that fails without this change and passes with it.", strings.Join(res.Sources, ", "))
	case verifygate.RedPassesBefore:
		if reused {
			names, _ := verifygate.ChangedGoTests(root, res.Tests)
			if len(names) > 0 {
				evidence = joinWarnings(evidence, "Local Go tests passing on HEAD: "+strings.Join(names, ", "))
			}
		}
		reason = fmt.Sprintf("Test-first (methodology: tdd): the changed tests (%s) also pass against the code before this change, "+
			"so they do not test it. Add an assertion that fails without the change to %s.",
			strings.Join(res.Tests, ", "), strings.Join(res.Sources, ", "))
	}
	reason = joinWarnings(reason, evidence)
	if countStopBlock(in.SessionID) > verifyStopMaxBlocks {
		return &stopHookOutput{testFirstGap: gap, SystemMessage: "auto verify stop: test-first still not shown after several attempts; ending anyway. " + reason}, ""
	}
	return &stopHookOutput{testFirstGap: gap, Decision: "block", Reason: reason +
		"\n\nIf the change has no behavior to test (a pure refactor, a rename, generated output), end your reply with a line " +
		"`TDD-exempt: <reason>` instead."}, ""
}
