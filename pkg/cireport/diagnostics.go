package cireport

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// CacheTrial is a matched pair supplied by the project. A cache hit alone
// says nothing about the time to recreate the same outputs.
type CacheTrial struct {
	Name       string   `json:"name"`
	RestoreSec *float64 `json:"restore_sec"`
	RebuildSec *float64 `json:"rebuild_sec"`
}

func (e JobEvidence) validateTimings() error {
	for _, tasks := range []map[string]*float64{e.PackageSeconds, e.TestSeconds} {
		for name, sec := range tasks {
			if strings.TrimSpace(name) == "" || sec == nil || *sec < 0 {
				return fmt.Errorf("each task needs a name and nonnegative seconds")
			}
		}
	}
	for _, trial := range e.CacheTrials {
		if strings.TrimSpace(trial.Name) == "" || trial.RestoreSec == nil || trial.RebuildSec == nil || *trial.RestoreSec < 0 || *trial.RebuildSec < 0 {
			return fmt.Errorf("each cache trial needs a name, restore_sec and rebuild_sec for the same inputs")
		}
	}
	return nil
}

type CacheComparison struct {
	JobID int64 `json:"job_id"`
	CacheTrial
	DeltaSec float64 `json:"delta_sec"` // restore - rebuild
	Faster   string  `json:"faster"`
}

type TaskTiming struct {
	JobID   int64   `json:"job_id"`
	Kind    string  `json:"kind"`
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
}

// Workloads are kept at job granularity. A test may be part of a measured
// package, and tasks may overlap. No totals are inferred from these rows.
func (r *Report) workloadTimings() {
	r.CacheComparisons = []CacheComparison{}
	r.TaskTimings = []TaskTiming{}
	for _, row := range r.Observations {
		for _, trial := range row.CacheTrials {
			delta := *trial.RestoreSec - *trial.RebuildSec
			faster := "equal"
			if delta > 0 {
				faster = "rebuild"
			} else if delta < 0 {
				faster = "restore"
			}
			r.CacheComparisons = append(r.CacheComparisons, CacheComparison{row.JobID, trial, delta, faster})
		}
		for name, sec := range row.PackageSeconds {
			r.TaskTimings = append(r.TaskTimings, TaskTiming{row.JobID, "package", name, *sec})
		}
		for name, sec := range row.TestSeconds {
			r.TaskTimings = append(r.TaskTimings, TaskTiming{row.JobID, "test", name, *sec})
		}
	}
	sort.SliceStable(r.CacheComparisons, func(i, j int) bool {
		return r.CacheComparisons[i].DeltaSec > r.CacheComparisons[j].DeltaSec
	})
	sort.Slice(r.TaskTimings, func(i, j int) bool {
		a, b := r.TaskTimings[i], r.TaskTimings[j]
		if a.Seconds != b.Seconds {
			return a.Seconds > b.Seconds
		}
		if a.JobID != b.JobID {
			return a.JobID < b.JobID
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Name < b.Name
	})
}

// Setup names are hints. Identical labels can still use different inputs.
var setupName = regexp.MustCompile(`(?i)^(run actions/(checkout|setup-[a-z0-9_-]+|cache)(/restore)?@|set ?up\b|install\b|bootstrap\b|restore\b|prefetch\b|download dependencies\b|plan (the )?.*shard\b)`)

type RepeatedSetup struct {
	RunID    int64   `json:"run_id"`
	Step     string  `json:"step"`
	Jobs     int     `json:"jobs"`
	Count    int     `json:"count"`
	Seconds  float64 `json:"seconds"`
	JobShare float64 `json:"job_share"`
}

// setupRows compares labels only within the same successful attempt. Even
// short setup steps count. Share uses runner time, not elapsed wall time.
func setupRows(ds Dataset) []RepeatedSetup {
	out := []RepeatedSetup{}
	for _, run := range ds.Sampled {
		if ds.incomplete[run.ID] || run.Conclusion != "success" {
			continue
		}
		rows := map[string]*RepeatedSetup{}
		var total float64
		for _, j := range ds.Jobs[run.ID] {
			if j.RunAttempt != run.RunAttempt || j.Conclusion != "success" || j.RunSeconds() <= 0 {
				continue
			}
			total += j.RunSeconds()
			seen := map[string]bool{}
			for _, s := range j.Steps {
				if s.Conclusion != "success" || !setupName.MatchString(s.Name) || s.StartedAt.Before(j.StartedAt) || s.CompletedAt.After(j.CompletedAt) || !s.CompletedAt.After(s.StartedAt) {
					continue
				}
				row := rows[s.Name]
				if row == nil {
					row = &RepeatedSetup{RunID: run.ID, Step: s.Name}
					rows[s.Name] = row
				}
				if !seen[s.Name] {
					row.Jobs++
					seen[s.Name] = true
				}
				row.Count++
				row.Seconds += s.CompletedAt.Sub(s.StartedAt).Seconds()
			}
		}
		for _, row := range rows {
			if row.Jobs >= 2 {
				row.JobShare = round3(row.Seconds / total)
				out = append(out, *row)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Seconds != b.Seconds {
			return a.Seconds > b.Seconds
		}
		if a.RunID != b.RunID {
			return a.RunID < b.RunID
		}
		return a.Step < b.Step
	})
	return out
}

// diagnosticFindings highlights one investigation per dimension. None of
// these values is extrapolated into a daily saving.
func diagnosticFindings(r *Report) []Finding {
	var out []Finding
	add := func(kind, title, evidence string) {
		out = append(out, Finding{Severity: SeverityLow, Kind: kind, Title: title, Evidence: evidence})
	}
	if trial := r.CacheComparisons; len(trial) > 0 && trial[0].DeltaSec > 0 {
		c := trial[0]
		add("cache-restore", c.Name+" restored more slowly than a rebuild", fmt.Sprintf("job %d: restore %gs minus rebuild %gs = %.3gs measured on paired inputs", c.JobID, *c.RestoreSec, *c.RebuildSec, c.DeltaSec))
	}
	if len(r.RepeatedSetup) > 0 {
		s := r.RepeatedSetup[0]
		add("repeated-setup", s.Step+" repeated across jobs", fmt.Sprintf("run %d: %d executions in %d jobs, %gs of runner time (%.1f%%), inputs may differ", s.RunID, s.Count, s.Jobs, s.Seconds, s.JobShare*100))
	}
	var widest ShardTiming
	for _, s := range r.ShardStats {
		if s.SpreadSec > widest.SpreadSec {
			widest = s
		}
	}
	if widest.SpreadSec > 0 {
		add("shard-imbalance", widest.Group+" has uneven shard runtimes", fmt.Sprintf("run %d: %s slowest, %.1fs between fastest and slowest; %.1fs total job time", widest.RunID, widest.Slowest, widest.SpreadSec, widest.JobSec))
	}
	if len(r.TaskTimings) > 0 {
		t := r.TaskTimings[0]
		add("task-timing", t.Name+" is the longest reported "+t.Kind, fmt.Sprintf("job %d: %gs measured, overlapping times must not be added", t.JobID, t.Seconds))
	}
	if f, ok := criticalFinding(r.CriticalPaths); ok {
		out = append(out, f)
	}
	return out
}
