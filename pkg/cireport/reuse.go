package cireport

import (
	"slices"
	"strings"
)

// PushJobComparison describes an observed push job. RepeatedSec is a measured
// subset of Seconds, never a prediction of savings.
type PushJobComparison struct {
	JobID       int64   `json:"job_id"`
	Job         string  `json:"job"`
	Category    string  `json:"category"`
	Seconds     float64 `json:"seconds"`
	RepeatedSec float64 `json:"repeated_sec,omitempty"`
}

func latestJobs(run Run, jobs []Job) map[string][]Job {
	out := map[string][]Job{}
	for _, j := range jobs {
		if j.RunAttempt == run.RunAttempt && (j.RunID == 0 || j.RunID == run.ID) {
			out[j.Name] = append(out[j.Name], j)
		}
	}
	return out
}

func sameLabels(a, b []string) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	x, y := slices.Clone(a), slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)
	return strings.TrimSpace(x[0]) != "" && slices.Equal(x, y)
}

// If evidence names a step in a mixed job, only that successful step
// contributes. Never substitute the duration of the containing job.
func verificationSeconds(j Job, e JobEvidence) float64 {
	if e.Role != "verification" || j.Conclusion != "success" || j.RunSeconds() <= 0 {
		return 0
	}
	if e.StepNumber == nil {
		return j.RunSeconds()
	}
	var sec float64
	for _, s := range j.Steps {
		if s.Number != *e.StepNumber {
			continue
		}
		if sec != 0 || s.Conclusion != "success" || s.StartedAt.Before(j.StartedAt) || s.CompletedAt.After(j.CompletedAt) || !s.CompletedAt.After(s.StartedAt) {
			return 0
		}
		sec = s.CompletedAt.Sub(s.StartedAt).Seconds()
	}
	return sec
}

func (ds Dataset) repeated(pr, push Job) float64 {
	a, b := ds.evidence[pr.ID], ds.evidence[push.ID]
	if a.Scope != b.Scope || a.Environment != b.Environment || !sameLabels(pr.Labels, push.Labels) || verificationSeconds(pr, a) == 0 {
		return 0
	}
	return verificationSeconds(push, b)
}

func (ds Dataset) compareRuns(pr, push Run, tree string) Duplicate {
	d := Duplicate{Workflow: push.Name, PushRunID: push.ID, PRRunID: pr.ID, SHA: push.HeadSHA, Tree: tree, Jobs: []PushJobComparison{}, Estimate: "unknown"}
	prior, current := latestJobs(pr, ds.Jobs[pr.ID]), latestJobs(push, ds.Jobs[push.ID])
	complete := len(prior) > 0 && len(current) > 0 && !ds.incomplete[pr.ID] && !ds.incomplete[push.ID] &&
		pr.RunAttempt > 0 && push.RunAttempt > 0 && push.Conclusion == "success"
	var seconds float64
	var skipped, unknown bool
	for _, j := range ds.Jobs[push.ID] {
		if j.RunAttempt != push.RunAttempt || (j.RunID != 0 && j.RunID != push.ID) {
			continue
		}
		c := PushJobComparison{JobID: j.ID, Job: j.Name, Seconds: j.RunSeconds(), Category: "unknown"}
		matches := prior[j.Name]
		role := ds.evidence[j.ID].Role
		switch {
		case j.Conclusion == "skipped":
			c.Category, c.Seconds = "skipped", 0
			if len(matches) == 1 && matches[0].Conclusion == "success" && matches[0].RunSeconds() > 0 {
				skipped = true
			}
		case j.Conclusion != "success" || c.Seconds <= 0:
			c.Category = "incomplete"
			unknown = true
		case role == "reuse" || role == "push-only":
			c.Category = role
		case !complete || j.Name == "" || len(current[j.Name]) != 1:
			unknown = true
		case len(matches) == 0 && role == "":
			// A different name is an observation, not proof of a different scope.
			c.Category = "only-seen-on-push"
			unknown = true
		case len(matches) == 1:
			c.RepeatedSec = ds.repeated(matches[0], j)
			if c.RepeatedSec > 0 {
				c.Category = "repeated"
				seconds += c.RepeatedSec
			} else {
				unknown = true
			}
		default:
			unknown = true
		}
		d.Jobs = append(d.Jobs, c)
	}
	// Distinguish a skipped common job (observed zero) from missing data.
	if complete && (seconds > 0 || (skipped && !unknown)) {
		minutes := round3(seconds / 60)
		d.Minutes = &minutes
		d.Estimate = "observed"
		if unknown {
			d.Estimate = "partial"
		}
	}
	return d
}
