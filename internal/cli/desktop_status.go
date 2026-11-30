package cli

import (
	"github.com/spf13/cobra"
)

func newDesktopStatusCmd() *cobra.Command {
	return newRuntimeHelperStatusCmd(
		"Show desktop runtime readiness",
		"Desktop-owned runtime readiness surface. Use `--json` for the canonical machine-readable contract. For installed desktop operation, prefer the desktop app status action or `autopus-desktop-runtime desktop status`; this ADK path is retained as a migration shim for compatibility and harness verification.",
		"desktop",
	)
}

// newRuntimeHelperStatusCmd builds a `status` command that delegates to
// `autopus-desktop-runtime <group> status`, forwarding the JSON/format flags.
func newRuntimeHelperStatusCmd(short, long, group string) *cobra.Command {
	var jsonOutput bool
	var format string

	cmd := &cobra.Command{
		Use:   "status",
		Short: short,
		Long:  long,
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonMode, err := resolveJSONMode(jsonOutput, format)
			if err != nil {
				return err
			}
			helperArgs := []string{group, "status"}
			helperArgs = appendBoolFlag(helperArgs, "json", jsonMode)
			helperArgs = appendStringFlag(helperArgs, "format", format, cmd.Flags().Changed("format"))
			if jsonMode {
				return delegateRuntimeHelperJSON(cmd, helperArgs)
			}
			return delegateRuntimeHelperStream(cmd, helperArgs)
		},
	}

	addJSONFlags(cmd, &jsonOutput, &format)
	return cmd
}
