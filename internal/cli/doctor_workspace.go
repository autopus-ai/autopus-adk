package cli

import (
	"fmt"
	"io"

	"github.com/insajin/autopus-adk/internal/cli/tui"
	"github.com/spf13/cobra"
)

type doctorRepository struct {
	Path     string             `json:"path"`
	Status   jsonEnvelopeStatus `json:"status"`
	Checks   []jsonCheck        `json:"checks"`
	Warnings []jsonMessage      `json:"warnings,omitempty"`
}

type doctorSkip struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type workspaceHealth struct {
	OverallOK    bool               `json:"overall_ok"`
	Repositories []doctorRepository `json:"repositories"`
	Skipped      []doctorSkip       `json:"skipped,omitempty"`
}

func runWorkspaceDoctor(cmd *cobra.Command, opts doctorOptions, only string, jsonMode bool) error {
	var data workspaceHealth
	invalid := func(err error) error {
		if jsonMode {
			return writeJSONResultAndExit(cmd, jsonStatusError, err, "workspace_invalid", data, nil, nil)
		}
		return err
	}
	if cmd.Flags().Changed("only") && len(parseWorkspaceOnly(only)) == 0 {
		return invalid(fmt.Errorf("--only requires a repository name"))
	}
	if opts.fix || opts.providerSmoke {
		return invalid(fmt.Errorf("--workspace does not support --fix or --provider-smoke"))
	}
	targets, skips, err := doctorWorkspaceTargets(opts.dir, only)
	if err != nil {
		return invalid(err)
	}
	for _, skip := range skips {
		data.Skipped = append(data.Skipped, doctorSkip(skip))
	}
	out := cmd.OutOrStdout()
	if !jsonMode {
		for _, s := range data.Skipped {
			fmt.Fprintf(out, "[%s] skipped: %s\n", s.Path, s.Reason)
		}
	}
	if len(targets) == 0 {
		return invalid(fmt.Errorf("no Git repositories with autopus.yaml in %s", opts.dir))
	}
	status := jsonStatusOK
	for _, target := range targets {
		if err := doctorCommandContext(cmd).Err(); err != nil {
			return invalid(err)
		}
		if !jsonMode {
			fmt.Fprintf(out, "[%s]\n", target.Path)
		}
		report := collectDoctorJSONReport(cmd, doctorOptions{dir: target.AbsPath})
		data.Repositories = append(data.Repositories, doctorRepository{target.Path, report.status, report.checks, report.warnings})
		if report.status == jsonStatusError || status == jsonStatusOK {
			status = report.status
		}
		if !jsonMode {
			renderRepositoryHealth(out, target.Path, report)
		}
	}
	data.OverallOK = status == jsonStatusOK
	if jsonMode {
		if err := writeJSONResult(cmd, status, data, nil, nil); err != nil {
			return err
		}
	} else {
		summary := fmt.Sprintf("Workspace: %d checked, %d skipped", len(targets), len(data.Skipped))
		if status == jsonStatusWarn {
			tui.WarnResultBox(out, summary)
		} else {
			tui.ResultBox(out, data.OverallOK, summary)
		}
	}
	return doctorExit(opts.strict, status == jsonStatusError)
}

func doctorWorkspaceTargets(dir, only string) ([]workspaceUpdateTarget, []workspaceUpdateSkip, error) {
	components, err := workspaceRepositories(dir)
	if err != nil {
		return nil, nil, err
	}
	return selectWorkspaceTargets(components, only)
}

func renderRepositoryHealth(out io.Writer, path string, report doctorJSONReport) {
	for _, check := range report.checks {
		if check.Status == "fail" || check.Status == "warn" {
			check.Detail = check.ID + " " + check.Detail
			renderDoctorCheck(out, check)
		}
	}
	labels := map[jsonEnvelopeStatus]string{jsonStatusOK: "PASS", jsonStatusWarn: "WARN", jsonStatusError: "FAIL"}
	fmt.Fprintf(out, "[%s] %s\n", path, labels[report.status])
}
