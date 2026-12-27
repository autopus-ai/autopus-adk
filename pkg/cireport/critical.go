package cireport

import (
	"fmt"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// ObservedPath follows the latest finish back through the last completed
// prerequisite at each gate. Its job seconds exclude scheduling gaps.
type ObservedPath struct {
	WorkflowID int64              `json:"workflow_id"`
	RunID      int64              `json:"run_id"`
	Workflow   string             `json:"workflow"`
	Event      string             `json:"event"`
	Jobs       []string           `json:"jobs"`
	RunSec     float64            `json:"run_sec"`
	ElapsedSec float64            `json:"elapsed_sec"`
	Durations  map[string]float64 `json:"durations_sec"`
	Gates      []GateTiming       `json:"gates"`
}

type GateTiming struct {
	Job     string   `json:"job"`
	Needs   []string `json:"needs"`
	Last    string   `json:"last"`
	LeadSec *float64 `json:"lead_sec"`
}

type ShardTiming struct {
	RunID     int64              `json:"run_id"`
	Group     string             `json:"group"`
	Durations map[string]float64 `json:"durations_sec"`
	Slowest   string             `json:"slowest"`
	SpreadSec float64            `json:"spread_sec"`
	JobSec    float64            `json:"job_sec"`
}

// Only expand a single static matrix axis. Arbitrary expressions, include,
// exclude and ambiguous display names cannot prove a dependency.
func (j wfJob) names() ([]string, bool) {
	name := j.name
	if name == "" {
		name = j.id
	}
	if j.matrix == nil {
		if strings.Contains(name, "${{") {
			return nil, false
		}
		return []string{name}, false
	}
	if j.matrix.Kind != yaml.MappingNode || len(j.matrix.Content) != 2 {
		return nil, false
	}
	axis, values := j.matrix.Content[0].Value, j.matrix.Content[1]
	if axis == "include" || axis == "exclude" || values.Kind != yaml.SequenceNode || len(values.Content) > 256 {
		return nil, false
	}
	names := []string{}
	for i, value := range values.Content {
		if value.Kind != yaml.ScalarNode || strings.Contains(value.Value, "${{") {
			return nil, false
		}
		label := j.id + " (" + value.Value + ")"
		if j.name != "" {
			label = expression.ReplaceAllStringFunc(j.name, func(raw string) string {
				switch strings.TrimSpace(raw[3 : len(raw)-2]) {
				case "matrix." + axis:
					return value.Value
				case "strategy.job-total":
					return strconv.Itoa(len(values.Content))
				case "strategy.job-index":
					return strconv.Itoa(i)
				default:
					return raw
				}
			})
		}
		if strings.Contains(label, "${{") {
			return nil, false
		}
		names = append(names, label)
	}
	return names, axis == "shard" || axis == "shards"
}

func shardTiming(runID int64, id string, jobs []Job) ShardTiming {
	row := ShardTiming{RunID: runID, Group: id, Slowest: jobs[0].Name, Durations: map[string]float64{}}
	fastest := jobs[0].RunSeconds()
	for _, j := range jobs {
		sec := j.RunSeconds()
		row.JobSec += sec
		if sec > row.Durations[row.Slowest] {
			row.Slowest = j.Name
		}
		row.Durations[j.Name] = sec
		fastest = min(fastest, sec)
	}
	row.SpreadSec = row.Durations[row.Slowest] - fastest
	return row
}

// Match the whole workflow before reporting any graph-derived measurements.
// A newer definition may be missing jobs that existed on an older run.
func (w *workflow) trace(run Run, jobs []Job) (ObservedPath, []ShardTiming, bool) {
	out := ObservedPath{RunID: run.ID, WorkflowID: run.WorkflowID, Workflow: run.Name, Event: run.Event, Durations: map[string]float64{}, Gates: []GateTiming{}}
	latest := latestJobs(run, jobs)
	groups := map[string][]Job{}
	var shards []ShardTiming
	var terminal Job
	for _, def := range w.jobs {
		names, sharded := def.names()
		if len(names) == 0 {
			return out, nil, false
		}
		for _, name := range names {
			list := latest[name]
			if len(list) != 1 {
				return out, nil, false
			}
			delete(latest, name)
			j := list[0]
			if j.Conclusion != "success" || j.StartedAt.IsZero() || j.CompletedAt.Before(j.StartedAt) || j.StartedAt.Before(run.RunStartedAt) {
				return out, nil, false
			}
			groups[def.id] = append(groups[def.id], j)
			out.Durations[j.Name] = j.RunSeconds()
			if j.CompletedAt.After(terminal.CompletedAt) {
				terminal = j
			}
		}
		if sharded && len(names) > 1 {
			shards = append(shards, shardTiming(run.ID, def.id, groups[def.id]))
		}
	}
	if len(latest) > 0 || terminal.Name == "" {
		return out, nil, false
	}
	prev := map[string]string{}
	for _, def := range w.jobs {
		if len(def.needs) == 0 {
			continue
		}
		var deps []Job
		for _, id := range def.needs {
			if len(groups[id]) == 0 {
				return out, nil, false
			}
			deps = append(deps, groups[id]...)
		}
		sort.SliceStable(deps, func(i, j int) bool { return deps[i].CompletedAt.After(deps[j].CompletedAt) })
		gate := GateTiming{Last: deps[0].Name}
		for _, dep := range deps {
			gate.Needs = append(gate.Needs, dep.Name)
		}
		if len(deps) > 1 {
			lead := deps[0].CompletedAt.Sub(deps[1].CompletedAt).Seconds()
			gate.LeadSec = &lead
		}
		for _, target := range groups[def.id] {
			if target.StartedAt.Before(deps[0].CompletedAt) {
				return out, nil, false
			}
			gate.Job = target.Name
			out.Gates = append(out.Gates, gate)
			prev[target.Name] = gate.Last
		}
	}
	out.ElapsedSec = terminal.CompletedAt.Sub(run.RunStartedAt).Seconds()
	for name := terminal.Name; name != ""; name = prev[name] {
		if len(out.Jobs) >= len(out.Durations) {
			return out, nil, false
		}
		out.Jobs = append(out.Jobs, name)
		out.RunSec += out.Durations[name]
	}
	slices.Reverse(out.Jobs)
	return out, shards, true
}

// InspectWorkflows uses the same parsed definitions as workflow lint.
// Restrict paths to successful first attempts: later attempts can reuse
// earlier jobs whose scheduling relationship is no longer observable.
func (r *Report) InspectWorkflows(ds Dataset, files map[string][]byte, public *bool) {
	r.CriticalPaths = []ObservedPath{}
	r.ShardStats = []ShardTiming{}
	lint, problems, parsed := inspectWorkflows(files, public)
	for _, p := range problems {
		r.Notes = append(r.Notes, "workflow not parsed: "+p)
	}
	var omitted int
	for _, run := range ds.Sampled {
		if run.Conclusion != "success" || run.RunAttempt != 1 {
			continue
		}
		wf := parsed[path.Base(run.Path)]
		if wf == nil || run.RunStartedAt.IsZero() || ds.incomplete[run.ID] {
			omitted++
			continue
		}
		obs, shards, ok := wf.trace(run, ds.Jobs[run.ID])
		if !ok {
			omitted++
			continue
		}
		r.CriticalPaths = append(r.CriticalPaths, obs)
		r.ShardStats = append(r.ShardStats, shards...)
	}
	if omitted > 0 {
		r.Notes = append(r.Notes, fmt.Sprintf("critical path unavailable for %d successful first attempts: incomplete timings or workflow did not match", omitted))
	}
	if len(r.CriticalPaths) > 0 {
		r.Notes = append(r.Notes, "observed paths use the supplied workflow definitions and job completion order, not branch protection or predicted savings")
	}
	r.WithLint(lint)
}

// Count unique last finishers at joins along the observed terminal chain.
// A tie does not single out either job as a bottleneck.
func criticalFinding(paths []ObservedPath) (Finding, bool) {
	type key struct {
		workflowID                  int64
		workflow, event, gate, last string
	}
	leads := map[key][]float64{}
	var top key
	for _, p := range paths {
		for _, g := range p.Gates {
			if g.LeadSec == nil || *g.LeadSec <= 0 || !slices.Contains(p.Jobs, g.Job) {
				continue
			}
			k := key{p.WorkflowID, p.Workflow, p.Event, g.Job, g.Last}
			leads[k] = append(leads[k], *g.LeadSec)
			if len(leads[k]) > len(leads[top]) {
				top = k
			}
		}
	}
	t := leads[top]
	if len(t) == 0 {
		return Finding{}, false
	}
	return Finding{
		Kind: "critical-gate", Severity: SeverityMedium,
		Title:    fmt.Sprintf("%s / %s waited on %s", top.workflow, top.gate, top.last),
		Evidence: fmt.Sprintf("%d %s critical paths, median %.1fs after the next latest prerequisite; not a savings estimate", len(t), top.event, percentile(t, 0.5)),
	}, true
}
