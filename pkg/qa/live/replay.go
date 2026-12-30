package live

import (
	"context"
	"fmt"

	"github.com/insajin/autopus-adk/pkg/qa/loop"
	"github.com/insajin/autopus-adk/pkg/qa/run"
	"github.com/insajin/autopus-adk/pkg/qa/scenario"
	"github.com/insajin/autopus-adk/pkg/qa/triage"
)

func (o Options) replay(ctx context.Context, sc scenario.Scenario, item *FlowResult) {
	item.Status = "blocked"
	item.Reason = ""
	item.Steps = 0
	item.ConsoleErrors, item.FailedRequests = 0, 0
	screen := sc.Screens[0]
	s, err := start(ctx, o.ProjectDir, sc.Origin, screen.Path)
	if err != nil {
		item.Reason = err.Error()
		return
	}
	defer s.close()
	for i, step := range screen.Steps {
		item.ConsoleErrors, item.FailedRequests = s.current.Console, s.current.Network
		if err = s.perform(step); err != nil {
			item.Reason = fmt.Sprintf("step %d: %v", i+1, err)
			if s.current.Assertion && step.Action() == "" {
				expected, _ := wire(step)
				item.Status = "failed"
				item.Reason += fmt.Sprintf(" expected %s", expected)
			}
			return
		}
		item.Steps++
	}
	item.ConsoleErrors, item.FailedRequests = s.current.Console, s.current.Network
	item.Status = "passed"
}

func (o Options) execute(ctx context.Context, r *Report, flows []scenario.Scenario) error {
	var reproduced bool
	runCases := func(opts run.Options) (run.Result, error) {
		reproduced = false
		result := run.Result{RunID: r.RunID, Status: "passed"}
		for i, flow := range flows {
			if opts.JourneyID != "" && opts.JourneyID != flow.ID {
				continue
			}
			item := r.Cases[i]
			o.replay(ctx, flow, &item)
			// A diagnostic rerun never replaces the full-suite verdict.
			if opts.JourneyID == "" {
				r.Cases[i] = item
			} else {
				reproduced = item.Status == "failed" && item.Reason == r.Cases[i].Reason
			}
			if item.Status != "passed" {
				result.Status = "failed"
			}
			result.AdapterResults = append(result.AdapterResults, run.AdapterResult{Adapter: "playwright", JourneyID: item.ID, Status: item.Status, FailureSummary: item.AC + " " + item.Title + " (" + item.File + "): " + item.Reason})
		}
		return result, nil
	}
	var err error
	if o.CheckOnly {
		_, err = runCases(run.Options{})
	} else {
		var lr loop.Report
		lr, err = loop.Run(ctx, loop.Options{ProjectDir: o.ProjectDir, Lane: "live-browser", Agent: o.Agent, MaxIterations: o.MaxIterations, AgentTimeout: o.Timeout}, loop.Deps{
			Run: runCases, Agent: o.Runner.Run, Classify: func(in triage.Input) triage.Verdict {
				// Only a failed matcher is a product failure. A lost locator, missing
				// browser or failed startup is blocked and cannot authorize a repair.
				if in.Status == "failed" && in.RerunPassed != nil && !*in.RerunPassed {
					if !reproduced {
						return triage.Verdict{JourneyID: in.JourneyID, Class: triage.ClassUnknown, Signal: "same browser assertion did not reproduce"}
					}
					return triage.Verdict{JourneyID: in.JourneyID, Class: triage.ClassProductDefect, Signal: "live browser assertion failed"}
				}
				return triage.Classify(in)
			},
		})
		r.Loop = &lr
	}
	for _, item := range r.Cases {
		if item.Status == "passed" {
			r.Passed++
		}
	}
	if err == nil && r.Passed != r.Total {
		return fmt.Errorf("browser replay passed %d/%d", r.Passed, r.Total)
	}
	return err
}
