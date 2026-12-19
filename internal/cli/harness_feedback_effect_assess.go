package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

func newHarnessAssessCmd() *cobra.Command {
	var session, verdict, evidence string
	cmd := &cobra.Command{
		Use:   "assess HL-NNN",
		Short: "Record a person's judgment of an approved rule's signal in one session",
		Long: "Check the session and record whether the rule identified a real problem (confirmed) " +
			"or a false alarm (false-positive). Use a full session ID from harness report --json. " +
			"Only assess a session when one verdict covers its whole signal. Repeating the command " +
			"corrects the verdict. No rule is approved, changed or retired.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := harnessRoot(cmd.Context())
			if err != nil {
				return err
			}
			if err := harnessfb.Assess(root, args[0], session, verdict, evidence, harnessNow()); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s · %s · %s\n", args[0], controlFree(session), verdict)
			return nil
		},
	}
	cmd.Flags().StringVar(&session, "session", "", "Full ID of a session showing the pattern after approval")
	cmd.Flags().StringVar(&verdict, "verdict", "", "confirmed or false-positive")
	cmd.Flags().StringVar(&evidence, "evidence", "", "What you verified and why this verdict applies")
	return cmd
}
