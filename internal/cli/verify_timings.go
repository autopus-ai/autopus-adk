package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifyci"
	"github.com/spf13/cobra"
)

func newVerifyTimingsCmd() *cobra.Command {
	var file, root string
	var asJSON, measure bool
	var budget time.Duration
	cmd := &cobra.Command{
		Use: "timings", Short: "Rank test durations and repeated setup in a go test -json log",
		Long: `Read one complete go test -json stream from --test-log or stdin. Tests are
ranked by elapsed seconds. Parent and parallel durations can overlap.
Record actual setup with t.Attr("autopus.setup", "seed "+time.Since(start).String()).
Untimed calls in local test sources are review candidates only. Pass
--source-root "" to disable source matching. By default no command is run.
--measure-setup runs selected Go tests from the current, trusted checkout
using temporary go test overlays. It can execute project setup and side effects.
The original test durations remain separate from measured replay costs.`,
		Args: cobra.NoArgs, SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if measure && (root == "" || budget <= 0) {
				return errors.New("--measure-setup needs a source root and positive budget")
			}
			var reader io.Reader = cmd.InOrStdin()
			if file != "-" {
				f, err := os.Open(file)
				if err != nil {
					return fmt.Errorf("cannot read go test -json log: %w", err)
				}
				defer f.Close()
				reader = f
			}
			result, err := verifyci.ReadTimings(reader)
			if err != nil {
				return err
			}
			if root != "" {
				result.FindSetup(root)
			}
			if measure {
				ctx, cancel := context.WithTimeout(cmd.Context(), budget)
				defer cancel()
				if err := result.MeasureSetup(ctx, root); err != nil {
					return err
				}
			}
			w := cmd.OutOrStdout()
			if asJSON {
				return json.NewEncoder(w).Encode(result)
			}
			fmt.Fprintln(w, "Test durations, slowest first (seconds; parent and parallel rows may overlap)")
			for _, row := range result.Tests {
				fmt.Fprintf(w, "%9.3f  %-4s  %s.%s\n", row.Seconds, row.Status, terminalSafe(row.Package), terminalSafe(row.Test))
			}
			for _, row := range result.Setup {
				fmt.Fprintf(w, "%s setup %s.%s: %.6fs across %d calls in %s\n", row.Evidence, terminalSafe(row.Package), row.Name, row.Seconds, row.Calls, terminalSafe(strings.Join(row.Tests, ", ")))
			}
			for _, row := range result.Candidates {
				fmt.Fprintf(w, "unmeasured setup candidate %s.%s: %s\n", terminalSafe(row.Package), row.Name, terminalSafe(strings.Join(row.Tests, ", ")))
			}
			if len(result.Setup) == 0 {
				fmt.Fprintln(w, "No repeated measured setup. Add autopus.setup attributes or use --measure-setup on a trusted checkout.")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&file, "test-log", "-", "go test -json file, or - for stdin")
	cmd.Flags().StringVar(&root, "source-root", ".", "Go module root for unmeasured setup candidates")
	cmd.Flags().BoolVar(&measure, "measure-setup", false, "Rerun the identified test cases with temporary Go setup timers")
	cmd.Flags().DurationVar(&budget, "budget", 5*time.Minute, "Overall time for optional setup replays")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}
