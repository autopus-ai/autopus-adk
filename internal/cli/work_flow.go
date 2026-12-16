package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/workstate"
	"github.com/spf13/cobra"
)

func newWorkCmd() *cobra.Command {
	var opts flowOptions
	cmd := &cobra.Command{Use: "work", Short: "Coordinate path claims and schedule independent read-only work"}
	opts.bind(cmd)
	cmd.AddCommand(
		newWorkAction("status", &opts),
		newWorkAction("graph", &opts),
		newWorkAction("conflicts", &opts),
		newWorkAction("claim", &opts),
		newWorkAction("release", &opts),
		newWorkAction("run", &opts),
	)
	return cmd
}

func newWorkAction(name string, opts *flowOptions) *cobra.Command {
	var paths, after []string
	var request string
	var complete bool
	var jobs int
	var options workstate.RunOptions
	sub := &cobra.Command{Use: name, Args: cobra.NoArgs, Short: map[string]string{
		"status": "List claims and owners", "graph": "Show dependency batches", "conflicts": "List rejected claims or check hypothetical paths",
		"claim": "Reserve project-relative paths", "release": "Release ownership after completion or cancellation", "run": "Run selected tasks in dependency order",
	}[name]}
	flags := sub.Flags()
	if name == "claim" || name == "conflicts" {
		flags.StringArrayVar(&paths, "path", nil, "Project-relative path (repeatable)")
	}
	if name == "claim" || name == "release" || name == "run" {
		flags.StringVar(&options.Owner, "owner", "", "Claim owner")
		sub.Use = name + " <id>"
		sub.Args = cobra.ExactArgs(1)
	}
	switch name {
	case "claim":
		flags.StringVar(&request, "request", "", "Read-only task description")
		flags.StringSliceVar(&after, "after", nil, "Dependency IDs")
	case "release":
		flags.BoolVar(&complete, "complete", false, "Mark completed and unblock dependents")
	case "run":
		sub.Use = "run <id>..."
		sub.Args = cobra.MinimumNArgs(1)
		flowAgents(sub, &options)
		flags.IntVar(&jobs, "jobs", 1, "Concurrent independent tasks")
	}
	sub.RunE = func(c *cobra.Command, args []string) error {
		ctx := c.Context()
		root, err := workstate.Root(ctx, opts.dir)
		if err != nil {
			return opts.print(c, nil, err, func(io.Writer) {})
		}
		var item workstate.Task
		switch name {
		case "claim":
			item, err = workstate.Claim(ctx, root, args[0], options.Owner, paths, after, request)
		case "release":
			item, err = workstate.Release(ctx, root, args[0], options.Owner, complete)
		case "conflicts":
			conflicts, err := workstate.Conflicts(ctx, root, paths)
			if len(conflicts) > 0 {
				err = errors.New("work ownership conflict")
			}
			return opts.print(c, conflicts, err, func(w io.Writer) {
				if len(conflicts) == 0 && err == nil {
					fmt.Fprintln(w, "no conflicts")
				}
				for _, conflict := range conflicts {
					fmt.Fprintln(w, conflict.Error())
				}
			})
		default:
			if name == "run" {
				options.Agents = flowTargets(c)
			}
			return opts.schedule(c, root, name, args, jobs, options)
		}
		return opts.print(c, item, err, func(w io.Writer) {
			if err == nil {
				renderFlowTask(w, item)
			}
		})
	}
	return sub
}

type flowPlan struct {
	Tasks   []workstate.Task `json:"tasks"`
	Batches [][]string       `json:"batches,omitempty"`
}

func (o flowOptions) schedule(cmd *cobra.Command, root, name string, ids []string, jobs int, opts workstate.RunOptions) error {
	ctx := cmd.Context()
	items, err := workstate.Inspect(ctx, root)
	plan := flowPlan{Tasks: []workstate.Task{}}
	for _, t := range items {
		if t.Owner != "" && (len(ids) == 0 || slices.Contains(ids, t.ID)) {
			plan.Tasks = append(plan.Tasks, t)
		}
	}
	if err == nil && name != "status" {
		plan.Batches, err = workstate.Graph(items, ids)
	}
	if err == nil && name == "run" {
		err = preflightFlow(root, plan.Tasks, jobs, opts)
		if err == nil {
			plan.Tasks, err = dispatchFlow(ctx, root, plan.Batches, jobs, opts)
		}
	}
	return o.print(cmd, plan, err, func(w io.Writer) {
		for i, batch := range plan.Batches {
			fmt.Fprintf(w, "batch %d %v\n", i+1, batch)
		}
		for _, task := range plan.Tasks {
			renderFlowTask(w, task)
		}
		if len(plan.Tasks) == 0 && err == nil {
			fmt.Fprintln(w, "no claims")
		}
	})
}

func preflightFlow(root string, tasks []workstate.Task, jobs int, opts workstate.RunOptions) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	cfg, err := config.LoadPreview(root)
	if err != nil {
		return err
	}
	if jobs < 1 || jobs > cfg.CodexAgentConcurrency() {
		return fmt.Errorf("--jobs must be between 1 and %d", cfg.CodexAgentConcurrency())
	}
	for _, t := range tasks {
		if t.Owner != opts.Owner {
			return fmt.Errorf("%s: --owner must match claim", t.ID)
		}
		if t.Stale || t.Status == "running" || len(t.Requests) == 0 || len(t.Pending) > 0 || len(t.Background) > 0 {
			return fmt.Errorf("%s: task changed, busy or missing an actionable request", t.ID)
		}
	}
	return nil
}

// Start only explicitly named tasks. A failed batch never dispatches its
// dependents. Output remains stable regardless of completion order.
func dispatchFlow(ctx context.Context, root string, batches [][]string, jobs int, opts workstate.RunOptions) ([]workstate.Task, error) {
	var results []workstate.Task
	for _, batch := range batches {
		for group := range slices.Chunk(batch, jobs) {
			if err := ctx.Err(); err != nil {
				return results, err
			}
			var wg sync.WaitGroup
			tasks := make([]workstate.Task, len(group))
			errs := make([]error, len(group))
			for i, id := range group {
				wg.Go(func() { tasks[i], errs[i] = workstate.Run(ctx, root, id, opts) })
			}
			wg.Wait()
			results = append(results, tasks...)
			if err := errors.Join(errs...); err != nil {
				return results, err
			}
		}
	}
	return results, nil
}
