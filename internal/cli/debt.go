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
	var asJSON, noOrphans bool
	var callers []string
	cmd := &cobra.Command{
		Use:   "debt",
		Short: "List technical-debt items: debt markers, files near the size limit, repeated code blocks, parallel implementations",
		Long: "Measures debt the same way every time: TODO/FIXME/HACK/XXX comments without an issue reference, product " +
			"files within a tenth of architecture.max_file_lines, runs of code lines repeated in several places, and parallel " +
			"implementations (lists of the same values, types of the same fields or name in another place). Tests, " +
			"docs, generated files and harness directories are not counted. `baseline` records the items in " + debt.BaselinePath +
			" (commit it); the Stop hook then blocks once on items the baseline lacks (AUTOPUS_DEBT_STOP=off or " +
			"hooks.debt_stop: false turns that off). `cleanup` prints the largest items to clean first. Capability items are " +
			"one role (scheduler, approval queue, notification path, tables of one purpose, roles in " + debt.ConceptsPath +
			") built more than once; `concepts` lists the roles and their owners. Half-wired code (uncalled functions, " +
			"routes no client requests, unused tables) is reported here and by `orphans`, and never blocks.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, items, err := debtScan(cmd)
			if err != nil {
				return err
			}
			if !noOrphans {
				orphans, err := debt.Orphans(cmd.Context(), root, callers)
				if err != nil {
					return err
				}
				items = append(items, orphans...)
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), items)
			}
			printDebt(cmd.OutOrStdout(), root, items)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&noOrphans, "no-orphans", false, "Skip the half-wired measure (it reads every code file)")
	cmd.Flags().StringSliceVar(&callers, "callers", nil, "More directories whose code calls this project's routes (another repository)")
	cmd.AddCommand(newDebtBaselineCmd(), newDebtCheckCmd(), newDebtCleanupCmd(), newDebtConceptsCmd(), newDebtOrphansCmd())
	return cmd
}

func debtScan(cmd *cobra.Command) (string, []debt.Item, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", nil, err
	}
	root := worktreeTop(cmd.Context(), cwd)
	items, err := debt.Scan(cmd.Context(), root, debtMaxLines(root))
	return root, items, err
}

func printDebt(w io.Writer, root string, items []debt.Item) {
	n := map[debt.Kind]int{}
	var shown []debt.Item
	for _, it := range items {
		n[it.Kind]++
		if it.Kind != debt.KindTable && it.Kind != debt.KindCapability && it.Kind != debt.KindOrphan {
			shown = append(shown, it)
		}
	}
	fmt.Fprintf(w, "technical-debt items: %d (repeated blocks %d, parallel implementations %d, same role built again %d, markers %d, "+
		"near the size limit %d; mirrored in another language %d, not blocking; tables known %d)\n",
		len(items)-n[debt.KindTable]-n[debt.KindOrphan], n[debt.KindDuplicate], n[debt.KindParallel], n[debt.KindCapability],
		n[debt.KindMarker], n[debt.KindNearLimit], n[debt.KindMirror], n[debt.KindTable])
	base, err := debt.LoadBaseline(root)
	switch {
	case errors.Is(err, debt.ErrNoBaseline):
		fmt.Fprintln(w, "no baseline yet: `auto debt baseline` records these, and the Stop hook then refuses new ones")
	case err == nil:
		fresh := debt.New(items, base)
		fmt.Fprintf(w, "baseline %d items; new since it: %d\n", len(base.Items), len(fresh))
		for _, it := range fresh {
			fmt.Fprintln(w, "  new: "+it.String())
		}
	}
	for _, it := range shown {
		fmt.Fprintln(w, "- "+it.String())
	}
	printCapabilities(w, items)
	printOrphans(w, items, 20)
}

func newDebtBaselineCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "baseline",
		Short: "Record the current debt items in " + debt.BaselinePath + "; refuses new items unless --force",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, items, err := debtScan(cmd)
			if err != nil {
				return err
			}
			added, removed, err := debt.WriteBaseline(root, items, force)
			if errors.Is(err, debt.ErrNewDebt) {
				base, _ := debt.LoadBaseline(root)
				blocking, _ := debt.Blocking(debt.New(items, base))
				return fmt.Errorf("%w:\n  %s", err, describeDebt(blocking))
			}
			if err != nil {
				return err
			}
			recorded := 0
			for _, it := range items {
				if it.Kind != debt.KindMirror { // mirrors are hints, not recorded
					recorded++
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "wrote %s: %d items (%d removed, %d added); commit it\n", debt.BaselinePath, recorded, removed, added)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Record new items too (say why in the commit)")
	return cmd
}

func newDebtCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Exit 1 when the work tree has debt items the baseline lacks (for CI)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, items, err := debtScan(cmd)
			if err != nil {
				return err
			}
			base, err := debt.LoadBaseline(root)
			if err != nil {
				return err
			}
			blocking, warn := debt.Blocking(debt.New(items, base))
			for _, it := range warn {
				fmt.Fprintln(cmd.OutOrStdout(), "warning: "+it.String())
			}
			if len(blocking) > 0 {
				for _, it := range blocking {
					fmt.Fprintln(cmd.OutOrStdout(), "new: "+it.String())
				}
				if hint := declareHint(blocking); hint != "" {
					fmt.Fprintln(cmd.OutOrStdout(), hint)
				}
				return fmt.Errorf("%d new technical-debt item(s)", len(blocking))
			}
			fmt.Fprintln(cmd.OutOrStdout(), "no new technical debt")
			return nil
		},
	}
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
			if orphans, err := debt.Orphans(cmd.Context(), root, nil); err == nil {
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
