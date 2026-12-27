package cli

import (
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/qa/desktopobserve"
	qarun "github.com/insajin/autopus-adk/pkg/qa/run"
)

func newQARunCmd() *cobra.Command {
	var opts qaRunOptions
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Execute project QA journeys and write QAMESH evidence",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQARun(cmd, opts)
		},
	}
	cmd.Flags().StringVar(&opts.ProjectDir, "project-dir", ".", "Project directory")
	cmd.Flags().StringVar(&opts.Profile, "profile", "standalone", "QA profile")
	cmd.Flags().StringVar(&opts.Lane, "lane", "fast", "QA lane")
	cmd.Flags().StringVar(&opts.JourneyID, "journey", "", "Journey id filter")
	cmd.Flags().StringVar(&opts.AdapterID, "adapter", "", "Adapter id filter")
	cmd.Flags().StringVar(&opts.Output, "output", "", "Run output root")
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Plan without executing adapters")
	cmd.Flags().BoolVar(&opts.ManagedDevice, "managed-device", false, "Opt into managed device boot/install for the mobile-scripted lane")
	cmd.Flags().StringArrayVar(&opts.RuntimeProviders, "runtime-provider", nil, "Desktop observation runtime provider (local or orca; exactly one)")
	cmd.Flags().StringVar(&opts.FeedbackTo, "feedback-to", "", "Feedback target")
	addJSONFlags(cmd, &opts.JSONOut, &opts.Format)
	return cmd
}

type qaRunOptions struct {
	ProjectDir       string
	Profile          string
	Lane             string
	JourneyID        string
	AdapterID        string
	Output           string
	DryRun           bool
	ManagedDevice    bool
	RuntimeProviders []string
	FeedbackTo       string
	JSONOut          bool
	Format           string
}

func runQARun(cmd *cobra.Command, opts qaRunOptions) error {
	jsonMode, runtimeProvider, err := resolveQACommandMode(cmd, opts.JSONOut, opts.Format, opts.RuntimeProviders,
		func() bool { return runRequiresQARuntimeProvider(opts) })
	if err != nil {
		return err
	}
	if err := rejectOptionalQAOutput(opts.Output); err != nil {
		return err
	}
	root, err := filepath.Abs(opts.ProjectDir)
	if err != nil {
		return err
	}
	var before string
	if !opts.DryRun {
		before, _ = proofScope(cmd.Context(), root)
	}
	result, err := qarun.Execute(qarunExecuteOptions(opts, runtimeProvider))
	if receiptErr := recordJourneys(cmd.Context(), root, before, result); err == nil {
		err = receiptErr
	}
	return reportQARunResult(cmd, result, err, jsonMode, "qa_run_failed", result.Lane, opts.ProjectDir)
}

// qarunExecuteOptions maps the qa run/explore flags onto qarun.Options.
func qarunExecuteOptions(opts qaRunOptions, runtimeProvider desktopobserve.RuntimeProvider) qarun.Options {
	return qarun.Options{
		ProjectDir:      opts.ProjectDir,
		Profile:         opts.Profile,
		Lane:            opts.Lane,
		JourneyID:       opts.JourneyID,
		AdapterID:       opts.AdapterID,
		Output:          opts.Output,
		DryRun:          opts.DryRun,
		ManagedDevice:   opts.ManagedDevice,
		RuntimeProvider: runtimeProvider,
		FeedbackTo:      opts.FeedbackTo,
	}
}

// reportQARunResult writes a qa run/explore outcome as JSON or as the text
// summary; summaryLane is the lane shown in the text summary.
func reportQARunResult(cmd *cobra.Command, result qarun.Result, err error, jsonMode bool, failureCode, summaryLane, projectDir string) error {
	if err != nil {
		if jsonMode {
			return writeJSONResultAndExit(cmd, jsonStatusError, err, failureCode, result, nil, nil)
		}
		writeQARunSummary(cmd, result.Status, result.RunIndexPath, summaryLane, projectDir)
		return err
	}
	status := jsonStatusOK
	if result.Status == "warning" {
		status = jsonStatusWarn
	}
	if jsonMode {
		return writeJSONResult(cmd, status, result, nil, nil)
	}
	writeQARunSummary(cmd, result.Status, result.RunIndexPath, summaryLane, projectDir)
	return nil
}
