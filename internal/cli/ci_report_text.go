package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/insajin/autopus-adk/pkg/cireport"
)

// ciTableRows bounds the text tables; --json carries every row.
const ciTableRows = 10

func writeCIReportText(w io.Writer, r cireport.Report) {
	line := func(format string, args ...any) { fmt.Fprintln(w, terminalSafe(fmt.Sprintf(format, args...))) }
	line("ci report: %s, %s..%s (%.1f days)", r.Repo, r.Since.Format("2006-01-02"), r.Until.Format("2006-01-02"), r.Days)
	line("sample: %d of %d runs (scale x%.2f), %d jobs, %d API requests", r.RunsSampled, r.RunsListed, r.Scale, r.Jobs, r.Requests)
	for _, n := range r.Notes {
		line("note: %s", n)
	}
	line("findings:")
	if len(r.Findings) == 0 {
		line("  none")
	}
	for _, f := range r.Findings {
		perDay := ""
		if f.MinutesPerDay > 0 {
			perDay = fmt.Sprintf(" [%.1f min/day]", f.MinutesPerDay)
		}
		line("  %d. [%s] %s: %s%s", f.Rank, f.Severity, f.Title, f.Evidence, perDay)
		line("     proposal: %s", f.Proposal)
	}
	writeCIDiagnostics(line, r)
	writeCIComparison(line, r)
	line("jobs (run and queue in minutes, by minutes/day):")
	for i, j := range r.JobStats {
		if i == ciTableRows {
			line("  ... %d more in --json", len(r.JobStats)-i)
			break
		}
		line("  %s / %s: n=%d run median %.1f p90 %.1f, queue median %.1f p90 %.1f, %.1f min/day",
			j.Workflow, j.Job, j.Count, j.RunMedianSec/60, j.RunP90Sec/60, j.QueueMedianSec/60, j.QueueP90Sec/60, j.MinutesPerDay)
	}
	line("steps (run in minutes, by minutes/day):")
	for i, s := range r.StepStats {
		if i == ciTableRows {
			line("  ... %d more in --json", len(r.StepStats)-i)
			break
		}
		line("  %s #%d / %s / %s: n=%d p50 %.1f p90 %.1f, %.0f%% of the job", s.Workflow, s.WorkflowID, s.Job, s.Step, s.Count,
			s.MedianSec/60, s.P90Sec/60, 100*s.JobShare)
	}
	line("runs end to end (minutes):")
	for _, e := range r.EventStats {
		line("  %s: n=%d median %.1f p90 %.1f", e.Event, e.Runs, e.MedianSec/60, e.P90Sec/60)
	}
	line("runners (busy minutes/day):")
	for i, rs := range r.Runners {
		if i == ciTableRows {
			line("  ... %d more in --json", len(r.Runners)-i)
			break
		}
		if rs.SelfHosted {
			line("  %s (self-hosted): %d jobs, %.1f min/day, busy %.1f%% of the day", rs.Runner, rs.Jobs, rs.BusyMinutesPerDay, 100*rs.Utilisation)
		} else {
			line("  %s: %d jobs, %.1f min/day", rs.Runner, rs.Jobs, rs.BusyMinutesPerDay)
		}
	}
	line("conclusions:")
	for _, c := range r.Conclusions {
		line("  %s: %d jobs, %.1f min", c.Conclusion, c.Jobs, c.Minutes)
	}
}

