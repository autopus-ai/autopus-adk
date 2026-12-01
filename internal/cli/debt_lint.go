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
