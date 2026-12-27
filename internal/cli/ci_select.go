package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/ciselect"
)

func readSelectionManifest(file string) (ciselect.SelectionIndex, error) {
	f, err := os.Open(file)
	if err != nil {
		return ciselect.SelectionIndex{}, err
	}
	defer f.Close()
	return ciselect.Decode(f)
}

func newCISelectCmd() *cobra.Command {
	var base, dir, index, results, runner string
	var jsonOut bool
	var timeout time.Duration
	cmd := &cobra.Command{
		Use: "select", Short: "Predict affected tests and check for failures missed by the prediction",
		Long: "Shadow only. The full suite remains required. An unavailable, stale or incomplete index requests the full suite. " +
			"Use record to import per-test observations. --results compares a full-run manifest offline. " +
			"--runner invokes an explicitly trusted executable on a clean checkout, first for the selection (if known) and always for the full suite. " +
			"It reads a JSON request on stdin and returns a result manifest on stdout. Never supply a runner from untrusted code. " +
			"A failed test, missed failure or inconclusive comparison exits nonzero.",
		Args: cobra.NoArgs, SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repos, err := (&impactOptions{dir: dir}).repositories(cmd.Context())
			if err != nil {
				return err
			}
			root := repos[0].AbsPath
			var m ciselect.SelectionIndex
			if index != "" {
				m, err = readSelectionManifest(index)
				if err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), "ci select: index unavailable, full suite required:", terminalSafe(err.Error()))
					m = ciselect.SelectionIndex{}
				}
			}
			report, err := ciselect.Plan(cmd.Context(), root, base, m)
			if err != nil {
				return err
			}
			if runner != "" {
				if err := report.Execute(cmd.Context(), root, runner, timeout); err != nil {
					return err
				}
			} else if results != "" {
				full, err := readSelectionManifest(results)
				if err != nil {
					return err
				}
				report.Compare(cmd.Context(), root, full)
			}
			if jsonOut {
				if err := json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
					return err
				}
			} else {
				printCISelection(cmd, report)
			}
			if report.Verdict != "shadow" && report.Verdict != "pass" {
				return fmt.Errorf("ci select: %s", report.Verdict)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&dir, "dir", ".", "Git checkout")
	f.StringVar(&base, "base", "HEAD", "Commit against which to compare changes")
	f.StringVar(&index, "index", "", "Baseline JSON from ci select record")
	f.StringVar(&results, "results", "", "Full-suite JSON manifest of the current commit")
	f.StringVar(&runner, "runner", "", "Absolute path of an explicitly trusted JSON test adapter")
	f.DurationVar(&timeout, "timeout", 15*time.Minute, "Time limit per adapter invocation")
	f.BoolVar(&jsonOut, "json", false, "Emit a JSON report")
	cmd.MarkFlagsMutuallyExclusive("runner", "results")
	cmd.AddCommand(newCISelectRecordCmd())
	return cmd
}

func printCISelection(cmd *cobra.Command, r ciselect.Report) {
	line := func(format string, args ...any) {
		fmt.Fprintln(cmd.OutOrStdout(), terminalSafe(fmt.Sprintf(format, args...)))
	}
	line("ci select: %s (shadow only, full suite required) base %s, head %s", r.Verdict, r.Base, r.Commit)
	if r.SelectAll {
		line("Run all tests: %s", r.Fallback)
	} else {
		for _, id := range r.Selected {
			line("  selected %s: %s", id, strings.Join(r.Reasons[id], ", "))
		}
		for _, id := range r.Excluded {
			line("  excluded from prediction: %s", id)
		}
	}
	for i, run := range []*ciselect.SuiteRun{r.Selection, r.Full} {
		if run == nil {
			continue
		}
		elapsed := "unknown"
		if run.DurationMS != nil {
			elapsed = fmt.Sprintf("%dms", *run.DurationMS)
		}
		line("%s: duration %s, exit %d %s", []string{"selection", "full"}[i], elapsed, run.Exit, run.Problem)
		for _, test := range run.Tests {
			line("  %s %s", test.Status, test.ID)
		}
	}
	if r.Missed != nil {
		line("missed failures: %d %s", len(r.Missed), strings.Join(r.Missed, ", "))
	}
}

func newCISelectRecordCmd() *cobra.Command {
	var file, dir string
	var profiles []string
	cmd := &cobra.Command{
		Use: "record --observations FILE", Short: "Validate a clean baseline and emit its per-test dependency index as JSON",
		Long: "Supply a JSON object containing commit (full HEAD SHA), complete: true, optional shared paths and tests. " +
			"Every test needs a unique id, file and status (pass, fail, skip). inputs are observed project paths. " +
			"Set mandatory or discovery for always-run tests. --go-cover testID=path adds executed files from an isolated Go coverage profile.",
		Args: cobra.NoArgs, SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			repos, err := (&impactOptions{dir: dir}).repositories(cmd.Context())
			if err != nil {
				return err
			}
			m, err := readSelectionManifest(file)
			if err != nil {
				return err
			}
			if err := ciselect.Record(cmd.Context(), repos[0].AbsPath, &m, profiles); err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(m)
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "Git checkout")
	cmd.Flags().StringVar(&file, "observations", "", "Completed suite with per-test observations (JSON)")
	cmd.Flags().StringArrayVar(&profiles, "go-cover", nil, "Test ID=isolated Go coverage profile, repeatable")
	_ = cmd.MarkFlagRequired("observations")
	return cmd
}
