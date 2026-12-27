package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/qa/execcheck"
	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

type qaExecOptions struct {
	json, failed, resume, changed bool
	junit                         string
}

type qaCaseResult struct {
	File     string    `json:"file"`
	Spec     string    `json:"spec"`
	AC       string    `json:"ac"`
	ID       string    `json:"id"`
	Status   string    `json:"status"`
	Fields   []string  `json:"mismatches,omitempty"`
	Seconds  float64   `json:"seconds"`
	Finished time.Time `json:"finished"`
}

func (r qaCaseResult) key() string { return r.File + "\x00" + r.ID }

type qaExecReport struct {
	StartedAt time.Time               `json:"started_at,omitzero"`
	EndedAt   time.Time               `json:"ended_at,omitzero"`
	Selection *verifygate.QASelection `json:"selection,omitempty"`
	Schema    string                  `json:"schema"`
	Scope     string                  `json:"scope"`
	Complete  bool                    `json:"complete"`
	Passed    int                     `json:"passed"`
	Failed    int                     `json:"failed"`
	Broken    int                     `json:"broken"`
	NotExec   int                     `json:"not_exec"`
	Resumed   int                     `json:"resumed"`
	Builds    int                     `json:"builds"`
	Reused    int                     `json:"reused"`
	Cases     []qaCaseResult          `json:"cases"`
}

func (r *qaExecReport) add(result qaCaseResult) {
	r.Cases = append(r.Cases, result)
	switch result.Status {
	case "passed":
		r.Passed++
	case "failed":
		r.Failed++
	default:
		r.Broken++
	}
}

type qaExecJob struct {
	paths   []string
	result  qaCaseResult
	script  *testscenario.Exec
	loadErr error
}

func qaExecJobs(root string) ([]qaExecJob, int, error) {
	files, err := testscenario.ActiveFiles(root)
	if err != nil {
		return nil, 0, err
	}
	var jobs []qaExecJob
	notExec := 0
	for _, file := range files {
		doc, err := testscenario.LoadFile(filepath.Join(root, file))
		if err != nil {
			jobs = append(jobs, qaExecJob{result: qaCaseResult{File: file, ID: "[load]"}, loadErr: err})
			continue
		}
		for _, c := range doc.Cases {
			if c.Automation.Type != testscenario.AutomationExec || c.Automation.Exec == nil {
				notExec++
				continue
			}
			jobs = append(jobs, qaExecJob{result: qaCaseResult{File: file, Spec: doc.Spec, AC: c.Ac, ID: c.ID}, script: c.Automation.Exec, paths: c.Paths})
		}
	}
	return jobs, notExec, nil
}

func (job qaExecJob) run(ctx context.Context, suite *execcheck.Suite, root string, out io.Writer, verbose bool) qaCaseResult {
	row := job.result
	start := time.Now()
	if job.loadErr != nil {
		row.Status = "error"
		fmt.Fprintf(out, "%s: could not load: %v\n", row.File, job.loadErr)
	} else {
		result, err := suite.Run(ctx, root, *job.script)
		switch {
		case err != nil:
			row.Status = "error"
			fmt.Fprintf(out, "exec case %s (%s): could not run: %v\n", row.ID, row.AC, err)
		case result.Passed():
			row.Status = "passed"
			if verbose {
				fmt.Fprintf(out, "exec case %s (%s): passed\n", row.ID, row.AC)
			}
		default:
			row.Status = "failed"
			for _, m := range result.Mismatches {
				row.Fields = append(row.Fields, m.Field)
			}
			execcheck.WriteReport(out, row.ID, row.AC, result)
		}
	}
	row.Finished = time.Now().UTC()
	row.Seconds = time.Since(start).Seconds()
	return row
}

