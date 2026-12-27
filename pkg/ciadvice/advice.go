// Package ciadvice recommends a next action without dispatching a workflow
// or granting permission to bypass a required check.
package ciadvice

import (
	"math"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/cireport"
	"github.com/insajin/autopus-adk/pkg/config"
)

type Request struct {
	SHA          string
	WorkflowID   int64
	Event, Local string
	Transient    bool
	Estimate     float64
	Policy       config.CIBudget
	// nil means not checked. An empty live response means no runs found.
	Live []cireport.Run
}

type Advice struct {
	Action      string        `json:"action"`
	Reason      string        `json:"reason"`
	Local       string        `json:"local"`
	Repo        string        `json:"repo"`
	SHA         string        `json:"sha"`
	WorkflowID  int64         `json:"workflow_id"`
	Event       string        `json:"event"`
	RunID       int64         `json:"run_id,omitempty"`
	FailedJobs  []string      `json:"failed_jobs,omitempty"`
	Attempts    int           `json:"attempts"`
	MaxAttempts int           `json:"max_attempts,omitempty"`
	WindowDays  int           `json:"window_days,omitempty"`
	Limit       float64       `json:"limit_job_minutes,omitempty"`
	Used        float64       `json:"reported_job_minutes"`
	Remaining   *float64      `json:"remaining_job_minutes"`
	Estimate    float64       `json:"estimated_request_minutes,omitempty"`
	Report      UsageWindow   `json:"report"`
	Difference  *WindowChange `json:"difference,omitempty"`
}

func (a Advice) decide(action, reason string) Advice {
	a.Action, a.Reason = action, reason
	return a
}

// Decide considers completed, active and older attempts separately. A
// cancelled job and a passed test are never evidence for an infra retry.
func Decide(r cireport.Report, q Request) Advice {
	b := q.Policy
	a := Advice{Local: q.Local, Repo: r.Repo, SHA: q.SHA, WorkflowID: q.WorkflowID, Event: q.Event, Estimate: q.Estimate,
		MaxAttempts: b.MaxAttempts, WindowDays: b.WindowDays, Limit: b.JobMinutes, Used: r.Waste.TotalMinutes, Report: window(r)}
	complete := !r.Truncated && r.RunsListed == r.RunsSampled && r.Scale <= 1 && len(r.RunTimings) == r.RunsListed
	if b.JobMinutes > 0 && complete && !a.Report.Estimated && r.WorkflowFilter == "" && r.Until.Sub(r.Since) == time.Duration(b.WindowDays)*24*time.Hour {
		left := math.Max(0, b.JobMinutes-a.Used)
		a.Remaining = &left
	}
	var known *cireport.RunTiming
	for i := range r.RunTimings {
		t := &r.RunTimings[i]
		if t.WorkflowID == q.WorkflowID && t.Event == q.Event && strings.EqualFold(t.HeadSHA, q.SHA) {
			a.Attempts += t.Attempt
			if known == nil || known.RunID < t.RunID {
				known = t
			}
		}
	}
	if known != nil {
		a.RunID = known.RunID
	}
	if q.Local == "failed" {
		return a.decide("fix_local", "Local checks failed. Reproduce and fix locally before requesting CI.")
	}
	if q.Local != "passed" {
		return a.decide("check_local", "Run the applicable local checks first.")
	}
	var latest *cireport.Run
	for i := range q.Live {
		run := &q.Live[i]
		if run.WorkflowID != q.WorkflowID || run.Event != q.Event || !strings.EqualFold(run.HeadSHA, q.SHA) {
			continue
		}
		if run.Status != "completed" {
			a.RunID = run.ID
			return a.decide("wait", "A matching run is queued or active.")
		}
		if latest == nil || run.ID > latest.ID {
			latest = run
		}
	}
	if known != nil && latest != nil && known.RunID == latest.ID && known.Attempt == latest.RunAttempt && known.Conclusion == "success" && latest.Conclusion == "success" {
		return a.decide("reuse_run", "This exact commit already passed this workflow and event. Keep the result.")
	}
	if !complete || r.WorkflowFilter != "" || (a.Limit > 0 && a.Remaining == nil) {
		return a.decide("refresh_report", "Use an unfiltered, complete project report for the configured window.")
	}
	if b.MaxAttempts > 0 && a.Attempts >= b.MaxAttempts || a.Remaining != nil && (*a.Remaining <= 0 || q.Estimate <= 0 || q.Estimate > *a.Remaining) {
		return a.decide("budget_hold", "The request exceeds the project budget or lacks a positive cost estimate. Required checks remain pending.")
	}
	if q.Live == nil {
		return a.decide("check_live", "Confirm active and completed runs for this commit with --live before requesting CI.")
	}
	if known == nil && latest == nil {
		return a.decide("request_ci", "No matching run was found. Request required checks once.")
	}
	if latest == nil || known == nil || latest.ID != known.RunID || latest.RunAttempt != known.Attempt || latest.Conclusion != known.Conclusion {
		return a.decide("refresh_report", "Live and reported attempts differ. Refresh before acting.")
	}
	if known.Conclusion != "failure" || !q.Transient || a.Attempts != 1 || len(known.FailedJobs) == 0 {
		return a.decide("investigate", "Inspect the failure and reproduce locally. No single confirmed infrastructure failure is eligible.")
	}
	a.FailedJobs = known.FailedJobs
	return a.decide("retry_failed", "Confirmed infrastructure failure. Consider rerunning failed jobs and their dependents only.")
}
