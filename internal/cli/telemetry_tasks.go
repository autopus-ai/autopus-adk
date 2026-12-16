package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/telemetry"
)

type taskUsageRow struct {
	Spec            string   `json:"spec_id"`
	Run             string   `json:"run_id"`
	Task            string   `json:"task_id"`
	Providers       []string `json:"providers"`
	Models          []string `json:"models"`
	Status          string   `json:"status"`
	Attempts        int      `json:"attempts"`
	Retries         *int     `json:"retries"`
	Seconds         *float64 `json:"seconds"`
	Tokens          *int64   `json:"tokens"`
	USD             *float64 `json:"cost_usd"`
	EstimatedTokens *int64   `json:"estimated_tokens"`
	EstimatedUSD    *float64 `json:"estimated_cost_usd"`
}

func newTelemetryTasksCmd() *cobra.Command {
	var dir, task, spec string
	var asJSON bool
	c := &cobra.Command{Use: "tasks", Short: "Summarize agent time, retries and recorded usage by task and run", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		events, err := telemetry.LoadAllEvents(dir)
		if err != nil {
			return err
		}
		tasks, err := taskUsage(events, spec, task)
		if err != nil {
			return err
		}
		out := c.OutOrStdout()
		if asJSON {
			return printJSON(out, map[string]any{"tasks": tasks})
		}
		if len(tasks) == 0 {
			fmt.Fprintln(out, "No agent runs recorded")
		}
		for _, r := range tasks {
			fmt.Fprintf(out, "%s/%s/%s %s providers=%s models=%s seconds=%s retries=%s tokens=%s cost_usd=%s estimated_tokens=%s estimated_cost_usd=%s\n",
				controlFree(r.Spec), controlFree(r.Run), controlFree(r.Task), controlFree(r.Status), taskUsageNames(r.Providers), taskUsageNames(r.Models), taskValue(r.Seconds), taskValue(r.Retries), taskValue(r.Tokens), taskValue(r.USD), taskValue(r.EstimatedTokens), taskValue(r.EstimatedUSD))
		}
		return nil
	}}
	c.Flags().StringVar(&dir, "dir", ".", "Project root")
	c.Flags().StringVar(&spec, "spec-id", "", "Filter by SPEC")
	c.Flags().StringVar(&task, "task", "", "Filter by task ID")
	c.Flags().BoolVar(&asJSON, "json", false, "Emit structured metrics")
	return c
}

func taskValue[T any](n *T) string {
	if n == nil {
		return "unknown"
	}
	return fmt.Sprint(*n)
}
func taskUsageNames(names []string) string {
	if len(names) == 0 {
		return "unknown"
	}
	return controlFree(strings.Join(names, ","))
}

type taskUsageKey struct{ spec, run, task string }

func taskUsage(events []telemetry.Event, spec, task string) ([]taskUsageRow, error) {
	groups := map[taskUsageKey][]telemetry.AgentRun{}
	seen := map[[2]string]string{}
	for _, event := range events {
		if event.Type != telemetry.EventTypeAgentRun {
			continue
		}
		var a telemetry.AgentRun
		if err := json.Unmarshal(event.Data, &a); err != nil {
			return nil, err
		}
		if a.TaskID == "" {
			a.TaskID = a.AgentName
		}
		if spec != "" && spec != a.SpecID || task != "" && task != a.TaskID {
			continue
		}
		if a.RunID != "" && a.CallID != "" {
			key := [2]string{a.RunID, a.CallID}
			normalized, _ := json.Marshal(a)
			if prev, ok := seen[key]; ok {
				if prev != string(normalized) {
					return nil, fmt.Errorf("conflicting agent call receipts")
				}
				continue
			}
			seen[key] = string(normalized)
		}
		key := taskUsageKey{a.SpecID, a.RunID, a.TaskID}
		groups[key] = append(groups[key], a)
	}
	rows := make([]taskUsageRow, 0, len(groups))
	for key, group := range groups {
		row, err := summarizeTask(key, group)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Spec != b.Spec {
			return a.Spec < b.Spec
		}
		if a.Task != b.Task {
			return a.Task < b.Task
		}
		return a.Run < b.Run
	})
	return rows, nil
}

func summarizeTask(k taskUsageKey, group []telemetry.AgentRun) (taskUsageRow, error) {
	row := taskUsageRow{Spec: k.spec, Run: k.run, Task: k.task}
	providers, models := map[string]bool{}, map[string]bool{}
	var usage []telemetry.UsageEnvelope
	var duration time.Duration
	var estimated int64
	complete, timed, estimates := true, true, true
	for _, a := range group {
		row.Status = a.Status
		providers[a.Provider], models[a.Model] = true, true
		if a.Attempt > 0 {
			row.Attempts = max(row.Attempts, a.Attempt)
			retries := row.Attempts - 1
			row.Retries = &retries
		}
		elapsed := a.Duration
		if elapsed == 0 && !a.StartTime.IsZero() {
			elapsed = a.EndTime.Sub(a.StartTime)
		}
		if elapsed <= 0 {
			timed = false
		} else {
			duration += elapsed
		}
		if len(a.Usage) == 0 {
			complete = false
		}
		if a.EstimatedTokens <= 0 {
			estimates = false
		} else {
			estimated += int64(a.EstimatedTokens)
		}
		for _, u := range a.Usage {
			if err := telemetry.ValidateUsageEnvelope(u); err != nil {
				return row, err
			}
			providers[u.Provider], models[u.Model] = true, true
			usage = append(usage, u)
		}
	}
	if timed {
		seconds := duration.Seconds()
		row.Seconds = &seconds
	}
	if estimates {
		row.EstimatedTokens = &estimated
	}
	for name := range providers {
		if name != "" {
			row.Providers = append(row.Providers, name)
		}
	}
	for name := range models {
		if name != "" {
			row.Models = append(row.Models, name)
		}
	}
	sort.Strings(row.Providers)
	sort.Strings(row.Models)
	if complete {
		total := telemetry.AggregateUsage(usage)
		if total.UnavailableReason == telemetry.UsageReasonDuplicateCallConflict {
			return row, fmt.Errorf("conflicting task usage")
		}
		row.Tokens, row.USD = total.RawTotalTokens, total.ActualCostUSD
		if total.EstimatedTotalTokens != nil {
			row.EstimatedTokens = total.EstimatedTotalTokens
		}
		row.EstimatedUSD = total.EstimatedCostUSD
		// Partial per-call prices are not the task total.
		for _, u := range usage {
			if u.ActualCostUSD == nil {
				row.USD = nil
			}
			if u.EstimatedCostUSD == nil {
				row.EstimatedUSD = nil
			}
			if u.EstimatedTotalTokens == nil && !estimates {
				row.EstimatedTokens = nil
			}
		}
	}
	return row, nil
}
