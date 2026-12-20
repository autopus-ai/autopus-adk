package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/insajin/autopus-adk/pkg/experiment"
	"github.com/spf13/cobra"
)

func newTelemetryModelsCmd() *cobra.Command {
	var input, format string
	var asJSON bool
	cmd := &cobra.Command{
		Use: "models", Short: "Compare recorded task quality and spend across models and alternatives",
		Long:    "Compare the declared arm × model matrix per task against one baseline. Scores use a common 0–100 oracle. Elapsed milliseconds cover all ordered attempts. Only complete, accepted trials under matching conditions receive deltas and efficiency ratios. This command reads evidence without invoking models or promoting a result.",
		Example: "  auto telemetry models --input docs/examples/model-comparison.json --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if input == "" {
				return errors.New("--input is required")
			}
			jsonMode, err := resolveJSONMode(asJSON, format)
			if err != nil {
				return err
			}
			var evidence experiment.ModelEvidence
			if err := readTelemetryEvidence(input, &evidence); err != nil {
				return fmt.Errorf("model comparison: %w", err)
			}
			report, err := experiment.CompareModels(evidence)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if jsonMode {
				return json.NewEncoder(w).Encode(report)
			}
			if _, err := fmt.Fprintf(w, "Recorded trials, baseline arm=%s model=%s complete=%t. Deltas are observation minus baseline.\n", report.Baseline.Arm, report.Baseline.Model, report.Complete); err != nil {
				return err
			}
			for _, r := range report.Rows {
				match := "unknown"
				if r.ConditionsMatch != nil {
					match = fmt.Sprint(*r.ConditionsMatch)
				}
				if _, err := fmt.Fprintf(w, "%s arm=%s model=%s status=%s conditions_match=%s quality=%s elapsed_ms=%s actual_cost_usd=%s actual_tokens=%s quality_per_second=%s quality_per_usd=%s quality_per_1000_tokens=%s\n", r.TaskID, r.Arm, r.Model, r.Status, match, modelNumber(r.Quality), harnessNumber(r.ElapsedMS), modelNumber(r.ActualCostUSD), harnessNumber(r.ActualTokens), modelNumber(r.PerSecond), modelNumber(r.PerUSD), modelNumber(r.PerThousandTokens)); err != nil {
					return err
				}
				if d := r.Delta; d != nil {
					_, err = fmt.Fprintf(w, "  delta quality=%s elapsed_ms=%s actual_cost_usd=%s actual_tokens=%s\n", modelNumber(d.Quality), harnessNumber(d.ElapsedMS), modelNumber(d.ActualCostUSD), harnessNumber(d.ActualTokens))
				} else {
					_, err = fmt.Fprintf(w, "  excluded=%s\n", strings.Join(r.Excluded, ","))
				}
				if err != nil {
					return err
				}
			}
			return nil
		}}
	cmd.Flags().StringVar(&input, "input", "", "Version 1 model comparison JSON, max 4 MiB")
	addJSONFlags(cmd, &asJSON, &format)
	return cmd
}

func modelNumber(n *float64) string {
	if n == nil {
		return "unknown"
	}
	return fmt.Sprintf("%.8g", *n)
}
