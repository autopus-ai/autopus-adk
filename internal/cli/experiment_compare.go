package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/experiment"
	"github.com/insajin/autopus-adk/pkg/harneval/intake"
)

func newExperimentCompareCmd() *cobra.Command {
	var s experiment.Comparison
	var file, direction string
	var timeout time.Duration
	cmd := &cobra.Command{Use: "compare", Short: "Compare isolated Git revisions with a fixed driver, oracle and quantitative goal",
		Long: "Execute a trusted driver in fresh Git snapshots. A trial never counts as a final implementation. The JSON report is advisory and never applies changes or promotes a candidate. Only use trusted revisions and a trusted local executable. A temporary checkout is not a sandbox.",
		Args: cobra.NoArgs, SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if timeout <= 0 {
				return errors.New("timeout must be positive")
			}
			switch direction {
			case "minimize":
				s.Direction = experiment.Minimize
			case "maximize":
				s.Direction = experiment.Maximize
			default:
				return errors.New("direction must be minimize or maximize")
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			s.Root = worktreeTop(ctx, cwd)
			if err := loadTrialCases(file, &s); err != nil {
				return err
			}
			report, runErr := experiment.CompareTrials(ctx, s)
			if len(report.Results) > 0 {
				if err := printJSON(cmd.OutOrStdout(), report); err != nil {
					return err
				}
			}
			if runErr != nil {
				return runErr
			}
			if s.Final != "" && !report.Results[len(report.Results)-1].Qualified {
				return errors.New("final implementation failed validation")
			}
			return nil
		}}
	f := cmd.Flags()
	f.StringVar(&s.Base, "base", "HEAD", "Baseline Git revision")
	f.StringArrayVar(&s.Trials, "trial", nil, "Exploratory revision (repeatable)")
	f.StringVar(&s.Final, "final", "", "Independent final revision based on the baseline")
	f.StringVar(&s.Driver, "driver", "", "Trusted executable path, one result per input in order")
	f.StringVar(&s.CandidateID, "candidate", "", "Optional open GTC ID whose original expected and actual must match")
	f.StringVar(&file, "cases", "", "JSON array of id, kind, input and expected strings")
	f.StringVar(&s.Metric, "metric", "", "Benchmark name")
	f.StringVar(&s.Unit, "unit", "", "Metric unit, checked on every benchmark result")
	f.Float64Var(&s.Target, "target", 0, "Absolute goal in the chosen unit")
	f.StringVar(&direction, "direction", "minimize", "minimize or maximize")
	f.IntVar(&s.Runs, "runs", 3, "Samples per revision (median of per-run benchmark totals)")
	f.DurationVar(&timeout, "timeout", 5*time.Minute, "Overall execution budget")
	for _, name := range []string{"trial", "driver", "cases", "target", "unit", "metric"} {
		_ = cmd.MarkFlagRequired(name)
	}
	return cmd
}

func loadTrialCases(file string, s *experiment.Comparison) error {
	var cases []struct {
		ID, Kind        string
		Input, Expected *string
	}
	if err := readTelemetryEvidence(file, &cases); err != nil {
		return err
	}
	for i, c := range cases {
		if c.Input == nil || c.Expected == nil {
			return fmt.Errorf("case %d requires input and expected", i+1)
		}
		s.Cases = append(s.Cases, experiment.TrialCase{ID: c.ID, Kind: c.Kind, Input: *c.Input, Expected: *c.Expected})
	}
	if s.CandidateID != "" {
		candidate, err := intake.ReadCandidate(s.Root, s.CandidateID)
		if err != nil {
			return err
		}
		s.OriginalActual = candidate.Actual
		for _, c := range s.Cases {
			if c.Kind == "original" && c.Expected != candidate.Expected {
				return errors.New("original expected value differs from candidate")
			}
		}
	}
	return nil
}
