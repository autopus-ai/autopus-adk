package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/ciadvice"
	"github.com/insajin/autopus-adk/pkg/cireport"
	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/spf13/cobra"
)

type adviseOptions struct {
	report, before, sha, event string
	workflow                   int64
	live, transient, json      bool
	minutes                    float64
	format                     string
}

func newCIAdviseCmd() *cobra.Command {
	var o adviseOptions
	cmd := &cobra.Command{
		Use:   "advise (--report file | --live) [--before file] [-- local-check args...]",
		Short: "Compare runner use and decide whether another CI request is justified",
		Long:  "Reads auto ci report --json snapshots or refreshes GitHub through gh. Never triggers a remote workflow. With --live, supply a workflow ID and a trusted local check after --. The local check runs first. Only a confirmed infrastructure fault can be considered for retry. A budget hold never passes a required check.",
		RunE: func(cmd *cobra.Command, args []string) error {
			mode, err := resolveJSONMode(o.json, o.format)
			if err != nil {
				return err
			}
			if len(args) > 0 && cmd.ArgsLenAtDash() != 0 {
				return fmt.Errorf("pass the local check after --")
			}
			a, err := o.run(cmd, args)
			if err != nil {
				if mode {
					return writeJSONResultAndExit(cmd, jsonStatusError, err, "ci_advice", a, nil, nil)
				}
				return err
			}
			if mode {
				return writeJSONResult(cmd, jsonStatusOK, a, nil, nil)
			}
			printCIAdvice(cmd, a)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&o.report, "report", "", "Saved auto ci report --json output for offline analysis")
	f.StringVar(&o.before, "before", "", "Earlier report for the same repository and workflow filter")
	f.BoolVar(&o.live, "live", false, "Check live workflow runs and the project's usage on origin")
	f.Int64Var(&o.workflow, "workflow-id", 0, "GitHub workflow database ID")
	f.StringVar(&o.event, "event", "pull_request", "Exact triggering event")
	f.StringVar(&o.sha, "sha", "", "Full commit SHA for offline analysis (default HEAD)")
	f.Float64Var(&o.minutes, "estimate-minutes", 0, "Estimated additional job minutes, needed with a minute budget")
	f.BoolVar(&o.transient, "transient", false, "Logs confirm the failure was an infrastructure fault")
	addJSONFlags(cmd, &o.json, &o.format)
	return cmd
}

func readCISnapshot(path string) (cireport.Report, error) {
	var envelope struct {
		Command string          `json:"command"`
		Status  string          `json:"status"`
		Data    cireport.Report `json:"data"`
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		return cireport.Report{}, err
	}
	if err := json.Unmarshal(buf, &envelope); err != nil {
		return cireport.Report{}, err
	}
	r := envelope.Data
	if envelope.Command != "auto ci report" || envelope.Status != "ok" || !cireport.ValidRepo(r.Repo) || !r.Until.After(r.Since) || r.RunsListed < 0 || r.Waste.TotalMinutes < 0 {
		return r, fmt.Errorf("expected a successful auto ci report --json snapshot")
	}
	return r, nil
}

var adviceSHA = regexp.MustCompile(`^[a-fA-F0-9]{40}$`)

func (o adviseOptions) run(cmd *cobra.Command, args []string) (ciadvice.Advice, error) {
	var empty ciadvice.Advice
	if o.live == (o.report != "") || o.minutes < 0 || math.IsNaN(o.minutes) || math.IsInf(o.minutes, 0) || o.workflow < 0 || o.event == "" {
		return empty, fmt.Errorf("provide either --report or --live and valid non-negative inputs")
	}
	dir, err := os.Getwd()
	if err != nil {
		return empty, err
	}
	top, err := ciGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		top = dir
	}
	cfg, err := config.LoadPreview(top)
	if err != nil {
		return empty, err
	}
	head, _ := ciGit(top, "rev-parse", "--verify", "HEAD")
	if o.sha == "" {
		o.sha = head
	}
	remote, _ := ciGit(top, "remote", "get-url", "origin")
	repo, _ := cireport.ParseGitHubRemote(remote)
	if o.live && (repo == "" || o.workflow <= 0 || head != o.sha || len(args) == 0) {
		return empty, errors.New("--live requires GitHub origin, HEAD, --workflow-id and a local check after --")
	}
	if o.sha != "" && !adviceSHA.MatchString(o.sha) {
		return empty, errors.New("expected full commit SHA")
	}
	q := ciadvice.Request{SHA: o.sha, WorkflowID: o.workflow, Event: o.event, Policy: cfg.Workflow.CIBudget, Estimate: o.minutes, Local: "unknown", Transient: o.transient}
	if len(args) > 0 {
		check := exec.CommandContext(cmd.Context(), args[0], args[1:]...)
		check.Stdout, check.Stderr = cmd.ErrOrStderr(), cmd.ErrOrStderr()
		if err := check.Run(); err != nil {
			q.Local = "failed"
			return ciadvice.Decide(cireport.Report{Repo: repo}, q), fmt.Errorf("fix_local: local check failed: %w", err)
		}
		q.Local = "passed"
	}
	var report cireport.Report
	if o.live {
		if status, err := ciGit(top, "status", "--porcelain"); err != nil || status != "" {
			return empty, errors.New("live advice requires a clean tree matching the checked commit")
		}
		if now, err := ciGit(top, "rev-parse", "--verify", "HEAD"); err != nil || now != head {
			return empty, errors.New("HEAD changed during the check")
		}
		report, q.Live, err = liveCIAdvice(cmd, repo, q)
	} else {
		report, err = readCISnapshot(o.report)
	}
	if err != nil {
		return empty, err
	}
	if repo != "" && !strings.EqualFold(report.Repo, repo) {
		return empty, fmt.Errorf("report repository differs from origin")
	}
	a := ciadvice.Decide(report, q)
	if o.before != "" {
		before, e := readCISnapshot(o.before)
		if e != nil {
			return empty, e
		}
		a.Difference, err = ciadvice.Compare(before, report)
	}
	return a, err
}

