package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// debtBase is the commit the change started from: --base when given,
// else the merge base with the default branch, chosen as `auto qa replay`
// chooses it.
func debtBase(ctx context.Context, root, ref string) (string, error) {
	commit, how, err := replayBase(ctx, root, ref)
	if err != nil {
		return "", err
	}
	switch {
	case ref == "" && strings.HasPrefix(how, "HEAD:"):
		return "", errors.New("no default branch (origin/HEAD, origin/main, main ...) to compare with")
	case ref == "" && strings.HasPrefix(how, "tip of "):
		// A shallow or single-branch clone has no merge base: the default
		// branch's tip has moved on, and code it fixed would look added.
		return "", errors.New("no merge base with the default branch (a shallow or single-branch clone?)")
	}
	return commit, nil
}

// changeJudge decides which roles and tables a change added when the
// baseline predates them: the lines added since the base the change
// started from, as the Stop hook judges the work tree against HEAD. Nil,
// with a warning, when the baseline is current or no base is found.
func changeJudge(ctx context.Context, root, ref string, base debt.Baseline) (debt.InChange, string, error) {
	if base.Current() && ref == "" {
		return nil, "", nil
	}
	commit, err := debtBase(ctx, root, ref)
	if err != nil {
		if ref != "" {
			return nil, "", err
		}
		return nil, "warning: " + debt.BaselinePath + " predates some measured kinds (roles, tables, raw writes, vacuous tests, safe write helpers, duplicate rules, non-independent assertions), and " + err.Error() +
			": new items of those kinds are not checked (exit 0); pass --base <ref> for the commit the change started from, or record a current baseline with `auto debt baseline --base <ref>`", nil
	}
	added := verifygate.AddedLinesSince(ctx, root, commit)
	return func(it debt.Item) bool { _, ok := inChange(it, added); return ok }, "", nil
}

func newDebtCheckCmd() *cobra.Command {
	var baseRef, profile, before, after, testLog string
	var entrypoints []string
	var keys, testsOnly bool
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Exit 1 when the work tree has debt items the baseline lacks (for CI)",
		Long: "Exit 1 when the work tree has debt items the baseline lacks. For older baselines, previously unmeasured " +
			"kinds such as duplicate-rule are judged by the lines added since the branch the change " +
			"started from: --base <ref>, or the merge base with origin/HEAD (origin/main, main ...); without one they are " +
			"not checked, and a warning says so. The lines added since that branch are also judged for tests that always skip " +
			"themselves and copies of a struct that leave out some of its fields, and new imports around a shared component (lint.shared_components); --test-log adds the tests a run skipped. Circular-test candidates are shown for review and never change the exit code.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, items, err := debtScan(cmd)
			if err != nil {
				return err
			}
			base, err := debt.LoadBaseline(root)
			if err != nil {
				return err
			}
			judge, warning, err := changeJudge(cmd.Context(), root, baseRef, base)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if err := checkReproFlip(out, before, after); err != nil {
				return err
			}
			warnFixPaths(cmd.Context(), out, root, baseRef)
			if err := checkPathCoverage(cmd.Context(), out, root, profile, entrypoints); err != nil {
				return err
			}
			if warning != "" {
				fmt.Fprintln(out, warning)
			}
			for _, it := range items {
				if testsOnly && (it.Kind != debt.KindCircular || (judge != nil && !judge(it))) {
					continue
				}
				if it.Kind == debt.KindCircular || it.Kind == debt.KindContextRisk {
					fmt.Fprintln(out, "report only: "+it.String())
				}
			}
			blocking, warn := debt.Blocking(debt.Unknown(items, base, judge))
			own, err := changeItems(cmd.Context(), out, root, baseRef, testLog)
			if err != nil {
				return err
			}
			blocking = append(blocking, own...)
			if testsOnly {
				blocking = slices.DeleteFunc(blocking, func(it debt.Item) bool {
					return it.Kind != debt.KindVacuous && it.Kind != debt.KindSkippedTest
				})
				warn = nil
			}
			for _, it := range warn {
				fmt.Fprintln(out, "warning: "+it.String())
			}
			if len(blocking) > 0 {
				for _, it := range blocking {
					fmt.Fprintln(out, "new: "+it.String())
				}
				if keys {
					printDeclRows(out, blocking)
				}
				if hint := declareHint(blocking); hint != "" {
					fmt.Fprintln(out, hint)
				}
				return fmt.Errorf("%d new technical-debt item(s)", len(blocking))
			}
			if testsOnly {
				fmt.Fprintln(out, "no new vacuous or skipped tests detected")
			} else {
				fmt.Fprintln(out, "no new technical debt")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&testLog, "test-log", "", "go test -json output: fail when a Go test the change added or edited was skipped in it")
	cmd.Flags().StringVar(&before, "repro-before", "", "Isolated reviewer bug assertion (go test -json before fix, must pass)")
	cmd.Flags().StringVar(&after, "repro-after", "", "Same reviewer assertion after fix (must fail)")
	cmd.Flags().StringVar(&profile, "coverprofile", "", "Go coverage profile for the isolated regression test")
	cmd.Flags().StringArrayVar(&entrypoints, "entrypoint", nil, "Expected function location from go tool cover -func (module/file.go:line, repeatable)")
	cmd.Flags().StringVar(&baseRef, "base", "", "The branch or commit the change started from (default: merge base with origin/HEAD)")
	cmd.Flags().BoolVar(&testsOnly, "tests-only", false, "Limit debt findings to new vacuous and skipped tests, with circular tests reported for review")
	cmd.Flags().BoolVar(&keys, "keys", false, "Also print each new item that can be declared a false positive as a row of "+debt.FalsePositivesPath)
	return cmd
}

