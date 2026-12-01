package hostile

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Options configure one scenario set.
type Options struct {
	Root     string
	Base     string // commit the change is measured against (default HEAD)
	Main     string // ./dir of the main package; empty finds it
	Declared []Declared
	Timeout  time.Duration // one run of one command
	Budget   time.Duration // the whole set, the build included
	// MaxCommands caps the touched commands run.
	MaxCommands int
}

// Defaults for zero options.
const (
	DefaultTimeout     = 30 * time.Second
	DefaultBudget      = 5 * time.Minute
	DefaultMaxCommands = 10
	buildTimeout       = 5 * time.Minute
)

// Run detects the touched commands, builds the CLI once and runs each
// command in every scenario.
func Run(ctx context.Context, o Options) Report {
	started := time.Now()
	r := run(ctx, withDefaults(o), started.Add(withDefaults(o).Budget))
	r.Elapsed = time.Since(started).Round(time.Second)
	return r
}

func withDefaults(o Options) Options {
	if o.Base == "" {
		o.Base = "HEAD"
	}
	if o.Timeout <= 0 {
		o.Timeout = DefaultTimeout
	}
	if o.Budget <= 0 {
		o.Budget = DefaultBudget
	}
	if o.MaxCommands <= 0 {
		o.MaxCommands = DefaultMaxCommands
	}
	return o
}

func run(ctx context.Context, o Options, deadline time.Time) Report {
	added := verifygate.AddedLinesSince(ctx, o.Root, o.Base)
	var changed []string
	for f := range added.Lines {
		changed = append(changed, f)
	}
	for f := range added.Whole {
		changed = append(changed, f)
	}
	slices.Sort(changed)
	g := load(o.Root)
	cmds, rootDir := touchedCommands(g, added, changed, o.Declared)
	var r Report
	if len(cmds) == 0 {
		return r.finish()
	}
	if len(cmds) > o.MaxCommands {
		r.NotRun = cmds[o.MaxCommands:]
		cmds = cmds[:o.MaxCommands]
	}
	r.Commands = cmds
	mainDir := strings.TrimPrefix(o.Main, "./")
	if mainDir == "" {
		mainDir = g.mainFor(rootDir)
	}
	if mainDir == "" {
		r.Unavailable = "no main package builds the CLI that holds these commands (set verify.hostile.main)"
		return r.finish()
	}
	scratch, err := os.MkdirTemp("", "autopus-hostile-")
	if err != nil {
		r.Unavailable = err.Error()
		return r.finish()
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	name := path.Base(mainDir)
	if name == "." {
		name = "cli"
	}
	bin := filepath.Join(scratch, "bin", name)
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: "go build",
		Argv: []string{"go", "build", "-o", bin, "./" + strings.TrimPrefix(mainDir, "./")}, Dir: o.Root}, nil,
		min(buildTimeout, time.Until(deadline)))
	if err != nil || build.Exit != 0 || build.TimedOut {
		r.Unavailable = fmt.Sprintf("go build ./%s failed: %s", mainDir, firstLine(strings.TrimSpace(string(build.Output))))
		return r.finish()
	}
	envDir := filepath.Join(scratch, "env")
	if err := os.MkdirAll(envDir, 0o700); err != nil {
		r.Unavailable = err.Error()
		return r.finish()
	}
	scenarios, skipped := setup(ctx, o.Root, envDir)
	r.Skipped = skipped
	masks := []string{bin, filepath.Join(scratch, "env"), scratch, o.Root}
	for _, c := range cmds {
		for _, args := range c.Runs {
			r.Runs = append(r.Runs, runEverywhere(ctx, bin, c, args, scenarios, masks, o.Timeout, deadline)...)
		}
	}
	return r.finish()
}

// runEverywhere runs one command line in every scenario.
func runEverywhere(ctx context.Context, bin string, c Command, args []string, scenarios []scenario, masks []string,
	timeout time.Duration, deadline time.Time) []Result {
	var out []Result
	for _, s := range scenarios {
		res := Result{Command: c.Name(), Args: args, Scenario: s.name}
		left := time.Until(deadline)
		if left <= 0 || ctx.Err() != nil {
			res.NotRun = true
			out = append(out, res)
			continue
		}
		argv := append(append([]string{bin}, c.Path...), args...)
		got, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: c.Name(), Argv: argv, Dir: s.dir}, s.env, min(timeout, left))
		res.Exit, res.TimedOut = got.Exit, got.TimedOut
		res.Output = normalize(string(got.Output), append(slices.Clone(masks), s.dir, envValue(s.env, "HOME")))
		if err != nil {
			res.NotRun = true
		}
		out = append(out, res)
	}
	return out
}

func envValue(env []string, key string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], key+"="); ok {
			return v
		}
	}
	return ""
}
