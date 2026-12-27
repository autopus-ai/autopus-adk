package cireport

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func reuseFixture() Dataset {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	pr := Run{ID: 1, WorkflowID: 8, Name: "CI", Event: "pull_request", RunAttempt: 1, Conclusion: "success", HeadSHA: "a", CreatedAt: start, UpdatedAt: start.Add(3 * time.Minute)}
	push := pr
	push.ID, push.Event, push.HeadSHA = 2, "push", "b"
	push.CreatedAt = start.Add(5 * time.Minute)
	push.RunStartedAt = push.CreatedAt.Add(30 * time.Second)
	push.UpdatedAt = push.RunStartedAt.Add(310 * time.Second)
	runs := []Run{pr, push}
	job := func(id int64, name string, at time.Time, sec int) Job {
		return Job{ID: id, RunAttempt: 1, Name: name, Conclusion: "success", Labels: []string{"linux", "x64"}, StartedAt: at, CompletedAt: at.Add(time.Duration(sec) * time.Second)}
	}
	return Dataset{Runs: runs, Sampled: runs, Trees: map[string]string{"a": "same", "b": "same"}, Scale: 3,
		Jobs: map[int64][]Job{1: {job(11, "test", start, 120)}, 2: {
			job(21, "Verify PR result", push.RunStartedAt, 10),
			{ID: 22, Name: "test", RunAttempt: 1, Conclusion: "skipped"},
			job(23, "Packaging", push.RunStartedAt.Add(10*time.Second), 300),
		}}}
}

func TestReuseSeparatesSkippedAndPushWork(t *testing.T) {
	ds := reuseFixture()
	// A renamed push test can perform all of the work of a skipped test.
	ds.Jobs[2][2].Name = "full-tests"
	unclassified := Analyze(ds).Duplicates[0]
	require.Nil(t, unclassified.Minutes, "unknown scope must not become a measured zero")
	require.Zero(t, unclassified.Jobs[1].Seconds)
	ds.Jobs[2][2].Name = "Packaging"
	require.NoError(t, ds.ReadEvidence(strings.NewReader(`[{"job_id":21,"role":"reuse"},{"job_id":23,"role":"push-only"}]`)))
	r := Analyze(ds)
	require.Len(t, r.Duplicates, 1)
	d := r.Duplicates[0]
	require.NotNil(t, d.Minutes)
	require.Zero(t, *d.Minutes)
	require.Equal(t, "skipped", d.Jobs[1].Category)
	require.Equal(t, 10., d.Jobs[0].Seconds)
	require.Equal(t, 300., d.Jobs[2].Seconds)
	for _, f := range r.Findings {
		require.NotEqual(t, "duplicate-push", f.Kind)
	}
}

func TestReuseOnlyCountsProvenChecks(t *testing.T) {
	ds := reuseFixture()
	test := ds.Jobs[1][0]
	test.ID = 22
	test.StartedAt = ds.Sampled[1].RunStartedAt
	test.CompletedAt = test.StartedAt.Add(180 * time.Second)
	ds.Jobs[2][1] = test
	ds.Jobs[2] = ds.Jobs[2][1:]
	compare := func() Duplicate { return Analyze(ds).Duplicates[0] }
	require.Nil(t, compare().Minutes, "names alone cannot prove scope")
	const records = `[{"job_id":11,"role":"verification","scope":"all","environment":"go1"},
 {"job_id":22,"role":"verification","scope":"all","environment":"go1"},
 {"job_id":23,"role":"push-only"}]`
	require.NoError(t, ds.ReadEvidence(strings.NewReader(records)))
	d := compare()
	require.Equal(t, 3., *d.Minutes)
	require.Equal(t, "repeated", d.Jobs[0].Category)
	require.Equal(t, "push-only", d.Jobs[1].Category)
	for _, caseFn := range []func(*Dataset){
		func(ds *Dataset) { ds.Jobs[1] = nil },
		func(ds *Dataset) { ds.Jobs[1][0].Conclusion = "failure" },
		func(ds *Dataset) { ds.Jobs[1][0].Conclusion = "cancelled" },
		func(ds *Dataset) { ds.Jobs[1][0].Labels = []string{"macos"} },
		func(ds *Dataset) { ds.Jobs[1][0].RunAttempt = 2 },
		func(ds *Dataset) { ds.Jobs[2][0].Conclusion = "failure" },
		func(ds *Dataset) { ds.Sampled[1].Conclusion = "failure" },
		func(ds *Dataset) { ds.Jobs[1] = append(ds.Jobs[1], ds.Jobs[1][0]) },
	} {
		copy := reuseFixture()
		copy.Jobs[2] = append([]Job(nil), ds.Jobs[2]...)
		require.NoError(t, copy.ReadEvidence(strings.NewReader(records)))
		caseFn(&copy)
		require.Nil(t, Analyze(copy).Duplicates[0].Minutes)
	}
	for _, key := range []string{"all", "go1"} {
		require.NoError(t, ds.ReadEvidence(strings.NewReader(strings.Replace(records, key, "different", 1))))
		require.Nil(t, compare().Minutes)
	}
	ds.Runs[0].UpdatedAt = ds.Sampled[1].UpdatedAt
	require.Empty(t, Analyze(ds).Duplicates)
}

