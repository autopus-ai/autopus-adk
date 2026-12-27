package ciadvice

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/cireport"
	"github.com/insajin/autopus-adk/pkg/config"
)

const sha = "b6cdaa7eb8fb60d0346db4f07d69f8fe853b789c"

func fixture() (cireport.Report, Request) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	s := 90.
	r := cireport.Report{Repo: "org/repo", Since: now.Add(-24 * time.Hour), Until: now, Days: 1, RunsListed: 1, RunsSampled: 1, Scale: 1, Waste: cireport.Waste{TotalMinutes: 15}, RunTimings: []cireport.RunTiming{{HeadSHA: sha, RunID: 2, WorkflowID: 3, Event: "pull_request", Conclusion: "failure", FailedJobs: []string{"fetch"}, Attempt: 1, JobSec: &s}}}
	q := Request{SHA: sha, WorkflowID: 3, Event: "pull_request", Local: "passed", Transient: true, Estimate: 4, Policy: config.CIBudget{WindowDays: 1, JobMinutes: 20, MaxAttempts: 2}, Live: []cireport.Run{{HeadSHA: sha, ID: 2, WorkflowID: 3, Event: "pull_request", Conclusion: "failure", Status: "completed", RunAttempt: 1}}}
	return r, q
}

func TestAdviceRequiresLocalProofAndExactRun(t *testing.T) {
	r, q := fixture()
	good := Decide(r, q)
	require.Equal(t, "retry_failed", good.Action)
	require.Equal(t, []string{"fetch"}, good.FailedJobs)
	require.Equal(t, int64(2), good.RunID)
	require.Equal(t, 5., *good.Remaining)
	for name, tc := range map[string]struct {
		want   string
		change func(*cireport.Report, *Request)
	}{
		"failed local":     {"fix_local", func(_ *cireport.Report, q *Request) { q.Local = "failed" }},
		"untested":         {"check_local", func(_ *cireport.Report, q *Request) { q.Local = "unknown" }},
		"no live data":     {"check_live", func(_ *cireport.Report, q *Request) { q.Live = nil }},
		"new attempt":      {"refresh_report", func(_ *cireport.Report, q *Request) { q.Live[0].RunAttempt++ }},
		"partial":          {"refresh_report", func(r *cireport.Report, _ *Request) { r.Truncated = true }},
		"filtered":         {"refresh_report", func(r *cireport.Report, _ *Request) { r.WorkflowFilter = "CI" }},
		"sampled":          {"refresh_report", func(r *cireport.Report, _ *Request) { r.RunsListed++ }},
		"wrong window":     {"refresh_report", func(r *cireport.Report, _ *Request) { r.Since = r.Since.Add(time.Hour) }},
		"in progress":      {"wait", func(_ *cireport.Report, q *Request) { q.Live[0].Status = "in_progress" }},
		"unknown estimate": {"budget_hold", func(_ *cireport.Report, q *Request) { q.Estimate = 0 }},
		"over budget":      {"budget_hold", func(_ *cireport.Report, q *Request) { q.Estimate = 6 }},
		"test failure":     {"investigate", func(_ *cireport.Report, q *Request) { q.Transient = false }},
		"repeat failure": {"investigate", func(r *cireport.Report, q *Request) {
			r.RunTimings[0].Attempt = 2
			q.Live[0].RunAttempt = 2
			q.Policy.MaxAttempts = 5
		}},
		"other event":    {"refresh_report", func(r *cireport.Report, _ *Request) { r.RunTimings[0].Event = "push" }},
		"other workflow": {"refresh_report", func(r *cireport.Report, _ *Request) { r.RunTimings[0].WorkflowID++ }},
		"prior success": {"reuse_run", func(r *cireport.Report, q *Request) {
			r.RunTimings[0].Conclusion = "success"
			q.Live[0].Conclusion = "success"
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, q := fixture()
			tc.change(&r, &q)
			a := Decide(r, q)
			require.Equal(t, tc.want, a.Action)
			require.NotEmpty(t, a.Reason)
		})
	}
}

func TestAdviceFreshChangeAndProjectBudget(t *testing.T) {
	r, q := fixture()
	q.SHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	q.Live = []cireport.Run{}
	require.Equal(t, "request_ci", Decide(r, q).Action)
	q.Policy.JobMinutes = 15
	require.Equal(t, "budget_hold", Decide(r, q).Action)
	q.Policy = config.CIBudget{MaxAttempts: 1}
	q.SHA = sha
	require.Equal(t, "budget_hold", Decide(r, q).Action)
}

func TestCompareCIWindows(t *testing.T) {
	now, _ := fixture()
	prior := now
	prior.Waste.TotalMinutes = 21
	prior.RunTimings = append([]cireport.RunTiming(nil), now.RunTimings...)
	prev, cur := 200., 180.
	now.RunTimings[0].ElapsedSec = &cur
	prior.RunTimings[0].ElapsedSec = &prev
	delta, err := Compare(prior, now)
	require.NoError(t, err)
	require.Equal(t, -6., delta.JobMinutes)
	require.Equal(t, -20., *delta.ElapsedP90Sec)
	prior.Repo = "other/repo"
	_, err = Compare(prior, now)
	require.Error(t, err)
}

func TestExistingRunDoesNotNeedNewCapacity(t *testing.T) {
	r, q := fixture()
	q.Policy.JobMinutes = 1
	q.Live[0].Status = "in_progress"
	require.Equal(t, "wait", Decide(r, q).Action)
	q.Live[0].Status = "completed"
	q.Live[0].Conclusion = "success"
	r.RunTimings[0].Conclusion = "success"
	require.Equal(t, "reuse_run", Decide(r, q).Action)
}

func TestMissingTimingOnlyBlocksTimeBudgets(t *testing.T) {
	r, q := fixture()
	r.RunTimings = append(r.RunTimings, cireport.RunTiming{Event: "schedule", RunID: 99, Attempt: 1, Conclusion: "cancelled"})
	r.RunsListed++
	r.RunsSampled++
	require.Equal(t, "refresh_report", Decide(r, q).Action)
	q.Policy = config.CIBudget{MaxAttempts: 2}
	require.Equal(t, "retry_failed", Decide(r, q).Action)
}
