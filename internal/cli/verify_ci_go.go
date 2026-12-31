package cli

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/verifyci"
)

func newVerifyCIGoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ci-go [./package ...]",
		Short: "Run whole Go packages and emit a GitHub Actions receipt",
		Long: `Run go test -json -count=1 from a clean GitHub Actions checkout at the Go module root.
The default pattern covers all packages (./...). Only complete packages without
skipped tests are listed. Test output goes to stderr. Redirect the JSON receipt outside the checkout
and upload receipt.json as autopus-stop-go-${GITHUB_RUN_ID}-${GITHUB_RUN_ATTEMPT}.`,
		Example: `  auto verify ci-go ./pkg/... > "$RUNNER_TEMP/receipt.json"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			receipt, err := verifyci.Produce(cmd.Context(), ".", args, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(receipt)
		},
	}
}
