package cli

import (
	"github.com/spf13/cobra"

	qarun "github.com/insajin/autopus-adk/pkg/qa/run"
)

func newQAExploreCmd() *cobra.Command {
	var opts qaRunOptions
	opts.Lane = "gui-explore"
	cmd := &cobra.Command{
		Use:   "explore",
		Short: "Execute explicit GUI exploration journeys and write QAMESH evidence",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQAExplore(cmd, opts)
		},
	}
	cmd.Flags().StringVar(&opts.ProjectDir, "project-dir", ".", "Project directory")
	cmd.Flags().StringVar(&opts.Profile, "profile", "local", "QA profile")
	cmd.Flags().StringVar(&opts.Lane, "lane", "gui-explore", "QA lane")
	cmd.Flags().StringVar(&opts.JourneyID, "journey", "", "Journey id filter")
	cmd.Flags().StringVar(&opts.Output, "output", "", "Run output root")
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Plan without executing adapters")
	cmd.Flags().StringVar(&opts.FeedbackTo, "feedback-to", "", "Feedback target")
	addJSONFlags(cmd, &opts.JSONOut, &opts.Format)
	return cmd
}

func runQAExplore(cmd *cobra.Command, opts qaRunOptions) error {
	jsonMode, err := resolveJSONMode(opts.JSONOut, opts.Format)
	if err != nil {
		return err
	}
	if err := rejectOptionalQAOutput(opts.Output); err != nil {
		return err
	}
	// Explore always drives the gui-explore adapter on an unmanaged device
	// with no desktop runtime provider.
	opts.AdapterID, opts.ManagedDevice = "gui-explore", false
	result, err := qarun.Execute(qarunExecuteOptions(opts, ""))
	return reportQARunResult(cmd, result, err, jsonMode, "qa_explore_failed", "", opts.ProjectDir)
}