func writeCIComparison(line func(string, ...any), r cireport.Report) {
	sec := func(n *float64) string {
		if n == nil {
			return "unknown"
		}
		return fmt.Sprintf("%gs", *n)
	}
	if len(r.Duplicates) > 0 {
		line("same-tree reuse candidates (observed costs only, savings unknown):")
		for i, d := range r.Duplicates {
			if i == ciTableRows {
				line("  ... more candidates in --json")
				break
			}
			cost := "unknown"
			if d.Minutes != nil {
				cost = fmt.Sprintf("%.3f job min (%s)", *d.Minutes, d.Estimate)
			}
			line("  %s PR run %d -> push %d, repeated verification: %s", d.Workflow, d.PRRunID, d.PushRunID, cost)
			for k, j := range d.Jobs {
				if k == ciTableRows {
					line("    ... more jobs in --json")
					break
				}
				line("    %s #%d %s: %gs", j.Category, j.JobID, j.Job, j.Seconds)
			}
		}
	}
	line("runs (latest attempt, queue / elapsed / summed job time):")
	for i, t := range r.RunTimings {
		if i == ciTableRows {
			line("  ... more runs in --json")
			break
		}
		line("  %s %d.%d: %s / %s / %s", t.Event, t.RunID, t.Attempt, sec(t.QueueSec), sec(t.ElapsedSec), sec(t.JobSec))
	}
	line("job observations (resource waits and tests passing on retry are unknown unless recorded):")
	for i, o := range r.Observations {
		if i == ciTableRows {
			line("  ... more observations in --json")
			break
		}
		tests := "unknown"
		if o.RetryPassedTests != nil {
			tests = fmt.Sprintf("%d %s", len(o.RetryPassedTests), strings.Join(o.RetryPassedTests, ", "))
		}
		line("  job %d: resource wait %s, passed on retry: %s", o.JobID, sec(o.ResourceWaitSec), tests)
	}
}

func writeCIDiagnostics(line func(string, ...any), r cireport.Report) {
	line("critical paths (observed completion order, successful first attempts):")
	if len(r.CriticalPaths) == 0 {
		line("  unavailable without matched workflow definitions and complete successful jobs")
	}
	for i, p := range r.CriticalPaths {
		if i == ciTableRows {
			line("  ... more paths in --json")
			break
		}
		line("  %s %s %d: %s, %gs active / %gs elapsed", p.Workflow, p.Event, p.RunID, strings.Join(p.Jobs, " -> "), p.RunSec, p.ElapsedSec)
		for _, gate := range p.Gates {
			if gate.LeadSec != nil {
				line("    %s: last %s, %.1fs after next latest", gate.Job, gate.Last, *gate.LeadSec)
			}
		}
	}
	if len(r.RepeatedSetup) > 0 {
		line("repeated setup labels (runner time, not savings):")
		for i, s := range r.RepeatedSetup {
			if i == ciTableRows {
				line("  ... more setup in --json")
				break
			}
			line("  run %d %s: %d executions in %d jobs, %gs (%.1f%%)", s.RunID, s.Step, s.Count, s.Jobs, s.Seconds, 100*s.JobShare)
		}
	}
	if len(r.ShardStats) > 0 {
		line("shards (per run):")
		for i, s := range r.ShardStats {
			if i == ciTableRows {
				line("  ... more shards in --json")
				break
			}
			line("  run %d %s: slowest %s (%gs), spread %gs, sum %gs", s.RunID, s.Group, s.Slowest, s.Durations[s.Slowest], s.SpreadSec, s.JobSec)
		}
	}
	line("cache comparisons (restore minus rebuild):")
	if len(r.CacheComparisons) == 0 {
		line("  unknown without paired cache_trials in --job-evidence")
	}
	for i, c := range r.CacheComparisons {
		if i == ciTableRows {
			line("  ... more comparisons in --json")
			break
		}
		line("  job %d %s: %gs restore, %gs rebuild, delta %.3gs, faster: %s", c.JobID, c.Name, *c.RestoreSec, *c.RebuildSec, c.DeltaSec, c.Faster)
	}
	line("package/test times (not additive):")
	if len(r.TaskTimings) == 0 {
		line("  unknown without package_seconds or test_seconds in --job-evidence")
	}
	for i, t := range r.TaskTimings {
		if i == ciTableRows {
			line("  ... more timings in --json")
			break
		}
		line("  job %d %s %s: %gs", t.JobID, t.Kind, t.Name, t.Seconds)
	}
}
