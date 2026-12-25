package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/changecheck"
	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/impact"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// changeStopBudget bounds the checks of the added lines in one stop.
const changeStopBudget = 3 * time.Second

// changeGate blocks once a session for each always-skipped test, partial
// copy and bypassed shared component the change adds, and warns when a mock lacks a response field the
// change added. It needs no debt baseline: only added lines are judged.
func changeGate(ctx context.Context, in stopHookInput, root string, changed []string) (*stopHookOutput, string) {
	if !debtStopEnabled(root) || writersPresent(in) {
		return nil, ""
	}
	ctx, cancel := context.WithTimeout(ctx, changeStopBudget)
	defer cancel()
	warning := staleMockNote(ctx, in.SessionID, root, changed)
	items, err := changecheck.Check(ctx, root, "HEAD")
	if err != nil {
		warning = joinWarnings(warning, "auto verify stop: "+err.Error()+"; `auto debt check` judges all of them")
	}
	shared, err := sharedComponents(root)
	if err != nil {
		warning = joinWarnings(warning, "auto verify stop: "+err.Error())
	}
	items = append(items, changecheck.Bypasses(ctx, root, "HEAD", shared)...)
	if len(items) == 0 {
		return nil, warning
	}
	keys := make([]string, 0, len(items))
	for _, it := range items {
		keys = append(keys, debtID(it))
	}
	if !firstNotice(in.SessionID, "change-items", keys) {
		return nil, joinWarnings(warning, "auto verify stop: still in the change: "+describeDebt(items))
	}
	return &stopHookOutput{Decision: "block", Reason: "This change adds code that hides a fault or goes around a shared component: " + describeDebt(items) + ".\n\n" +
		declareHint(items)}, warning
}

// firstNotice reports whether any key was not noted before in this session
// under kind, and notes them all.
func firstNotice(session, kind string, keys []string) bool {
	seen := strings.Split(readStopState(session, kind), "\n")
	fresh := false
	for _, k := range keys {
		if !slices.Contains(seen, k) {
			seen, fresh = append(seen, k), true
		}
	}
	if fresh {
		writeStopState(session, kind, strings.TrimSpace(strings.Join(seen, "\n")))
	}
	return fresh
}

// staleMockNote names the mocks and fixtures that still answer without a
// field the change added to a response, once a session for each.
func staleMockNote(ctx context.Context, session, root string, changed []string) string {
	stale := impact.StaleMocks(ctx, root, "HEAD", changed)
	if len(stale) == 0 {
		return ""
	}
	keys := make([]string, 0, len(stale))
	for _, s := range stale {
		keys = append(keys, s.String())
	}
	if !firstNotice(session, "stale-mocks", keys) {
		return ""
	}
	return "auto verify stop: test data may be out of date: " + strings.Join(firstN(keys, 5), "; ") +
		". Update it, or the browser tests fail only in CI; `auto impact` lists the specs to run"
}

// skipGate sends a passing run back when a test the change added or edited
// was skipped: it proves nothing about the change. Once a session for each
// test; after that the stop goes through with the note.
func skipGate(session string, skipped []verifygate.SkippedTest) (block *stopHookOutput, note string) {
	if len(skipped) == 0 {
		return nil, ""
	}
	keys, parts := make([]string, 0, len(skipped)), make([]string, 0, len(skipped))
	for _, s := range skipped {
		keys = append(keys, s.Key)
		part := fmt.Sprintf("%s (%s:%d)", s.Key, s.File, s.Line)
		if s.Reason != "" {
			part += ": " + clip(terminalSafe(s.Reason), 160)
		}
		parts = append(parts, part)
	}
	what := fmt.Sprintf("%d test(s) this change adds or edits are not proven, because they were skipped: %s",
		len(skipped), strings.Join(firstN(parts, 5), "; "))
	if !firstNotice(session, "skipped-tests", keys) {
		return nil, "auto verify stop: " + what
	}
	return &stopHookOutput{Decision: "block", Reason: what + ".\n\n" + kindHint(debt.KindSkippedTest)}, ""
}
