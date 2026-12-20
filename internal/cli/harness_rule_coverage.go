package cli

import (
	"fmt"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/spf13/cobra"
)

func reportRuleCoverage(cmd *cobra.Command, file string, without []string, jsonMode bool) error {
	var evidence harnessfb.RuleEvidence
	if err := readTelemetryEvidence(file, &evidence); err != nil {
		return err
	}
	r, err := harnessfb.CompareRules(evidence, without)
	if err != nil {
		return err
	}
	if jsonMode {
		return printJSON(cmd.OutOrStdout(), r)
	}
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "Simulation only. Detections %d -> %d, lost %q, already missed %q\n", r.Before, r.After, r.Lost, r.Undetected)
	for _, row := range r.Rows {
		fmt.Fprintf(w, "%q %s unique=%q shared=%q false_positives=%q\n", row.Rule, row.Advice, row.Unique, row.Shared, row.FalsePositives)
	}
	return nil
}
