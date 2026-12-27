package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/qa/execcheck"
	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
)

// qaExecExitMismatch is the exit status of a case whose expectations did not
// hold, including a build whose errors name a product source file. Any other
// failure, such as a build step pointing at a package that does not exist,
// exits 2, so a journey can tell a product verdict from a case that never ran.
const (
	qaExecExitMismatch = 1
	qaExecExitError    = 2
)

func newQAExecCmd() *cobra.Command {
	var file, caseID, projectDir string
	var jsonOut, all bool
	var opts qaExecOptions
	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Run QA cases and export JSON or JUnit results",
		Long: "Loads a qamesh.test-scenarios.v1 file, builds the product if the case asks, runs it in a fresh " +
			"directory holding only the case's files, and checks the exit code, stdout, stderr, and files the " +
			"case expects. A failed expectation, or a build whose errors name a product source file, prints " +
			"Expected:/Received: lines and exits 1; a case that cannot run exits 2. 'auto qa run' and 'auto qa loop' call this for every exec case. " +
			"With --all it runs every exec case in the project, as a regression check for CI. " +
			"With --changed, select exec cases whose paths (literal files or slash-terminated directories) cover the Git work tree change. " +
			"Cases without paths always run. Risky, shared or unmapped changes run the full suite. " +
			"Unverified coverage exits 2 unless a case failed. The result goes to changed.json, separate from --all and --resume.",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var code int
			var err error
			if opts.changed && (all || opts.failed || opts.resume || file != "" || caseID != "") {
				code, err = qaExecExitError, fmt.Errorf("--changed cannot be combined with --all, --failed, --resume, --file or --case")
			} else if all || opts.failed || opts.resume || opts.changed || opts.junit != "" {
				if file != "" || caseID != "" || (opts.failed && opts.resume) {
					code, err = qaExecExitError, fmt.Errorf("choose --all, --failed or --resume without --file/--case; --failed and --resume are mutually exclusive")
				} else {
					opts.json = jsonOut
					code, err = runQAExecAll(cmd, projectDir, opts)
				}
			} else {
				code, err = runQAExec(cmd, projectDir, file, caseID, jsonOut)
			}
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "auto qa exec:", err)
			}
			if code != 0 {
				return &qaExecExit{code: code}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&file, "file", "", "Test-scenarios file, relative to the project (single case only)")
	cmd.Flags().StringVar(&caseID, "case", "", "Case id inside the file (single case only)")
	cmd.Flags().StringVar(&projectDir, "project-dir", ".", "Project directory")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Print the observed result as JSON")
	cmd.Flags().BoolVar(&all, "all", false, "Run every exec case in the project's test-scenarios files")
	cmd.Flags().StringVar(&opts.junit, "junit", "", "Write a project-relative JUnit XML report for the suite")
	cmd.Flags().BoolVar(&opts.changed, "changed", false, "Select exec cases for changes against HEAD and report uncovered paths")
	cmd.Flags().BoolVar(&opts.failed, "failed", false, "Rerun only previously failed or broken cases")
	cmd.Flags().BoolVar(&opts.resume, "resume", false, "Continue the previous suite, including completed results")
	return cmd
}

func runQAExec(cmd *cobra.Command, projectDir, file, caseID string, jsonOut bool) (int, error) {
	if file == "" || caseID == "" {
		return qaExecExitError, fmt.Errorf("--file and --case are required")
	}
	path := file
	if !filepath.IsAbs(path) {
		path = filepath.Join(projectDir, file)
	}
	doc, err := testscenario.LoadFile(path)
	if err != nil {
		return qaExecExitError, err
	}
	var found *testscenario.Case
	for i := range doc.Cases {
		if doc.Cases[i].ID == caseID {
			found = &doc.Cases[i]
		}
	}
	if found == nil || found.Automation.Type != testscenario.AutomationExec || found.Automation.Exec == nil {
		return qaExecExitError, fmt.Errorf("%s has no exec case %q", file, caseID)
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	res, err := runQAActiveCase(ctx, projectDir, path, doc.Spec, *found)
	if err != nil {
		return qaExecExitError, err
	}
	out := cmd.OutOrStdout()
	if jsonOut {
		data, _ := json.MarshalIndent(res, "", "  ")
		fmt.Fprintln(out, string(data))
	}
	if res.Passed() {
		if !jsonOut {
			fmt.Fprintf(out, "exec case %s (%s): passed\n", caseID, found.Ac)
		}
		return 0, nil
	}
	if !jsonOut {
		execcheck.WriteReport(out, caseID, found.Ac, res)
	}
	return qaExecExitMismatch, nil
}

// qaExecExit ends the command with code after it reported its own outcome.
type qaExecExit struct{ code int }

func (e *qaExecExit) Error() string    { return fmt.Sprintf("qa exec exited %d", e.code) }
func (e *qaExecExit) ExitCode() int    { return e.code }
func (e *qaExecExit) alreadyReported() {}
