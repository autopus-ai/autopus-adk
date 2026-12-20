package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// newDebtCmd measures technical debt as items code can count and keeps a
// committed baseline the Stop hook ratchets against.
func newDebtCmd() *cobra.Command {
	var asJSON, noOrphans, noChurn, keys bool
	var churnDays, churnMin int
	var callers []string
	cmd := &cobra.Command{
		Use:   "debt",
		Short: "List technical-debt items: debt markers, files near the size limit, repeated code blocks, parallel implementations",
		Long: "Measures debt the same way every time: TODO/FIXME/HACK/XXX comments without an issue reference, product " +
			"files within a tenth of architecture.max_file_lines, runs of code lines repeated in several places, and parallel " +
			"implementations (lists of the same values, types of the same fields or name in another place). A duplicate-rule is " +
			"a repeated Go, Python, TypeScript or Rust predicate in one package or directory with at least two comparisons over parameters and literals. Tests, " +
			"docs, generated files and harness directories are excluded from these product measures. `baseline` records the items in " + debt.BaselinePath +
			" (commit it); the Stop hook then blocks once on items the baseline lacks (AUTOPUS_DEBT_STOP=off or " +
			"hooks.debt_stop: false turns that off). `cleanup` prints the largest items to clean first. Capability items are " +
			"one role (scheduler, approval queue, notification path, tables of one purpose, roles in " + debt.ConceptsPath +
			") built more than once; `concepts` lists the roles and their owners. Half-wired code (uncalled functions, " +
			"routes no client requests, unused tables) is reported here and by `orphans`, and never blocks. Churned pins are " +
			"test lines git history shows edited again and again in a literal only (a version, a count, a wording pinned " +
			"by hand); they are reported here and never block. Circular-test candidates are Go, TypeScript/JavaScript and Rust " +
			"tests that may take their inputs or expectations from a table or contract function used by the code under test. " +
			"Rust support covers #[cfg(test)] modules, including linked module files. Review these candidates for an " +
			"independent expected value. They appear here and in `auto debt check` without blocking. The report also " +
			"names mirror rows pinned by a candidate. A repeated " +
			"block, parallel implementation, cross-language mirror, half-wired item, churned pin or circular test that is not debt is declared in " + debt.FalsePositivesPath +
			": one row per item, `key<TAB>location<TAB>other_location<TAB>reason`, with NUL in the key written as \\u0000 " +
			"and the reason required; a row stands for one item (the one in its location's file first, else any of its key), " +
			"and the key holds no file, so a moved item keeps its row. " +
			"`--keys` (here, on `check` and on `orphans`) prints the rows to copy. A declared item leaves the report and the " +
			"baseline; a row without a reason, or one that matches nothing any more, is reported and blocks like new debt. " +
			"Stale circular-test rows only warn. Orphan and churned-pin rows are judged where those are measured and never block. A churned-pin key is the " +
			"line's shape; the location binds the row to its file and line (a renamed file's row follows the line), and " +
			"the row is stale once no line of that shape is left in the file. A mirror row's reason may be " +
			"`pinned-by: <TestName>` or `pinned-by: \"<test title>\"`: the parity test must still be declared in a scanned " +
			"test file. A missing test remains a blocking bad declaration.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if churnDays < 1 || churnMin < 1 {
				return fmt.Errorf("--churn-days and --churn-min must be at least 1 (got %d and %d)", churnDays, churnMin)
			}
			root, items, err := debtScan(cmd)
			if err != nil {
				return err
			}
			if !noOrphans {
				orphans, warnings, err := debt.Orphans(cmd.Context(), root, callers)
				if err != nil {
					return err
				}
				printDebtWarnings(cmd.ErrOrStderr(), warnings)
				items = append(items, orphans...)
			}
			if !noChurn {
				// History is a report's extra: a repository without commits
				// (or git) still gets the rest of the report.
				pins, err := debt.ChurnedPins(cmd.Context(), root, churnDays, churnMin)
				if err != nil {
					printDebtWarnings(cmd.ErrOrStderr(), []string{"churned pins not measured: " + err.Error()})
				}
				items = append(items, pins...)
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), shownItems(root, items))
			}
			if keys {
				printDeclRows(cmd.OutOrStdout(), items)
				return nil
			}
			printDebt(cmd.OutOrStdout(), root, items)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&keys, "keys", false, "Print each item that can be declared a false positive as a row of "+debt.FalsePositivesPath)
	cmd.Flags().BoolVar(&noOrphans, "no-orphans", false, "Skip the half-wired measure (it reads every code file)")
	cmd.Flags().BoolVar(&noChurn, "no-churn", false, "Skip the churned-pin measure (it reads the git history of test files)")
	cmd.Flags().IntVar(&churnDays, "churn-days", debt.ChurnDays, "Days of git history the churned-pin measure reads")
	cmd.Flags().IntVar(&churnMin, "churn-min", debt.ChurnMinEdits, "Literal-only edits that make a test line a churned pin")
	cmd.Flags().StringSliceVar(&callers, "callers", nil, "More directories whose code calls this project's routes (another repository)")
	cmd.AddCommand(newFeedbackCmd("debt"), newDebtBaselineCmd(), newDebtCheckCmd(), newDebtCleanupCmd(), newDebtConceptsCmd(), newDebtOrphansCmd())
	return cmd
}

