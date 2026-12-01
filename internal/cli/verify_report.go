package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// textReport is a report-only check's result.
type textReport interface{ Text() string }

// reportFlags are the flags every report-only verify check takes.
type reportFlags struct {
	asJSON bool
	base   string
	budget time.Duration
}

func (f *reportFlags) register(cmd *cobra.Command, budget time.Duration) {
	cmd.Flags().BoolVar(&f.asJSON, "json", false, "Print the report as JSON")
	cmd.Flags().StringVar(&f.base, "base", "HEAD", "Commit the change is measured against")
	cmd.Flags().DurationVar(&f.budget, "budget", budget, "Time for the whole check")
}

// runReportCheck finds the work tree's root, runs check on it and prints the
// report as text or JSON. A finding never fails the command: these checks
// report and the person or the reviewer judges.
func runReportCheck(cmd *cobra.Command, f *reportFlags, check func(ctx context.Context, root string) textReport) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, _, ok := verifygate.ChangedFiles(cmd.Context(), dir)
	if !ok {
		return fmt.Errorf("%s: %s is not inside a git work tree", cmd.CommandPath(), dir)
	}
	r := check(cmd.Context(), root)
	if f.asJSON {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), r.Text())
	return err
}