func runQAExecAll(cmd *cobra.Command, projectDir string, opts qaExecOptions) (int, error) {
	root, err := filepath.Abs(projectDir)
	if err != nil {
		return qaExecExitError, err
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	lock, err := qaStateLock(ctx, root)
	if err != nil {
		return qaExecExitError, err
	}
	defer func() { _ = lock.Unlock() }()
	if opts.junit != "" {
		if _, err := qaJUnitTarget(root, opts.junit); err != nil {
			return qaExecExitError, err
		}
	}
	scope, err := qaScope(ctx, root)
	if err != nil {
		return qaExecExitError, err
	}
	jobs, notExec, err := qaExecJobs(root)
	if err != nil {
		return qaExecExitError, err
	}
	file, schema := opts.state()
	report := qaExecReport{Schema: schema, Scope: scope, NotExec: notExec, Cases: []qaCaseResult{}}
	if !opts.resume && !opts.failed {
		report.StartedAt = time.Now().UTC()
	}
	if opts.changed {
		jobs, report.Selection = changedQAJobs(ctx, root, jobs)
	}
	previous, err := priorQACases(root, scope, opts)
	if err != nil {
		return qaExecExitError, err
	}
	out := cmd.OutOrStdout()
	if opts.json {
		out = io.Discard
	}
	verbose, _ := cmd.Flags().GetBool("verbose")
	var suite execcheck.Suite
	if !opts.resume && !opts.failed {
		if err := saveQAState(root, file, report); err != nil {
			return qaExecExitError, err
		}
	}
	for _, job := range jobs {
		key := job.result.key()
		saved, done := previous[key]
		if opts.failed && (!done || saved.Status == "passed") {
			continue
		}
		if opts.resume && done {
			report.add(saved)
			report.Resumed++
			continue
		}
		if err := ctx.Err(); err != nil {
			return qaExecExitError, err
		}
		result := job.run(ctx, &suite, root, out, verbose)
		if err := ctx.Err(); err != nil {
			return qaExecExitError, err
		}
		report.add(result)
		previous[key] = result
		if err := opts.saveProgress(root, report, jobs, previous); err != nil {
			return qaExecExitError, err
		}
	}
	if opts.failed && len(report.Cases) == 0 {
		return qaExecExitError, errors.New("no matching failed cases in previous QA run")
	}
	report.Complete = true
	report.Builds, report.Reused = suite.BuildCounts()
	if !report.StartedAt.IsZero() {
		report.EndedAt = time.Now().UTC()
	}
	if err := opts.saveProgress(root, report, jobs, previous); err != nil {
		return qaExecExitError, err
	}
	if opts.junit != "" {
		if err := writeQAReportXML(root, opts.junit, report); err != nil {
			return qaExecExitError, err
		}
	}
	return report.print(cmd, opts.json)
}

func priorQACases(root, scope string, opts qaExecOptions) (map[string]qaCaseResult, error) {
	rows := map[string]qaCaseResult{}
	file, schema := opts.state()
	var previous qaExecReport
	if err := readQAState(root, file, schema, &previous); err != nil {
		if os.IsNotExist(err) {
			if !opts.resume && !opts.failed {
				return rows, nil
			}
			return nil, errors.New("no previous QA run; use --all first")
		}
		return nil, err
	}
	if !opts.resume && !opts.failed {
		return rows, nil
	}
	if opts.resume && previous.Scope != scope {
		return nil, errors.New("project or scenarios changed; start a new --all run")
	}
	for _, row := range previous.Cases {
		if previous.Scope == scope || row.Status != "passed" {
			rows[row.key()] = row
		}
	}
	return rows, nil
}

func (opts qaExecOptions) saveProgress(root string, report qaExecReport, jobs []qaExecJob, rows map[string]qaCaseResult) error {
	if !opts.failed && !opts.resume {
		file, _ := opts.state()
		return saveQAState(root, file, report)
	}
	r := qaExecReport{Schema: qaRunSchema, Scope: report.Scope, NotExec: report.NotExec}
	for _, job := range jobs {
		if row, ok := rows[job.result.key()]; ok {
			r.add(row)
		}
	}
	r.Complete = report.Complete && len(r.Cases) == len(jobs)
	return saveQAState(root, qaRunFile, r)
}

func (r qaExecReport) print(cmd *cobra.Command, jsonOut bool) (int, error) {
	out := cmd.OutOrStdout()
	if jsonOut {
		if err := json.NewEncoder(out).Encode(r); err != nil {
			return qaExecExitError, err
		}
	} else {
		name := "qa exec --all"
		if r.Selection != nil {
			name = "qa exec --changed"
			printQASelection(out, *r.Selection, r.Cases)
		}
		if r.Builds > 0 {
			fmt.Fprintf(out, "%s: %d Go builds, %d reused\n", name, r.Builds, r.Reused)
		}
		if r.Resumed > 0 {
			fmt.Fprintf(out, "qa exec --resume: %d completed results restored\n", r.Resumed)
		}
		fmt.Fprintf(out, "%s: %d passed, %d failed, %d could not run\n", name, r.Passed, r.Failed, r.Broken)
		if len(r.Cases) == 0 && r.NotExec > 0 {
			fmt.Fprintf(out, "%s: no exec cases ran, so nothing was checked; %d command or manual case(s) are not run by this command\n", name, r.NotExec)
		}
	}
	if r.Failed > 0 {
		return qaExecExitMismatch, nil
	}
	if r.Broken > 0 || (r.Selection != nil && !r.Selection.Mapped) {
		return qaExecExitError, nil
	}
	return 0, nil
}
