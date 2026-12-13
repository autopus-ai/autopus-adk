package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/insajin/autopus-adk/pkg/debt"
)

// printDeclRows prints, for each item that can be declared a false
// positive, a row of debt.FalsePositivesPath with its reason left empty:
// copy the row and say why it is not debt. It returns how many it printed.
func printDeclRows(w io.Writer, items []debt.Item) int {
	n := 0
	for _, it := range items {
		if it.Kind == debt.KindCircular && it.File == debt.FalsePositivesPath {
			continue // stale rows need removal, never another declaration
		}
		key := debt.DeclKey(it)
		if key == "" {
			continue
		}
		if n == 0 {
			fmt.Fprintf(w, "rows for %s (fill in the reason; a row without one is rejected):\n%s\n", debt.FalsePositivesPath, debt.FalsePositivesHeader)
		}
		n++
		also := it.Also
		if len(also) > 2 {
			also = append(also[:2:2], fmt.Sprintf("%d more", len(it.Also)-2))
		}
		fmt.Fprintf(w, "%s\t%s:%d\t%s\t\n", debt.EscapeKey(key), it.File, it.Line, strings.Join(also, "; "))
	}
	return n
}

// falsePositiveHint is the way out for an item that is not debt.
const falsePositiveHint = "If a repeated block, parallel implementation, cross-language mirror or half-wired item is not debt " +
	"(the same words in unrelated enums, a wire type and a domain type, a package that may not import the other, a mirror " +
	"a parity test keeps in step: reason `pinned-by: <test>`), declare it with a row in " +
	debt.FalsePositivesPath + ": `auto debt check --keys` prints the rows (`auto debt --keys` also for mirrors, which " +
	"never block), and the last column says why. A declared item " +
	"leaves the report and the baseline; a row that matches nothing any more is reported until it is removed."

// falsePositiveRowHint fixes a row of the declarations file.
const falsePositiveRowHint = "Fix or remove the reported row of " + debt.FalsePositivesPath + ": each row is " +
	"`key<TAB>location<TAB>other_location<TAB>reason`, the key copied from `auto debt check --keys` (or the `key` of " +
	"`auto debt --json`), and the reason says why the item is not debt. A row whose item is gone is removed."