func newDebtBaselineCmd() *cobra.Command {
	var force bool
	var baseRef string
	cmd := &cobra.Command{
		Use:   "baseline",
		Short: "Record the current debt items in " + debt.BaselinePath + "; refuses new items unless --force",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, items, err := debtScan(cmd)
			if err != nil {
				return err
			}
			var judge debt.InChange
			if base, err := debt.LoadBaseline(root); err == nil && (!base.Current() || baseRef != "") {
				if judge, _, err = changeJudge(cmd.Context(), root, baseRef, base); err != nil {
					return err
				}
			}
			added, removed, err := debt.WriteBaselineIn(root, items, force, judge)
			if errors.Is(err, debt.ErrNewDebt) {
				base, _ := debt.LoadBaseline(root)
				blocking, _ := debt.Blocking(debt.Unknown(items, base, judge))
				return fmt.Errorf("%w:\n  %s%s", err, describeDebt(blocking), withHint(declareHint(blocking)))
			}
			if err != nil {
				return err
			}
			recorded := 0
			for _, it := range items {
				switch it.Kind {
				case debt.KindMirror, debt.KindOrphan, debt.KindChurnedPin, debt.KindCircular, debt.KindDeclaration, debt.KindContextRisk, debt.KindInvariant:
					continue
				}
				if !recordOnly(it) {
					recorded++
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "wrote %s: %d items (%d removed, %d added); commit it\n", debt.BaselinePath, recorded, removed, added)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Record new items too (say why in the commit)")
	cmd.Flags().StringVar(&baseRef, "base", "", "Over an older baseline: the branch the change started from, so newly added debt is refused")
	return cmd
}

// recordOnly is an item that records what exists (a known table, a role's
// implementation) rather than debt: never listed as debt.
func recordOnly(it debt.Item) bool { return it.Kind == debt.KindTable || it.Kind == debt.KindRoleUnit }

// shownItems are the items a report prints: records only where new.
func shownItems(root string, items []debt.Item) []debt.Item {
	base, err := debt.LoadBaseline(root)
	fresh := map[string]bool{}
	if err == nil {
		for _, it := range debt.New(items, base) {
			fresh[it.Key] = true
		}
	}
	var out []debt.Item
	for _, it := range items {
		if !recordOnly(it) || (it.Kind == debt.KindTable && err == nil && fresh[it.Key]) {
			out = append(out, it)
		}
	}
	return out
}

func printDebtWarnings(w io.Writer, warnings []string) {
	for _, m := range warnings {
		fmt.Fprintln(w, "warning: "+m)
	}
}