func liveCIAdvice(cmd *cobra.Command, repo string, q ciadvice.Request) (cireport.Report, []cireport.Run, error) {
	ctx := cmd.Context()
	var empty cireport.Report
	dir, err := os.MkdirTemp("", "autopus-ci-advice-*")
	if err != nil {
		return empty, nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }() // autopus:allow unsafe-write temporary directory owned by this invocation
	api, err := ciNewAPI(ctx, dir, 1000)
	if err != nil {
		return empty, nil, err
	}
	days := q.Policy.WindowDays
	if days == 0 {
		days = 14
	}
	now := ciNow().UTC()
	ds, err := cireport.Collect(ctx, api, cireport.CollectOptions{Repo: repo, Until: now, Since: now.Add(-24 * time.Hour * time.Duration(days))})
	if err != nil {
		return empty, nil, err
	}
	query := url.Values{"head_sha": {q.SHA}, "per_page": {"100"}}
	raw, err := api.Get(ctx, "repos/"+repo+"/actions/runs?"+query.Encode())
	if err != nil {
		return empty, nil, err
	}
	var result struct {
		Total *int           `json:"total_count"`
		Runs  []cireport.Run `json:"workflow_runs"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return empty, nil, err
	}
	if result.Total == nil || result.Runs == nil || *result.Total != len(result.Runs) {
		return empty, nil, errors.New("incomplete live run list")
	}
	return cireport.Analyze(ds), result.Runs, nil
}

func printCIAdvice(cmd *cobra.Command, a ciadvice.Advice) {
	line := func(format string, args ...any) {
		fmt.Fprintln(cmd.OutOrStdout(), terminalSafe(fmt.Sprintf(format, args...)))
	}
	line("%s: %s", a.Action, a.Reason)
	line("%s: %d runs, %.2f job minutes (estimated=%t), %d matching attempts", a.Repo, a.Report.Runs, a.Used, a.Report.Estimated, a.Attempts)
	if a.Remaining != nil {
		line("budget: %.2f of %.2f job minutes remaining over %d days", *a.Remaining, a.Limit, a.WindowDays)
	}
	if a.RunID > 0 {
		line("run %d, failed jobs: %s", a.RunID, strings.Join(a.FailedJobs, ", "))
	}
	if d := a.Difference; d != nil {
		line("change: %+d runs, %+.2f job minutes (previous estimate=%t)", d.Runs, d.JobMinutes, d.Before.Estimated)
		if d.PerRun != nil {
			line("job minutes/run: %+.2f", *d.PerRun)
		}
		if d.ElapsedP90Sec != nil {
			line("elapsed p90: %+.1fs", *d.ElapsedP90Sec)
		}
	}
}
