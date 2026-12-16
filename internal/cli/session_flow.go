package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/workstate"
	"github.com/spf13/cobra"
)

type flowOptions struct {
	dir  string
	json bool
}

func (f *flowOptions) bind(cmd *cobra.Command) {
	cmd.PersistentFlags().StringVar(&f.dir, "dir", ".", "Git working tree")
	cmd.PersistentFlags().BoolVar(&f.json, "json", false, "Print JSON")
}
func (f *flowOptions) print(cmd *cobra.Command, data any, err error, render func(io.Writer)) error {
	if f.json {
		if err != nil {
			return writeJSONResultAndExit(cmd, jsonStatusError, err, "workstate", data, nil, nil)
		}
		return writeJSONResult(cmd, jsonStatusOK, data, nil, nil)
	}
	render(cmd.OutOrStdout())
	return err
}

func flowAgents(cmd *cobra.Command, options *workstate.RunOptions) {
	cmd.Flags().String("agent", "", "Explicit read-only provider (claude, codex or agy)")
	cmd.Flags().StringSlice("fallback", nil, "Ordered opt-in fallback providers")
	cmd.Flags().DurationVar(&options.Timeout, "timeout", 15*time.Minute, "Per-agent timeout")
}
func flowTargets(cmd *cobra.Command) []string {
	first, _ := cmd.Flags().GetString("agent")
	rest, _ := cmd.Flags().GetStringSlice("fallback")
	return append([]string{first}, rest...)
}

func newSessionCmd() *cobra.Command {
	var opts flowOptions
	cmd := &cobra.Command{Use: "session", Short: "Checkpoint, inspect and hand off a Git working session"}
	opts.bind(cmd)
	cmd.AddCommand(
		newSessionAction("checkpoint", &opts),
		newSessionAction("status", &opts),
		newSessionAction("handoff", &opts),
		newSessionAction("resume", &opts),
		newSessionAction("run", &opts),
	)
	return cmd
}

func newSessionAction(name string, opts *flowOptions) *cobra.Command {
	var notes workstate.Notes
	var run workstate.RunOptions
	child := &cobra.Command{Use: name + " [id]", Args: cobra.MaximumNArgs(1), Short: map[string]string{
		"checkpoint": "Record a checkpoint (default id: default)",
		"status":     "Inspect the checkpoint and current tree drift",
		"handoff":    "Print the saved objective, progress, constraints and evidence",
		"resume":     "Restore the latest safe handoff without replaying commands",
		"run":        "Run a read-only agent with automatic before/after checkpoints",
	}[name]}
	if name == "checkpoint" {
		flags := child.Flags()
		flags.StringVar(&notes.Request, "request", "", "Append a request or correction")
		flags.StringArrayVar(&notes.Done, "done", nil, "Append completed step")
		flags.StringArrayVar(&notes.Next, "next", nil, "Replace remaining steps (repeatable)")
		flags.StringArrayVar(&notes.Pending, "pending", nil, "Replace pending approvals (repeatable, empty to clear)")
		flags.StringArrayVar(&notes.Background, "background", nil, "Replace background job references")
		flags.StringArrayVar(&notes.Evidence, "evidence", nil, "Replace test/review notes")
	}
	if name == "run" {
		flowAgents(child, &run)
	}
	child.RunE = func(c *cobra.Command, args []string) error {
		id := "default"
		if len(args) > 0 {
			id = args[0]
		}
		ctx := c.Context()
		root, err := workstate.Root(ctx, opts.dir)
		var task workstate.Task
		if err == nil {
			switch name {
			case "checkpoint":
				task, err = workstate.Checkpoint(ctx, root, id, notes)
			case "resume":
				task, err = workstate.Resume(ctx, root, id)
			case "run":
				run.Agents = flowTargets(c)
				task, err = workstate.Run(ctx, root, id, run)
			default:
				task, err = workstate.Get(ctx, root, id)
			}
		}
		return opts.print(c, task, err, func(w io.Writer) { renderFlowTask(w, task) })
	}
	return child
}

func flowValue[T any](v *T) string {
	if v == nil {
		return "unknown"
	}
	return fmt.Sprint(*v)
}

func renderFlowTask(w io.Writer, t workstate.Task) {
	if t.ID == "" {
		return
	}
	fmt.Fprintf(w, "%s #%d %s %s stale=%t\n", t.ID, t.Revision, t.Status, t.Updated.Format(time.RFC3339), t.Stale)
	if t.Owner != "" {
		fmt.Fprintf(w, "  owner=%s paths=%q after=%q\n", t.Owner, t.Paths, t.After)
	}
	if t.Head != "" {
		fmt.Fprintf(w, "  HEAD %s\n", t.Head)
	}
	for _, field := range []struct {
		key    string
		values []string
	}{
		{"request", t.Requests}, {"done", t.Done}, {"next", t.Next}, {"pending", t.Pending}, {"background", t.Background}, {"evidence", t.Evidence}, {"changed", t.Changed},
	} {
		for _, value := range field.values {
			fmt.Fprintf(w, "  %s %q\n", field.key, value)
		}
	}
	for i, a := range t.Attempts {
		model := a.Model
		if strings.TrimSpace(model) == "" {
			model = "unknown"
		}
		fmt.Fprintf(w, "  provider=%s model=%q reason=%s duration=%s retries=%d tokens=%s cost_usd=%s\n", a.Provider, model, a.Reason, a.Duration, i, flowValue(a.Tokens), flowValue(a.CostUSD))
	}
	if len(t.Attempts) > 0 {
		fmt.Fprintf(w, "  total duration=%s retries=%d tokens=%s cost_usd=%s\n", t.Duration, t.Retries, flowValue(t.Tokens), flowValue(t.CostUSD))
	}
	if t.Result != "" {
		fmt.Fprintf(w, "  result %q\n", t.Result)
	}
}
