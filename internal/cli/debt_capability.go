package cli

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/debt"
)

// newDebtConceptsCmd lists the role registry: each role, its one owner and
// the implementations found; --draft writes the proposal a person confirms.
func newDebtConceptsCmd() *cobra.Command {
	var draft, asJSON, sites bool
	cmd := &cobra.Command{
		Use:   "concepts",
		Short: "List the roles (" + debt.ConceptsPath + "), their owners and implementations; --draft proposes owners",
		Long: "Validates " + debt.ConceptsPath + " (exactly one owner per role; exit 1 otherwise) and lists every role the " +
			"registry names or the code implements. --draft writes the registry with each unconfirmed role that has two " +
			"or more implementations: the largest as owner, the rest as candidates, marked draft: true. A role is enforced " +
			"only after a person checks its owner and deletes draft: true. The confirmed owners are written to the session " +
			"rule " + strings.Join(debt.RuleFiles, " and ") + " (generated files a person may replace). --sites lists every place that writes, sets, updates or decides on " +
			"what a role's match reserves (context_keys, writers, states, columns); run it on the merged tree when branches come together.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := debtRoot(cmd)
			if err != nil {
				return err
			}
			if sites {
				return printOwnerSites(cmd, root, asJSON)
			}
			reports, reg, err := debt.Roles(cmd.Context(), root)
			if err != nil {
				return err
			}
			if draft {
				next := debt.Draft(reports, reg)
				dst, err := debt.WriteDraft(root, next)
				if err != nil {
					return err
				}
				drafted := 0
				for _, r := range next.Roles {
					if r.Draft {
						drafted++
					}
				}
				fmt.Fprintf(cmd.OutOrStdout(), "wrote %s: %d role(s), %d draft; check each draft owner and delete `draft: true` to enforce it\n",
					dst, len(next.Roles), drafted)
				if dst != debt.ConceptsPath {
					fmt.Fprintf(cmd.OutOrStdout(), "%s holds a person's roles or comments, so it was left as it is; copy what you confirm from %s\n",
						debt.ConceptsPath, dst)
				}
				if reports, _, err = debt.Roles(cmd.Context(), root); err != nil {
					return err
				}
			}
			if err := debt.SyncRule(root, reports); err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "warning: "+err.Error())
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), reports)
			}
			printRoles(cmd.OutOrStdout(), reports)
			return nil
		},
	}
	cmd.Flags().BoolVar(&sites, "sites", false, "List every place that does what a confirmed role reserves for its owner; exit 1 when one is outside it")

	cmd.Flags().BoolVar(&draft, "draft", false, "Write a draft registry from what the code implements")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.MarkFlagsMutuallyExclusive("sites", "draft")
	return cmd
}

func printRoles(w io.Writer, reports []debt.RoleReport) {
	if len(reports) == 0 {
		fmt.Fprintln(w, "no roles: nothing in the code plays a built-in role and "+debt.ConceptsPath+" names none")
		return
	}
	for _, r := range reports {
		state := "draft"
		switch {
		case r.Declared:
			state = "declared new in code, not confirmed: add it to " + debt.ConceptsPath + " to enforce it"
		case r.Confirmed:
			state = "confirmed"
		case r.Owner == "":
			state = "no owner"
		}
		owner := r.Owner
		if owner == "" {
			owner = "-"
		}
		fmt.Fprintf(w, "%s: owner %s (%s), %d implementation(s)\n", r.Role, owner, state, len(r.Impls))
		for _, im := range r.Impls {
			mark := ""
			switch {
			case im.Owner:
				mark = " [owner]"
			case im.Invalid != "":
				mark = " [declaration does not hold: " + im.Invalid + "]"
			case im.Declared != "":
				mark = " [declared: " + im.Declared + "]"
			}
			fmt.Fprintf(w, "  - %s:%d %s, %d lines%s\n", im.File, im.Line, im.What, im.Lines, mark)
		}
		for _, n := range r.Excluded {
			target := n.Target()
			stale := ""
			if !n.Matched {
				stale = " [matches nothing: remove it]"
			}
			fmt.Fprintf(w, "  not %s: %s (%s:%d)%s\n", target, n.Reason, debt.ConceptsPath, n.Line, stale)
		}
	}
}

// newDebtOrphansCmd lists the half-wired implementations; it never fails
// on them.
func newDebtOrphansCmd() *cobra.Command {
	var asJSON, keys bool
	var callers []string
	cmd := &cobra.Command{
		Use:   "orphans",
		Short: "List half-wired code: functions and types nothing calls, routes no client requests, tables nothing reads or writes (report only)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := debtRoot(cmd)
			if err != nil {
				return err
			}
			items, warnings, err := debt.Orphans(cmd.Context(), root, callers)
			if err != nil {
				return err
			}
			printDebtWarnings(cmd.ErrOrStderr(), warnings)
			if asJSON {
				return printJSON(cmd.OutOrStdout(), items)
			}
			if keys {
				printDeclRows(cmd.OutOrStdout(), items)
				return nil
			}
			printDeclarations(cmd.OutOrStdout(), items)
			printOrphans(cmd.OutOrStdout(), items, 0)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&keys, "keys", false, "Print each item as a row of "+debt.FalsePositivesPath+" to declare a false positive")
	cmd.Flags().StringSliceVar(&callers, "callers", nil, "More directories whose code calls this project's routes (another repository)")
	return cmd
}

// printDeclarations prints the declarations that do not hold.
func printDeclarations(w io.Writer, items []debt.Item) {
	for _, it := range items {
		if it.Kind == debt.KindDeclaration {
			fmt.Fprintln(w, "- "+it.String())
		}
	}
}

