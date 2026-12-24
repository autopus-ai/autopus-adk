package cireport

import (
	"fmt"
	"sort"
	"strings"
)

// StepStat is one step of one job over the sampled attempts that passed.
type StepStat struct {
	Workflow      string  `json:"workflow"`
	Job           string  `json:"job"`
	Step          string  `json:"step"`
	Count         int     `json:"count"`
	MedianSec     float64 `json:"median_sec"`
	P90Sec        float64 `json:"p90_sec"`
	MinutesPerDay float64 `json:"minutes_per_day"`
	// JobShare is the step's part of the time its job spent in all steps.
	JobShare float64 `json:"job_share"`
}

// Step finding thresholds.
const (
	minStepStatSec     = 30  // shorter steps are left out of the table
	slowStepFindingSec = 300 // a step with a median under 5 minutes is not "slow"
	slowStepShare      = 0.4 // ... nor one under 40% of its job
	slowStepFindings   = 3
)

// stepStats measures the steps of jobs that succeeded: a failed job stops
// early, so its steps would read as faster than they are.
func stepStats(ds Dataset) []StepStat {
	type jobKey [2]string
	type key struct {
		job  jobKey
		step string
	}
	times, sums, jobSums := map[key][]float64{}, map[key]float64{}, map[jobKey]float64{}
	for _, run := range ds.Sampled {
		for _, j := range ds.Jobs[run.ID] {
			if j.Conclusion != "success" {
				continue
			}
			job := jobKey{run.Name, j.Name}
			for _, s := range j.Steps {
				if s.Conclusion == "skipped" || s.StartedAt.IsZero() || !s.CompletedAt.After(s.StartedAt) {
					continue
				}
				sec, k := s.CompletedAt.Sub(s.StartedAt).Seconds(), key{job, s.Name}
				times[k] = append(times[k], sec)
				sums[k] += sec
				jobSums[job] += sec
			}
		}
	}
	scale, days := max(ds.Scale, 1), ds.Days()
	out := []StepStat{}
	for k, t := range times {
		if percentile(t, 0.9) < minStepStatSec {
			continue
		}
		out = append(out, StepStat{Workflow: k.job[0], Job: k.job[1], Step: k.step, Count: len(t), MedianSec: percentile(t, 0.5),
			P90Sec: percentile(t, 0.9), MinutesPerDay: round3(sums[k] / 60 * scale / days), JobShare: round3(sums[k] / jobSums[k.job])})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].MinutesPerDay != out[j].MinutesPerDay {
			return out[i].MinutesPerDay > out[j].MinutesPerDay
		}
		return out[i].label() < out[j].label()
	})
	return out
}

func (s StepStat) label() string { return strings.Join([]string{s.Workflow, s.Job, s.Step}, " / ") }

// slowSteps names the steps that dominate a long job.
func slowSteps(r *Report) []Finding {
	var out []Finding
	for _, s := range r.StepStats {
		if s.MedianSec < slowStepFindingSec || s.JobShare < slowStepShare || len(out) == slowStepFindings {
			continue
		}
		out = append(out, Finding{Severity: SeverityMedium, Kind: "slow-step", Title: s.label() + " takes most of its job",
			Evidence: fmt.Sprintf("median %.1f min, p90 %.1f min over %d jobs, %.0f%% of the job", s.MedianSec/60, s.P90Sec/60,
				s.Count, 100*s.JobShare), MinutesPerDay: s.MinutesPerDay})
	}
	return out
}

// proposals say what to try for each kind of finding. They are starting
// points to measure, not edits: the report never changes a workflow.
var proposals = map[string]string{
	"slow-step": "Time the parts of this step first (setup, compile, each package). If a database is prepared for every package, " +
		"load a schema snapshot or clone a template database instead of replaying migrations. Then split the slowest packages into " +
		"shards, on another machine when the runner shares one with other work.",
	"slow-job":                              "Move independent steps into jobs that run at the same time, and skip the job when the change cannot affect it.",
	"queue":                                 "Add a runner for this label or move light jobs to another one; faster steps will not help while the job waits.",
	"discarded":                             "Fix the failures that repeat, and cancel runs a newer push replaced.",
	"duplicate-push":                        "Skip the push run when a pull request run passed the same git tree; compare tree hashes, not commit ids.",
	"superseded-pr":                         "Set concurrency with cancel-in-progress for pull_request events.",
	"runner-imbalance":                      "Spread the labels: let light jobs run on the idle runner.",
	"runner-saturated":                      "Add a runner, or keep developer sessions and CI on different machines.",
	"lint:missing-timeout":                  "Set timeout-minutes to about twice the job's p90.",
	"lint:pr-no-concurrency":                "Add a concurrency group keyed on the pull request number, cancelling only for pull_request.",
	"lint:concurrency-cancels-other-events": "Key the group on the pull request number, and use the run id for other events.",
	"lint:self-hosted-fork-pr":              "Move the job to a GitHub-hosted runner, or guard it with a check on the head repository.",
	"lint:shared-release-label":             "Give release jobs a runner label no pull request job uses.",
	"lint:prt-checkout-head":                "Run the pull request's code under pull_request, without secrets.",
}

func proposal(kind string) string {
	if p, ok := proposals[kind]; ok {
		return p
	}
	return "Change the setting the evidence names, then measure again."
}