func TestRunTimingSeparatesQueueAndParallelExecution(t *testing.T) {
	ds := reuseFixture()
	start := ds.Sampled[1].RunStartedAt
	for i := range ds.Jobs[2] {
		j := &ds.Jobs[2][i]
		j.StartedAt, j.CompletedAt = start, start.Add(120*time.Second)
	}
	require.NoError(t, ds.ReadEvidence(strings.NewReader(`[{"job_id":21,"resource_wait_sec":8,"retry_passed_tests":["TestCheckout"]}]`)))
	r := Analyze(ds)
	timing := r.RunTimings[1]
	require.Equal(t, 30., *timing.QueueSec)
	require.Equal(t, 120., *timing.ElapsedSec)
	require.Equal(t, 240., *timing.JobSec)
	require.Equal(t, 8., *r.Observations[0].ResourceWaitSec)
	require.Equal(t, []string{"TestCheckout"}, r.Observations[0].RetryPassedTests)
	b, err := json.Marshal(Analyze(reuseFixture()).Observations)
	require.NoError(t, err)
	require.JSONEq(t, "[]", string(b))
	for _, input := range []string{`[{"job_id":21,"resource_wait_sec":121}]`, `[{"job_id":21,"role":"verification"}]`, `[{"job_id":21},{"job_id":21}]`, `[{"job_id":21,"unrecognized":true}]`, `[{"job_id":21,"role":"verification","scope":"unit","environment":"linux","step_number":0}]`} {
		require.Error(t, ds.ReadEvidence(strings.NewReader(input)))
	}
}

func TestReuseIsolatesSuccessfulStepInLargerPush(t *testing.T) {
	ds := reuseFixture()
	push := &ds.Jobs[2][1]
	push.Conclusion = "success"
	push.Labels = []string{"x64", "linux"}
	push.StartedAt = ds.Sampled[1].RunStartedAt
	push.CompletedAt = push.StartedAt.Add(5 * time.Minute)
	push.Steps = []Step{
		{Number: 1, Name: "unit", Conclusion: "success", StartedAt: push.StartedAt, CompletedAt: push.StartedAt.Add(time.Minute)},
		{Number: 2, Name: "integration", Conclusion: "success", StartedAt: push.StartedAt.Add(time.Minute), CompletedAt: push.CompletedAt},
	}
	const rows = `[{"job_id":11,"role":"verification","scope":"unit","environment":"go"},
 {"job_id":21,"role":"reuse"},
 {"job_id":22,"role":"verification","scope":"unit","environment":"go","step_number":1},
 {"job_id":23,"role":"push-only"}]`
	require.NoError(t, ds.ReadEvidence(strings.NewReader(rows)))
	r := Analyze(ds)
	d := r.Duplicates[0]
	require.Equal(t, "reuse", d.Jobs[0].Category)
	require.Equal(t, 60., d.Jobs[1].RepeatedSec)
	require.Equal(t, 1., *d.Minutes)
	require.Equal(t, "repeated-verification", r.Findings[0].Kind)
	require.Zero(t, r.Findings[0].MinutesPerDay, "do not extrapolate savings from a sampled pair")
	ds.Jobs[2] = append(ds.Jobs[2], Job{ID: 24, Name: "full-tests", RunAttempt: 1, Conclusion: "success", StartedAt: push.StartedAt, CompletedAt: push.CompletedAt})
	partial := Analyze(ds).Duplicates[0]
	require.Equal(t, "partial", partial.Estimate)
	require.Equal(t, 1., *partial.Minutes)
	ds.Jobs[2] = ds.Jobs[2][:3]
	push = &ds.Jobs[2][1]
	push.Steps[0].Conclusion = "skipped"
	require.Nil(t, Analyze(ds).Duplicates[0].Minutes)
	push.Steps[0].Conclusion = "success"
	ds.incomplete = map[int64]bool{1: true}
	require.Nil(t, Analyze(ds).Duplicates[0].Minutes)
}
