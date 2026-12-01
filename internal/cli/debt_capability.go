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
	var draft, asJSON bool
	cmd := &cobra.Command{
		Use:   "concepts",
		Short: "List the roles (" + debt.ConceptsPath + "), their owners and implementations; --draft proposes owners",
		Long: "Validates " + debt.ConceptsPath + " (exactly one owner per role; exit 1 otherwise) and lists every role the " +
			"registry names or the code implements. --draft writes the registry with each unconfirmed role that has two " +
			"or more implementations: the largest as owner, the rest as candidates, marked draft: true. A role is enforced " +
			"only after a person checks its owner and deletes draft: true. The confirmed owners are written to the session " +
			"rule " + strings.Join(debt.RuleFiles, " and ") + " (generated files a person may replace).",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := debtRoot(cmd)
			if err != nil {
				return err
			}
			reports, reg, err := debt.Roles(cmd.Context(), root)
			if err != nil {
				return err
			}
			if draft {
				next := debt.Draft(reports, reg)
				if err := debt.WriteConcepts(root, next); err != nil {
					return err
				}
				drafted := 0
				for _, r := range next.Roles {
					if r.Draft {
						drafted++
					}
				}
				fmt.Fprintf(cmd.OutOrStdout(), "wrote %s: %d role(s), %d draft; check each draft owner and delete `draft: true` to enforce it\n",
					debt.ConceptsPath, len(next.Roles), drafted)
				if reports, _, err = debt.Roles(cmd.Context(), root); err != nil {
					return err
				}
			}
			_ = debt.SyncRule(root, reports)
			if asJSON {
				return printJSON(cmd.OutOrStdout(), reports)
			}
			printRoles(cmd.OutOrStdout(), reports)
			return nil
		},
	}
	cmd.Flags().BoolVar(&draft, "draft", false, "Write a draft registry from what the code implements")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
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
			state = "declared new in code"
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
			case im.Declared != "":
				mark = " [declared: " + im.Declared + "]"
			}
			fmt.Fprintf(w, "  - %s:%d %s, %d lines%s\n", im.File, im.Line, im.What, im.Lines, mark)
		}
	}
}

// newDebtOrphansCmd lists the half-wired implementations; it never fails
// on them.
func newDebtOrphansCmd() *cobra.Command {
	var asJSON bool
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
			items, err := debt.Orphans(cmd.Context(), root, callers)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), items)
			}
			printOrphans(cmd.OutOrStdout(), items, 0)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().StringSliceVar(&callers, "callers", nil, "More directories whose code calls this project's routes (another repository)")
	return cmd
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
	for _, it := range items {
		if it.Kind == debt.KindCapability || it.Kind == debt.KindTable {
			return "A new implementation of a role, or a new table, must say what it is: add a comment at it, " +
				"`autopus:capability <role> replaces=<path or table>` (it takes the old one's place; delete that next), " +
				"`autopus:capability <role> extends=<owner>`, or `autopus:capability <name> new` (a new role, with this as its owner). " +
				"Better: use the role's owner (see `auto debt concepts`) instead of building another."
		}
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
