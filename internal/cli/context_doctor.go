package cli

import (
	"context"
	"fmt"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

// syncContextRule brings the work tree's context rule in line with its
// committed facts, for facts a pull or a branch switch brought in.
func syncContextRule(ctx context.Context, dir string) {
	if store, err := projctx.Open(ctx, dir); err == nil {
		_ = store.SyncRule(store.Root)
	}
}

// syncChecklist writes the implementation checklist the next session
// reads before it writes code (a project with no lessons gets the built-in
// defect classes) and records the first debt baseline where there is none,
// so the checks the checklist names work from the first session. A
// problem is a warning for the caller to print; it never stops the command.
func syncChecklist(ctx context.Context, dir string) []string {
	var warnings []string
	wt := worktreeTop(ctx, dir)
	if changed, _ := harnessfb.SyncChecklistDocs(wt); len(changed) > 0 {
		if err := rerecordRootDocs(wt, changed); err != nil {
			warnings = append(warnings, "implementation checklist: "+err.Error())
		}
	}
	if err := harnessfb.SyncChecklist(harnessfb.ProjectRoot(ctx, dir), wt); err != nil {
		warnings = append(warnings, "implementation checklist: "+err.Error())
	}
	if w := recordFirstBaseline(ctx, dir); w != "" {
		warnings = append(warnings, w)
	}
	return warnings
}

// refreshContext brings fact labels, rule files and owned root-document
// blocks in line after an explicit command; a problem is only reported.
func refreshContext(ctx context.Context, dir string) []string {
	store, err := projctx.Open(ctx, dir)
	if err != nil {
		return nil
	}
	if err := store.Refresh(); err != nil {
		return []string{"auto context: " + err.Error()}
	}
	return nil
}

// contextFreshness is doctor's line about context facts: proposals waiting
// for a decision, and how many facts are kept. A repository with neither
// gets no line.
func contextFreshness(dir string) (freshnessCheckResult, bool) {
	store, err := projctx.Open(context.Background(), dir)
	if err != nil {
		return freshnessCheckResult{}, false
	}
	pending, _ := store.Pending()
	approved, _ := store.Approved()
	machine, _ := store.Machine()
	if len(pending)+len(approved)+len(machine) == 0 {
		return freshnessCheckResult{}, false
	}
	res := freshnessCheckResult{id: "doctor.evidence.context", present: true, severity: "info", status: "pass",
		detail: fmt.Sprintf("context facts: %d approved, %d machine-only, no pending proposals", len(approved), len(machine))}
	if len(pending) > 0 {
		res.hasWarn, res.severity, res.status = true, "warning", "warn"
		res.detail = fmt.Sprintf("%d context proposal(s) wait for a decision (%d approved, %d machine-only); "+
			"run 'auto context list', then 'auto context approve|reject <id>' or 'auto context check'", len(pending), len(approved), len(machine))
	}
	return res, true
}