func debtScan(cmd *cobra.Command) (string, []debt.Item, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", nil, err
	}
	root := worktreeTop(cmd.Context(), cwd)
	opt := debt.Options{MaxLines: debtMaxLines(root), SafeWriteHelpers: debtSafeWriters(root)}
	if base, err := debt.LoadBaseline(root); err == nil {
		opt.Baseline = &base
	}
	items, err := debt.ScanWith(cmd.Context(), root, opt)
	return root, items, err
}

func printDebt(w io.Writer, root string, items []debt.Item) {
	n := map[debt.Kind]int{}
	var shown []debt.Item
	for _, it := range items {
		n[it.Kind]++
		if !recordOnly(it) && it.Kind != debt.KindCapability && it.Kind != debt.KindOrphan && it.Kind != debt.KindChurnedPin {
			shown = append(shown, it)
		}
	}
	fmt.Fprintf(w, "technical-debt items: %d (repeated blocks %d, duplicate rules %d, parallel implementations %d, same role built again %d, markers %d, "+
		"near the size limit %d; mirrored in another language %d, circular tests %d, not blocking; tables known %d)\n",
		len(items)-n[debt.KindTable]-n[debt.KindRoleUnit]-n[debt.KindOrphan]-n[debt.KindChurnedPin], n[debt.KindDuplicate], n[debt.KindRule], n[debt.KindParallel], n[debt.KindCapability],
		n[debt.KindMarker], n[debt.KindNearLimit], n[debt.KindMirror], n[debt.KindCircular], n[debt.KindTable])
	base, err := debt.LoadBaseline(root)
	switch {
	case errors.Is(err, debt.ErrNoBaseline):
		fmt.Fprintln(w, "no baseline yet: `auto debt baseline` records these, and the Stop hook then refuses new ones")
	case err == nil:
		fresh := debt.New(items, base)
		recordedItems := 0
		for _, it := range base.Items {
			if !recordOnly(it) {
				recordedItems++
			}
		}
		fmt.Fprintf(w, "baseline %d items; new since it: %d\n", recordedItems, len(fresh))
		for _, it := range fresh {
			fmt.Fprintln(w, "  new: "+it.String())
		}
	}
	for _, it := range shown {
		fmt.Fprintln(w, "- "+it.String())
	}
	printHelpers(w, items)
	printCapabilities(w, items)
	printOrphans(w, items, 20)
	printChurnedPins(w, items, 20)
}

func newDebtCleanupCmd() *cobra.Command {
	var top int
	cmd := &cobra.Command{
		Use:   "cleanup",
		Short: "Print cleanup instructions for the largest debt items (for a weekly cleanup session)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, items, err := debtScan(cmd)
			if err != nil {
				return err
			}
			if orphans, warnings, err := debt.Orphans(cmd.Context(), root, nil); err == nil {
				printDebtWarnings(cmd.ErrOrStderr(), warnings)
				items = append(items, orphans...)
			}
			fmt.Fprint(cmd.OutOrStdout(), debt.CleanupBrief(items, top))
			return nil
		},
	}
	cmd.Flags().IntVar(&top, "top", 5, "How many items to take on")
	return cmd
}

// parallelHint names the parallel implementations on lines this change
// added, known or new, for the verification round's reviewer to judge:
// whether the change should have extended one of them instead. Code finds
// the candidates; the reviewer decides. Empty when there are none or the
// index is not ready within its budget.
func parallelHint(ctx context.Context, root string) string {
	// The same switch as the ratchet, and only where a baseline exists: a
	// project without one gets no scan and no index from the Stop hook.
	if !debtStopEnabled(root) {
		return ""
	}
	if _, err := debt.LoadBaseline(root); err != nil {
		return ""
	}
	items, err := debt.ScanWith(ctx, root, debt.Options{SizeOf: func(string) bool { return false },
		Deadline: time.Now().Add(debtStopBudget)})
	if err != nil {
		return ""
	}
	added := verifygate.AddedLines(ctx, root)
	var hits, mirrors []string
	for _, it := range items {
		at, ok := inChange(it, added)
		switch {
		case !ok:
		case it.Kind == debt.KindParallel && len(hits) < 5:
			hits = append(hits, at.String())
		case it.Kind == debt.KindMirror && len(mirrors) < 5:
			mirrors = append(mirrors, at.String())
		}
	}
	var out string
	if len(hits) > 0 {
		out += "\n\nThis change adds code with parallel copies elsewhere: " + strings.Join(hits, "; ") +
			". Have the reviewer judge each: if it is the same concept (a second role list, prompt path, approval queue), " +
			"the change extends the existing one instead; a deliberate separate one says why."
	}
	if len(mirrors) > 0 {
		out += "\n\nThis change adds code mirrored in another language: " + strings.Join(mirrors, "; ") +
			". Have the reviewer judge whether both should come from one definition (a shared JSON or YAML file, an " +
			"OpenAPI or protobuf schema, generated code) so they cannot drift; this does not block."
	}
	return out
}
