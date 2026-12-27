package ciadvice

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/cireport"
)

// UsageWindow records consumption, not billed money. Per-run values distinguish
// volume changes from changes to the amount of work per run.
type UsageWindow struct {
	Since         time.Time `json:"since"`
	Until         time.Time `json:"until"`
	Runs          int       `json:"runs"`
	Sampled       int       `json:"sampled"`
	Estimated     bool      `json:"estimated"`
	JobMinutes    float64   `json:"job_minutes"`
	PerRun        *float64  `json:"job_minutes_per_run"`
	ElapsedP90Sec *float64  `json:"elapsed_p90_sec"`
}

type WindowChange struct {
	Before        UsageWindow `json:"before"`
	Runs          int         `json:"runs_delta"`
	JobMinutes    float64     `json:"job_minutes_delta"`
	PerRun        *float64    `json:"job_minutes_per_run_delta"`
	ElapsedP90Sec *float64    `json:"elapsed_p90_sec_delta"`
}

func window(r cireport.Report) UsageWindow {
	w := UsageWindow{Since: r.Since, Until: r.Until, Runs: r.RunsListed, Sampled: r.RunsSampled,
		Estimated: r.Truncated || r.RunsListed != r.RunsSampled || r.Scale > 1, JobMinutes: r.Waste.TotalMinutes}
	if w.Runs > 0 {
		v := w.JobMinutes / float64(w.Runs)
		w.PerRun = &v
	}
	var elapsed []float64
	for _, t := range r.RunTimings {
		if t.JobSec == nil {
			w.Estimated = true
		}
		if t.ElapsedSec != nil {
			elapsed = append(elapsed, *t.ElapsedSec)
		}
	}
	if len(elapsed) > 0 {
		sort.Float64s(elapsed)
		w.ElapsedP90Sec = &elapsed[int(math.Ceil(float64(len(elapsed))*.9))-1]
	}
	return w
}

func diff(a, b *float64) *float64 {
	if a == nil || b == nil {
		return nil
	}
	v := *b - *a
	return &v
}

func Compare(before, after cireport.Report) (*WindowChange, error) {
	if !strings.EqualFold(before.Repo, after.Repo) || before.WorkflowFilter != after.WorkflowFilter {
		return nil, fmt.Errorf("CI comparisons require the same repository and workflow filter")
	}
	a, b := window(before), window(after)
	return &WindowChange{Before: a, Runs: b.Runs - a.Runs, JobMinutes: b.JobMinutes - a.JobMinutes, PerRun: diff(a.PerRun, b.PerRun), ElapsedP90Sec: diff(a.ElapsedP90Sec, b.ElapsedP90Sec)}, nil
}
