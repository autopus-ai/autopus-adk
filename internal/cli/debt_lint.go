package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/insajin/autopus-adk/pkg/debt"
)

// printHelpers names the files that declare themselves safe write helpers:
// each exempts every write in it.
func printHelpers(w io.Writer, items []debt.Item) {
	var names []string
	for _, it := range items {
		if it.Kind == debt.KindSafeHelper {
			names = append(names, fmt.Sprintf("%s:%d", it.File, it.Line))
		}
	}
	if len(names) > 0 {
		fmt.Fprintln(w, "safe write helpers (their writes are exempt): "+strings.Join(names, ", "))
	}
}

// debtSafeWriters are the project's declared safe write helpers
// (lint.safe_write_helpers).
func debtSafeWriters(root string) []string {
	if cfg := nearestConfig(root); cfg != nil {
		return cfg.Lint.SafeWriteHelpers
	}
	return nil
}

// recordFirstBaseline records the debt a project already carries when it
// has no baseline yet (`auto init`, and `auto update` of a project that
// never recorded one), so the ratchet refuses new debt from the first
// session. It leaves no index behind; a problem is returned as a warning.
func recordFirstBaseline(ctx context.Context, dir string) string {
	root := worktreeTop(ctx, dir)
	if _, err := debt.LoadBaseline(root); !errors.Is(err, debt.ErrNoBaseline) {
		return ""
	}
	items, err := debt.ScanWith(ctx, root, debt.Options{MaxLines: debtMaxLines(root), SafeWriteHelpers: debtSafeWriters(root), NoIndex: true})
	if err != nil {
		return ""
	}
	if _, _, err := debt.WriteBaseline(root, items, false); err != nil {
		return "auto debt baseline: " + err.Error()
	}
	return ""
}

// debtBlockReason says what to do with the new items. A new role
// implementation, a new table or a declaration that does not hold is
// resolved in the code, never by recording it: the way out of the baseline
// is for a person, not for the agent the block stops.
func debtBlockReason(where string, mine []debt.Item, undeclared bool) string {
	if undeclared {
		return "This change adds code a check refuses until it is fixed or declared: " + where + ".\n\n" + declareHint(mine)
	}
	return "This change adds technical debt the baseline (" + debt.BaselinePath + ") does not have: " + where + ".\n\n" +
		"Remove each one before finishing: call one shared function instead of repeating a block, extend the existing list or type " +
		"instead of adding a parallel one (a second role list, prompt path or approval queue), and do what a TODO/FIXME/HACK/XXX defers " +
		"(or reference its issue, e.g. TODO(#123), when it must wait). A parallel item that shares only common words (low/medium/high, " +
		"HTTP methods) with another is not a second implementation. If one is deliberate, say why in your reply and record it with " +
		"`auto debt baseline --force`; the baseline is committed, so a person sees it in review."
}
