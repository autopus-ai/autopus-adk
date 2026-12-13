package cli

import (
	"fmt"
	"io"

	"github.com/insajin/autopus-adk/pkg/debt"
)

// churnHint is the fix for a churned pin: stop restating by hand what the
// product already knows.
const churnHint = "fix: derive the expected value from its source of truth (the version constant, the list the count " +
	"comes from; not the expected result of a mapping or allow-list, which stays an independent literal), assert the kind of error or behaviour instead of its wording, or move the whole output to a golden " +
	"file updated by one command; a pin that must stay is declared in " + debt.FalsePositivesPath + " (`auto debt --keys`)"

// printChurnedPins counts the churned pins and their files and lists up to
// limit of them, the most edited first (zero: all).
func printChurnedPins(w io.Writer, items []debt.Item, limit int) {
	var pins []debt.Item
	files := map[string]bool{}
	for _, it := range items {
		if it.Kind == debt.KindChurnedPin {
			pins = append(pins, it)
			files[it.File] = true
		}
	}
	if len(pins) == 0 {
		return
	}
	fmt.Fprintf(w, "churned test pins, report only: %d lines in %d files (%s)\n", len(pins), len(files), churnHint)
	for i, it := range pins {
		if limit > 0 && i == limit {
			fmt.Fprintf(w, "  ... %d more (`auto debt --json`)\n", len(pins)-limit)
			break
		}
		fmt.Fprintf(w, "  - %s:%d %s\n", it.File, it.Line, it.Text)
	}
}
