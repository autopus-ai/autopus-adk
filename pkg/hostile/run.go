package hostile

import (
	"context"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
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
// command in every scenario. SIGINT or SIGTERM stops it: the command trees
// are killed and the scratch directory removed before it returns.
func Run(parent context.Context, o Options) Report {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()
	started := time.Now()
	o = withDefaults(o)
	r := run(ctx, o, started.Add(o.Budget))
	r.Interrupted = ctx.Err() != nil && parent.Err() == nil
	r.Elapsed = time.Since(started).Round(time.Second)
	return r.finish()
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
	var r Report
	change, err := verifygate.ChangeSince(ctx, o.Root, o.Base)
	if err != nil {
		r.Unavailable = err.Error()
		return r
	}
	changed := slices.Sorted(maps.Keys(change.Added.Lines))
	for f := range change.Added.Whole {
		changed = append(changed, f)
	}
	g := load(o.Root)
	cmds, rootDir := touchedCommands(g, change.Added, changed, o.Declared)
	if len(cmds) == 0 {
		return r
	}
	if len(cmds) > o.MaxCommands {
		r.NotRun, cmds = cmds[o.MaxCommands:], cmds[:o.MaxCommands]
	}
	r.Commands = cmds
	mainDir := strings.TrimPrefix(o.Main, "./")
	if mainDir == "" {
		mainDir = g.mainFor(rootDir)
	}
	if mainDir == "" {
		r.Unavailable = "no main package builds the CLI that holds these commands (set verify.hostile.main)"
		return r
	}
	scratch, err := os.MkdirTemp("", "autopus-hostile-")
	if err != nil {
		r.Unavailable = err.Error()
		return r
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	bin, err := build(ctx, o.Root, mainDir, scratch, deadline)
	if err != nil {
		r.Unavailable = err.Error()
		return r
	}
	ch, err := readChanges(ctx, o.Root)
	if err != nil {
		r.Unavailable = "git status: " + err.Error()
		return r
	}
	prefix, mode := offlineWrap(ctx)
	r.OfflineMode = mode
	e := setupEnv{root: o.Root, scratch: scratch, ch: ch, offline: prefix}
	var help, write []scenario
	masks := []string{bin, scratch, o.Root}
	for _, c := range cmds {
		for _, args := range c.Runs {
			set := &help
			if !isHelp(args) {
				set = &write
			}
			if *set == nil {
				r.Skipped = r.setUp(ctx, e, set, isHelp(args))
			}
			for _, s := range *set {
				r.Runs = append(r.Runs, runOne(ctx, bin, c, args, s, masks, o.Timeout, deadline))
			}
		}
	}
	return r
}

func isHelp(args []string) bool { return len(args) == 1 && args[0] == "--help" }

// setUp builds one scenario set on first use and merges its skips.
func (r Report) setUp(ctx context.Context, e setupEnv, set *[]scenario, help bool) map[string]string {
	var skipped map[string]string
	if help {
		*set, skipped = e.helpSet(ctx)
	} else {
		*set, skipped = e.writeSet(ctx)
	}
	if *set == nil {
		*set = []scenario{} // set up, even if nothing could be
	}
	out := maps.Clone(r.Skipped)
	if out == nil {
		out = map[string]string{}
	}
	for k, v := range skipped {
		kind := "--help runs"
		if !help {
			kind = "other runs"
		}
		out[k+" ("+kind+")"] = v
	}
	return out
}

// build compiles the CLI once into scratch.
func build(ctx context.Context, root, mainDir, scratch string, deadline time.Time) (string, error) {
	name := path.Base(mainDir)
	if name == "." {
		name = "cli"
	}
	bin := filepath.Join(scratch, "bin", name)
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	res, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: "go build",
		Argv: []string{"go", "build", "-o", bin, "./" + mainDir}, Dir: root}, nil, min(buildTimeout, time.Until(deadline)))
	if err != nil || res.Exit != 0 || res.TimedOut {
		return "", fmt.Errorf("go build ./%s failed: %s", mainDir, verifygate.FirstLine(strings.TrimSpace(string(res.Output))))
	}
	return bin, nil
}

// runOne runs one command line in one scenario. A run the remaining
// budget cut short is not run, not a timeout: only a run that used the
// whole per-run time timed out.
func runOne(ctx context.Context, bin string, c Command, args []string, s scenario, masks []string,
	timeout time.Duration, deadline time.Time) Result {
	res := Result{Command: c.Name(), Args: args, Scenario: s.name}
	left := time.Until(deadline)
	if left <= 0 || ctx.Err() != nil {
		res.NotRun, res.Reason = true, "no time left in the budget"
		return res
	}
	if err := freshDir(s.tmp); err != nil {
		res.NotRun, res.Reason = true, err.Error()
		return res
	}
	if s.reset != nil {
		if err := s.reset(ctx); err != nil {
			res.NotRun, res.Reason = true, "could not reset the copy: "+err.Error()
			return res
		}
	}
	argv := append(append(append(slices.Clone(s.prefix), bin), c.Path...), args...)
	runFor := min(timeout, left)
	got, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: c.Name(), Argv: argv, Dir: s.dir}, s.env, runFor)
	res.Exit, res.TimedOut = got.Exit, got.TimedOut
	res.Output = normalize(string(got.Output), append(slices.Clone(masks), s.dir, envValue(s.env, "HOME")), s.tmp)
	switch {
	case err != nil:
		res.NotRun, res.Reason = true, err.Error()
	case got.TimedOut && runFor < timeout:
		res.NotRun, res.Reason, res.TimedOut = true, "the budget ran out during the run", false
	}
	return res
}
