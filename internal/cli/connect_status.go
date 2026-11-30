package cli

import (
	"github.com/spf13/cobra"
)

func newConnectStatusCmd() *cobra.Command {
	return newRuntimeHelperStatusCmd(
		"Show connect readiness and remaining manual steps",
		"Migration compatibility wrapper for the desktop-owned connect status surface. For installed desktop operation, use the desktop app status action or `autopus-desktop-runtime connect status`.",
		"connect",
	)
}
