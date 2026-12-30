package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/insajin/autopus-adk/pkg/qa/autopilot"
	"github.com/insajin/autopus-adk/pkg/qa/generate"
	"github.com/insajin/autopus-adk/pkg/qa/intent"
	"github.com/insajin/autopus-adk/pkg/qa/live"
	qaloop "github.com/insajin/autopus-adk/pkg/qa/loop"
)

type qaGoOptions struct {
	ProjectDir               string
	Agent                    string
	Lane                     string
	MaxIterations            int
	AgentTimeout             time.Duration
	JSONOut                  bool
	Format                   string
	Resume                   bool
	NoLoop                   bool
	Request, Browser, Replay string
	CheckOnly                bool
	BrowserSteps             int
}

func newQAGoCmd() *cobra.Command {
	return newQAGoCmdWith(autopilot.Deps{})
}

// newQAGoCmdWith takes injected steps so tests can fake generation and the
// loop while the command's own wiring stays real.
func newQAGoCmdWith(deps autopilot.Deps) *cobra.Command {
	opts := qaGoOptions{}
	cmd := &cobra.Command{
		Use:   "go [SPEC-ID]",
		Short: "Generate scenarios from a SPEC, then run, triage, fix, and re-verify in one command",
		Long: `Run the whole intent-anchored QA chain:

  1. generate test and user scenarios from the SPEC's acceptance criteria
  2. show coverage and ask before going on (skip with --auto)
  3. promote the candidates that hold up, and compile them
  4. run the lane; triage each failure, let the agent fix what its class
     permits, and re-verify, on branch autopus/qa-loop/<run-id>

Pass --request instead of a SPEC-ID to generate acceptance criteria first.
For a disposable web app with synthetic data, --browser http://127.0.0.1:3000
lets the agent inspect local screenshots and accessibility data, choose steps
and replay every flow in fresh Chromium. Page data may reach your AI provider.
The app must already run with Playwright installed. Use --auto to repair on a
clean Git branch with live reload, or --check-only to leave code untouched.
Example: auto qa go --request "Click Save and show Saved" --browser http://localhost:3000 --auto

Without a SPEC-ID or request, generation and promotion are skipped: the scenarios
already in place are compiled and the loop runs over them. --resume starts
the loop branch from the latest earlier loop branch instead, so its scenarios
and fixes carry over. The loop refuses uncommitted tracked changes;
--no-loop stops after compile so the scenarios can run on the working tree
with auto qa exec --all (and auto qa run for GUI scenarios). --agent defaults to the first installed CLI
(claude, codex, agy, opencode); --lane defaults to browser-staging when a
Journey Pack declares it.`,
		Args:         cobra.MaximumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			spec := ""
			if len(args) == 1 {
				spec = args[0]
			}
			return runQAGo(cmd, spec, opts, deps)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&opts.ProjectDir, "project-dir", ".", "Project directory")
	flags.StringVar(&opts.Agent, "agent", "", "Agent: claude, codex, gemini (agy), or opencode (default: first installed)")
	flags.StringVar(&opts.Lane, "lane", "", "QA lane (default: browser-staging if a pack declares it, else the first declared lane)")
	flags.IntVar(&opts.MaxIterations, "max-iterations", qaloop.DefaultMaxIterations, "Maximum fix iterations")
	flags.DurationVar(&opts.AgentTimeout, "agent-timeout", qaloop.DefaultAgentTimeout, "Timeout per agent run, including generation, retries and fixes")
	flags.BoolVar(&opts.Resume, "resume", false, "Start from the latest loop branch with scenarios, keeping its fixes (no SPEC-ID)")
	flags.BoolVar(&opts.NoLoop, "no-loop", false, "Stop after compile, for uncommitted changes; then run auto qa exec --all on the working tree")
	flags.StringVar(&opts.Request, "request", "", "Generate or reuse an intent from the original request")
	flags.StringVar(&opts.Browser, "browser", "", "Explore a disposable HTTP loopback app and independently replay all criteria")
	flags.IntVar(&opts.BrowserSteps, "browser-steps", 12, "Maximum AI decisions per criterion (1-50)")
	flags.BoolVar(&opts.CheckOnly, "check-only", false, "Run browser QA without attempting repairs")
	flags.StringVar(&opts.Replay, "browser-replay", "", "Replay a saved live run with the same intent and --browser, without regeneration")
	addJSONFlags(cmd, &opts.JSONOut, &opts.Format)
	return cmd
}

