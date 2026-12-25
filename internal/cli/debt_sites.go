package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/debt"
)

// printOwnerSites lists who does what the confirmed roles reserve for
// their owners. A site outside an owner is an error, as in `auto debt check`.
func printOwnerSites(cmd *cobra.Command, root string, asJSON bool) error {
	sites, err := debt.OwnerSites(cmd.Context(), root)
	if err != nil {
		return err
	}
	outside := 0
	for _, s := range sites {
		if !s.Inside {
			outside++
		}
	}
	out := cmd.OutOrStdout()
	if asJSON {
		if err := printJSON(out, sites); err != nil {
			return err
		}
	} else {
		if len(sites) == 0 {
			fmt.Fprintln(out, "no site: no confirmed role in "+debt.ConceptsPath+" reserves a context key, writer, state or column that the code uses")
		}
		role := ""
		for _, s := range sites {
			if s.Role != role {
				role = s.Role
				fmt.Fprintf(out, "%s: owner %s\n", s.Role, s.Owner)
			}
			mark := "[owner]"
			if !s.Inside {
				mark = "[outside the owner]"
			}
			fmt.Fprintf(out, "  - %s:%d %s %s\n", s.File, s.Line, s.What, mark)
		}
	}
	if outside > 0 {
		return fmt.Errorf("%d site(s) outside their owner", outside)
	}
	return nil
}
