package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
)

func newQAScenarioAutomateCmd() *cobra.Command {
	var root, name, mapping string
	var apply bool
	cmd := &cobra.Command{
		Use:   "automate",
		Short: "Map manual cases to executable checks or active GUI scenarios",
		Long: `Preview a YAML mapping from manual case IDs to reviewed automation. Example:

  checkout: {type: gui, scenario: cart-payment}
  status: {type: exec, exec: {argv: [./app, status], expect: {stdout_contains: [ready]}}}

Use --source hunt-<id>.yaml for confirmed regressions in qa/regressions.
Only --apply activates the reviewed mapping in qa/automation.
Review commands and fixtures first: exec cases run with project privileges on future Stop hooks.
Run auto qa exec --all for exec and auto qa scenario compile followed by the journey lane for GUI.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if name == "" || mapping == "" {
				return fmt.Errorf("--source and --map are required")
			}
			data, err := os.ReadFile(mapping)
			if err != nil {
				return err
			}
			doc, rel, err := testscenario.Automate(root, name, data, apply)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for _, c := range doc.Cases {
				target := c.Automation.Type
				if c.Automation.Scenario != "" {
					target += " " + c.Automation.Scenario
				}
				fmt.Fprintf(out, "%s %s -> %s\n", doc.Spec, c.ID, target)
			}
			if apply {
				fmt.Fprintf(out, "Activated %s\n", rel)
			} else {
				fmt.Fprintf(out, "Preview %s (use --apply after review)\n", rel)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&root, "project-dir", ".", "Project directory")
	cmd.Flags().StringVar(&name, "source", "", "Active test-scenarios filename, including .yaml")
	cmd.Flags().StringVar(&mapping, "map", "", "YAML mapping from case IDs to exec or GUI automation")
	cmd.Flags().BoolVar(&apply, "apply", false, "Activate the reviewed mapping without replacing the original file")
	return cmd
}