func runQAGo(cmd *cobra.Command, spec string, opts qaGoOptions, deps autopilot.Deps) error {
	jsonMode, err := resolveJSONMode(opts.JSONOut, opts.Format)
	if err != nil {
		return err
	}
	fail := func(cause error, code string, data any) error {
		if jsonMode {
			return writeJSONResultAndExit(cmd, jsonStatusError, cause, code, data, nil, nil)
		}
		return cause
	}
	if err := opts.validateBrowser(cmd, spec); err != nil {
		return fail(err, qaloop.CodeInvalidOptions, nil)
	}
	var target agentexec.Target
	if !opts.CheckOnly || opts.Replay == "" {
		target, err = resolveQAGoAgent(opts.Agent)
	}
	if err != nil {
		return fail(err, firstNonEmptyCode(agentexec.ErrorCode(err), qaloop.CodeInvalidOptions), nil)
	}
	out := cmd.OutOrStdout()
	if jsonMode {
		out = io.Discard
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	// --auto is the root's global flag; JSON output has nobody to answer a
	// prompt, so it runs unattended too.
	unattended := globalFlagsFromContext(ctx).AutoMode || jsonMode
	plan := autopilot.Options{
		ProjectDir: opts.ProjectDir, SpecID: spec, Agent: target, Lane: opts.Lane,
		Auto: unattended, MaxIterations: opts.MaxIterations, AgentTimeout: opts.AgentTimeout, Resume: opts.Resume, NoLoop: opts.NoLoop,
		OnGenerated: func(gen generate.Report) { writeQAGenerateCoverage(out, gen) },
		Confirm: func(generate.Report) bool {
			return confirmIssue(cmd, "promote these candidates and run the loop? [y/N] ")
		},
		Progress: func(stage, line string) { fmt.Fprintf(out, "[%s] %s\n", stage, line) },
	}
	if opts.Browser != "" && !opts.CheckOnly && !globalFlagsFromContext(ctx).AutoMode {
		return fail(errors.New("choose --auto for browser repairs or --check-only"), qaloop.CodeInvalidOptions, nil)
	}
	if cmd.Flags().Changed("request") {
		id, err := autopilot.PrepareRequest(ctx, plan, opts.Request, nil)
		if err != nil {
			return fail(err, intent.ErrorCode(err), nil)
		}
		plan.SpecID = id
		plan.RequireRunnable = true
		fmt.Fprintf(out, "intent: %s\n", id)
	}
	if opts.Browser != "" {
		plan.Auto = true
		if err := autopilot.ResolveQuestions(plan, plan.Progress); err != nil {
			return fail(err, autopilot.CodeQuestionsOpen, nil)
		}
		br, err := live.Run(ctx, live.Options{ProjectDir: opts.ProjectDir, SpecID: plan.SpecID, Agent: target, Timeout: opts.AgentTimeout, URL: opts.Browser, MaxSteps: opts.BrowserSteps, MaxIterations: opts.MaxIterations, CheckOnly: opts.CheckOnly, Replay: opts.Replay})
		writeBrowserResult(out, br)
		if err != nil {
			return fail(err, "qa_browser_failed", br)
		}
		if jsonMode {
			return writeJSONResult(cmd, jsonStatusOK, br, nil, nil)
		}
		return nil
	}
	report, err := autopilot.Run(ctx, plan, deps)
	if report.Loop != nil && report.Loop.RunID != "" {
		writeQALoopText(out, *report.Loop)
	}
	if err != nil {
		code := "qa_go_failed"
		var stop *autopilot.Error
		if errors.As(err, &stop) && stop.Code != "" {
			code = stop.Code
		}
		return fail(err, code, report)
	}
	if jsonMode {
		return writeJSONResult(cmd, jsonStatusOK, report, nil, nil)
	}
	switch {
	case opts.NoLoop:
		fmt.Fprintln(out, "next: auto qa exec --all")
		if report.Compiled > 0 {
			fmt.Fprintf(out, "next: auto qa run --lane %s\n", report.Lane)
		}
	case report.Loop == nil || report.Loop.Branch == "":
	case !report.Loop.BranchDeleted:
		fmt.Fprintf(out, "next: review and merge %s\n", report.Loop.Branch)
	case report.Loop.ResumedFrom != "":
		// Nothing new was committed; the resumed branch still holds the work.
		fmt.Fprintf(out, "next: review and merge %s\n", report.Loop.ResumedFrom)
	}
	return nil
}

// resolveQAGoAgent honours --agent, else picks the first installed CLI.
func resolveQAGoAgent(flag string) (agentexec.Target, error) {
	if strings.TrimSpace(flag) != "" {
		return agentexec.ParseTarget(flag)
	}
	return agentexec.DetectTarget(exec.LookPath, os.Getenv)
}

// writeQAGenerateCoverage prints what generation produced: one line per
// criterion, so a person can see an uncovered criterion before promoting.
func writeQAGenerateCoverage(w io.Writer, gen generate.Report) {
	fmt.Fprintf(w, "spec %s: %d criteria, %d candidate file(s), %d rejected\n",
		gen.Spec, gen.Criteria, len(gen.Written), len(gen.Rejected))
	for _, row := range gen.Coverage {
		fmt.Fprintf(w, "  %-24s %-26s %s\n", row.ID, row.Status, strings.Join(row.Refs, ", "))
	}
	for _, rej := range gen.Rejected {
		fmt.Fprintf(w, "  rejected document %d: %s %s\n", rej.Index, rej.Code, rej.Message)
	}
}

func (o qaGoOptions) validateBrowser(cmd *cobra.Command, spec string) error {
	if !cmd.Flags().Changed("browser") {
		if o.CheckOnly || cmd.Flags().Changed("browser-steps") || cmd.Flags().Changed("browser-replay") {
			return errors.New("browser options require --browser")
		}
		return nil
	}
	if _, _, err := live.Target(o.Browser); err != nil {
		return err
	}
	if spec == "" && !cmd.Flags().Changed("request") {
		return errors.New("--browser requires a SPEC-ID or --request")
	}
	if cmd.Flags().Changed("browser-replay") && (spec == "" || o.Replay == "") {
		return errors.New("--browser-replay requires a run id and existing SPEC-ID")
	}
	if o.Resume || o.NoLoop || o.Lane != "" {
		return errors.New("--browser has its own execution path; omit --resume, --no-loop and --lane")
	}
	if o.BrowserSteps < 1 || o.BrowserSteps > 50 {
		return errors.New("--browser-steps must be 1..50")
	}
	return nil
}

func writeBrowserResult(w io.Writer, r live.Report) {
	for _, c := range r.Cases {
		fmt.Fprintf(w, "%s %s %s %s %s\n", c.AC, c.Title, c.Status, c.File, c.Reason)
	}
	if r.Total > 0 {
		fmt.Fprintf(w, "browser: %d/%d passed; report: %s\n", r.Passed, r.Total, r.Path)
	}
	if r.Loop != nil && r.Loop.Branch != "" && !r.Loop.BranchDeleted {
		fmt.Fprintf(w, "repair branch: %s\n", r.Loop.Branch)
	}
}