// printCapabilities groups the capability items by role: each role once,
// with every implementation's place under it.
func printCapabilities(w io.Writer, items []debt.Item) {
	byRole := map[string][]debt.Item{}
	for _, it := range items {
		if it.Kind == debt.KindCapability {
			byRole[it.Members[0]] = append(byRole[it.Members[0]], it)
		}
	}
	if len(byRole) == 0 {
		return
	}
	roles := make([]string, 0, len(byRole))
	for r := range byRole {
		roles = append(roles, r)
	}
	sort.Strings(roles)
	fmt.Fprintln(w, "same role built more than once (`auto debt concepts` for owners):")
	for _, r := range roles {
		fmt.Fprintf(w, "- %s: %d implementation(s)\n", r, len(byRole[r]))
		for _, it := range byRole[r] {
			fmt.Fprintf(w, "  - %s:%d %s\n", it.File, it.Line, strings.TrimPrefix(it.Text, r+": "))
		}
	}
}

// printOrphans counts the orphans by sort and lists up to limit of each
// (zero: all).
func printOrphans(w io.Writer, items []debt.Item, limit int) {
	bySort := map[string][]debt.Item{}
	for _, it := range items {
		if it.Kind == debt.KindOrphan {
			bySort[debt.OrphanSort(it)] = append(bySort[debt.OrphanSort(it)], it)
		}
	}
	if len(bySort) == 0 {
		return
	}
	fmt.Fprintf(w, "half-wired, report only: uncalled code %d, uncalled routes %d, unused tables %d\n",
		len(bySort[debt.OrphanCode]), len(bySort[debt.OrphanRoute]), len(bySort[debt.OrphanTable]))
	for _, s := range []string{debt.OrphanCode, debt.OrphanRoute, debt.OrphanTable} {
		for i, it := range bySort[s] {
			if limit > 0 && i == limit {
				fmt.Fprintf(w, "  ... %d more %s (`auto debt orphans`)\n", len(bySort[s])-limit, s)
				break
			}
			fmt.Fprintf(w, "  - %s:%d %s\n", it.File, it.Line, it.Text)
		}
	}
}

// declareHint tells how to clear new capability and table items: name what
// the new code replaces or extends, or that it is a new role.
func declareHint(items []debt.Item) string {
	var hints []string
	seen := map[string]bool{}
	for _, it := range items {
		h := kindHint(it.Kind)
		switch {
		case it.Kind == debt.KindDeclaration && it.File == debt.FalsePositivesPath:
			h = falsePositiveRowHint
		case it.Kind == debt.KindDuplicate || it.Kind == debt.KindParallel:
			h = falsePositiveHint
		}
		if h != "" && !seen[h] {
			seen[h] = true
			hints = append(hints, h)
		}
	}
	return strings.Join(hints, "\n\n")
}

// kindHint is the fix for one kind that blocks until fixed or declared.
func kindHint(k debt.Kind) string {
	switch k {
	case debt.KindCapability, debt.KindTable, debt.KindDeclaration:
		return "Use the role's owner (`auto debt concepts` names it) instead of building another. If this one must stay, " +
			"say what it is in a comment right above it (for a table, above its CREATE TABLE or RENAME in the new migration; " +
			"never edit an applied one): `autopus:capability <role> replaces=<implementation or table>` (it takes that one's " +
			"place: remove it in the same change or next), `autopus:capability <role> extends=<owner>` (the confirmed owner), " +
			"or `autopus:capability <name> new` for something that is not an existing role (a person confirms it in " +
			debt.ConceptsPath + "). A declaration that does not hold is reported with the valid choices."
	case debt.KindRule:
		return "Route callers through one decision function and exercise each entry point. If contracts must stay separate, " +
			"record the reason in " + debt.FalsePositivesPath + " using `auto debt check --keys`."
	case debt.KindUnsafeWrite:
		return "Write, rename and remove files through the project's safe write helper (named above): it refuses a symbolic " +
			"link on the path and a file git tracks or a person wrote. Where a raw call is right (a temporary directory the code " +
			"just created), say why on the line or the line above: `autopus:allow unsafe-write <reason>`."
	case debt.KindVacuous:
		return "For an external command, check its exit status and fail on every unexpected error before accepting empty output. " +
			"For an absence check, add a positive control in the same package showing the same detector reports a real match. " +
			"A test that must stay as it is says why in a comment on its line or the line above: `autopus:allow vacuous-test <reason>`."
	case debt.KindSkippedTest:
		return "Run each skipped test for real (start the service, migrate the test database, set the variable it asks for) and see it pass. " +
			"One that cannot run here says why inside it or right above it: `autopus:allow skipped-test <reason>`."
	case debt.KindPartialCopy:
		return "Copy the whole value and change what differs (`out := in; out.F = …`), so a field added later is not lost. " +
			"A copy that leaves fields out on purpose says why on the literal or the line above: `autopus:allow partial-copy <reason>`."
	case debt.KindSharedComponent:
		return "Use the project's shared component (named above), so one design change reaches every screen; extend it when it lacks something. " +
			"An import that must stay says why on its line or the line above: `autopus:allow shared-component <reason>`."
	case debt.KindSafeHelper:
		return "Declaring a file a safe write helper exempts every write in it, so it is a person's decision: the declaration " +
			"needs its reason (`autopus:safe-write-helper <why this file may write raw>`), and a person records a new one in the " +
			"baseline with `auto debt baseline` after review. Otherwise remove the declaration and use the existing helper."
	}
	return ""
}

func withHint(h string) string {
	if h == "" {
		return ""
	}
	return "\n\n" + h
}

// debtRoot is the work tree the debt commands measure.
func debtRoot(cmd *cobra.Command) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return worktreeTop(cmd.Context(), cwd), nil
}
