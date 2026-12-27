package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	qarelease "github.com/insajin/autopus-adk/pkg/qa/release"
)

func newQAReleaseCmd() *cobra.Command {
	var opts qaReleaseOptions
	cmd := &cobra.Command{
		Use:   "release",
		Short: "Plan or execute QAMESH release gate lanes",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQARelease(cmd, opts)
		},
	}
	cmd.Flags().StringVar(&opts.ProjectDir, "project-dir", ".", "Project directory")
	cmd.Flags().StringArrayVar(&opts.RequiredJourneys, "require-journey", nil, "Require a lane/journey-id even if its pack is missing (repeatable)")
	cmd.Flags().StringVar(&opts.Profile, "profile", "prelaunch", "Release profile")
	cmd.Flags().StringVar(&opts.Output, "output", "", "Release output root")
	cmd.Flags().StringVar(&opts.RunOutputRoot, "run-output", "", "QAMESH run output root")
	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Plan without executing lanes")
	cmd.Flags().BoolVar(&opts.Roadmap, "roadmap", false, "Print release QA roadmap")
	cmd.Flags().StringArrayVar(&opts.RuntimeProviders, "runtime-provider", nil, "Desktop observation runtime provider (local or orca; exactly one)")
	addJSONFlags(cmd, &opts.JSONOut, &opts.Format)
	return cmd
}

type qaReleaseOptions struct {
	RequiredJourneys []string
	ProjectDir       string
	Profile          string
	Output           string
	RunOutputRoot    string
	DryRun           bool
	Roadmap          bool
	RuntimeProviders []string
	JSONOut          bool
	Format           string
}

// @AX:NOTE [AUTO] @AX:SPEC: SPEC-QAMESH-004: CLI release command is the user-facing release gate orchestration boundary.
func runQARelease(cmd *cobra.Command, opts qaReleaseOptions) error {
	jsonMode, runtimeProvider, err := resolveQACommandMode(cmd, opts.JSONOut, opts.Format, opts.RuntimeProviders,
		func() bool {
			return !opts.Roadmap && projectRequiresQARuntimeProvider(opts.ProjectDir)
		})
	if err != nil {
		return err
	}
	if err := rejectOptionalQAOutput(opts.Output); err != nil {
		return err
	}
	command := releaseCommandString(opts, jsonMode)
	if opts.Roadmap {
		payload := qarelease.RoadmapAt(time.Now().UTC().Format(time.RFC3339Nano))
		if jsonMode {
			return writeJSONResult(cmd, jsonStatusOK, payload, nil, nil)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%s lanes=%d\n", payload.SchemaVersion, len(payload.Lanes))
		return nil
	}
	if err := qarelease.ValidateProfile(opts.Profile); err != nil {
		return qaReleaseJSONError(cmd, jsonMode, err, "qa_release_invalid_profile", map[string]any{"profile": opts.Profile})
	}
	releaseOpts := qarelease.Options{
		RequiredJourneys: opts.RequiredJourneys,
		ProjectDir:       opts.ProjectDir,
		Profile:          opts.Profile,
		Output:           opts.Output,
		RunOutputRoot:    opts.RunOutputRoot,
		Command:          command,
		DryRun:           opts.DryRun,
		RuntimeProvider:  runtimeProvider,
	}
	if opts.DryRun {
		plan, err := qarelease.BuildPlan(releaseOpts)
		if err != nil {
			return qaReleaseJSONError(cmd, jsonMode, err, "qa_release_plan_failed", plan)
		}
		if jsonMode {
			return writeJSONResult(cmd, jsonStatusOK, plan, nil, nil)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%s profile=%s lanes=%d required=%s\n", plan.SchemaVersion, plan.Profile, len(plan.SelectedLanes), strings.Join(plan.RequiredJourneys, ","))
		return nil
	}
	payload, err := executeQARelease(cmd, releaseOpts)
	if !jsonMode && payload.Verification != "" {
		writeReleaseVerification(cmd, payload.Index)
	}
	if err != nil {
		code := "qa_release_failed"
		if errors.Is(err, qarelease.ErrReleaseBlocked) {
			code = "qa_release_blocked"
		}
		return qaReleaseJSONError(cmd, jsonMode, err, code, payload)
	}
	status := jsonStatusOK
	if payload.Status == qarelease.GateStatusWarn {
		status = jsonStatusWarn
	}
	if jsonMode {
		return writeJSONResult(cmd, status, payload, nil, nil)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", payload.Status, payload.ReleaseIndexPath)
	return nil
}

func qaReleaseJSONError(cmd *cobra.Command, jsonMode bool, err error, code string, data any) error {
	if jsonMode {
		return writeJSONResultAndExit(cmd, jsonStatusError, err, code, data, nil, nil)
	}
	return err
}

func releaseCommandString(opts qaReleaseOptions, jsonMode bool) string {
	parts := []string{"auto", "qa", "release"}
	if opts.Profile != "" {
		parts = append(parts, "--profile", opts.Profile)
	}
	for _, ref := range opts.RequiredJourneys {
		parts = append(parts, "--require-journey", ref)
	}
	if opts.DryRun {
		parts = append(parts, "--dry-run")
	}
	if opts.Roadmap {
		parts = append(parts, "--roadmap")
	}
	if len(opts.RuntimeProviders) == 1 {
		parts = append(parts, "--runtime-provider", opts.RuntimeProviders[0])
	}
	if jsonMode {
		parts = append(parts, "--format", "json")
	}
	return strings.Join(parts, " ")
}

// Both execution entry points check the current full exec inventory after the
// journeys. Planning must not require evidence or start any commands.
func executeQARelease(cmd *cobra.Command, opts qarelease.Options) (qarelease.ExecutionPayload, error) {
	opts.CheckExec = func() (string, error) { return verifyQAExecProof(cmd.Context(), opts.ProjectDir) }
	return qarelease.Execute(opts)
}

func writeReleaseVerification(cmd *cobra.Command, index qarelease.Index) {
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "verification=%s exec=%s\n", index.Verification, index.ExecVerification)
	for _, row := range index.LaneRows {
		for _, j := range row.Journeys {
			if j.Required || j.Status == qarelease.Failed {
				fmt.Fprintf(w, "%s/%s %s required=%t\n", row.Lane, j.ID, j.Status, j.Required)
			}
		}
	}
	for _, b := range index.Blockers {
		fmt.Fprintf(w, "blocked %s %s\n", b.Lane, b.Reason)
	}
	writeQAStats(w, "release", releaseStatistics(index))
}
