package projctx

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Verdict is what a check found. Only Gone is evidence that a fact stopped
// holding; a check that could not run or could not read its input is
// Unknown, never proof.
type Verdict int

const (
	Unknown Verdict = iota
	Holds
	Gone
)

// checker runs checks, loading the repository and running each detector
// at most once per check run.
type checker struct {
	root     string
	env      []string
	allowCmd bool
	progress io.Writer
	repo     *Repo
	ciOnly   *Repo
	goenv    map[string]string
}

// RunCheck proves one fact again (cmd: checks included), for callers that
// already decided it may run; true when it still holds.
func RunCheck(ctx context.Context, root string, f Fact, env []string) (bool, string) {
	v, detail := (&checker{root: root, env: env, allowCmd: true, progress: io.Discard}).run(ctx, f)
	return v == Holds, detail
}

// run proves a fact again. The forms are scan:<detector> (the detector
// still finds the fact), skip:<package> (the package's tests still all
// skip), env:<NAME> (the shell still sets it) and cmd:<command> (the shell
// command exits 0).
func (c *checker) run(ctx context.Context, f Fact) (Verdict, string) {
	kind, arg, _ := strings.Cut(f.Check, ":")
	arg = strings.TrimSpace(arg)
	switch kind {
	case "scan":
		return c.scan(f, arg)
	case "env":
		for _, kv := range c.env {
			if strings.HasPrefix(kv, arg+"=") {
				return Holds, arg + " is set"
			}
		}
		if c.goenv == nil {
			c.goenv = goEnvChanged(ctx, c.root, c.env)
		}
		if c.goenv[arg] != "" {
			return Holds, arg + " is set in go env"
		}
		return Gone, arg + " is not set"
	case "skip":
		return c.checkAllSkip(ctx, arg)
	case "cmd":
		if !c.allowCmd {
			return Unknown, notRunCmd
		}
		fmt.Fprintf(c.progress, "실행 (%s의 검사): %s\n", f.ID, arg)
		return checkCommand(ctx, c.root, arg, c.env)
	}
	return Unknown, "unknown check " + f.Check
}

// scan re-runs the detector. Not finding the fact proves something only
// when every input parsed, and then only what the detector's Proof says: a
// CI-vs-local gap closed only when CI still runs the thing and the local
// verification now does too, never when CI dropped it.
func (c *checker) scan(f Fact, id string) (Verdict, string) {
	d, ok := detectorByID(id)
	if !ok {
		return Unknown, "unknown detector " + id
	}
	if c.repo == nil {
		c.repo = LoadRepo(c.root)
	}
	if d.NeedsCI && len(c.repo.CI.Unparsed) > 0 {
		return Unknown, "workflow file did not parse: " + strings.Join(c.repo.CI.Unparsed, ", ")
	}
	if hasID(runDetector(c.repo, d), f.ID) {
		return Holds, "the " + id + " detector still finds it"
	}
	switch d.Proof {
	case ProofGone:
		return Gone, "the " + id + " detector no longer finds it"
	case ProofGap:
		if c.ciOnly == nil {
			c.ciOnly = LoadRepo(c.root)
			c.ciOnly.ciOnly = true
		}
		if hasID(runDetector(c.ciOnly, d), f.ID) {
			return Gone, "CI still runs it and the local verification now does too"
		}
		return Unknown, "CI no longer runs it: the gap closed by changing CI, not by moving up"
	}
	return Unknown, "the " + id + " detector no longer finds it, which does not show the trap gone"
}

func hasID(facts []Fact, id string) bool {
	for _, f := range facts {
		if f.ID == id {
			return true
		}
	}
	return false
}

// checkAllSkip runs the package of a skip: check, written
// "<import path>[ -tags <tag>][ in <module dir>]": it holds while every test
// in it still skips, is gone once a test body runs, and is unknown when go
// test did not report the package (go missing, a build failure).
func (c *checker) checkAllSkip(ctx context.Context, target string) (Verdict, string) {
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	target, dir, _ := strings.Cut(target, " in ")
	pkg, tag, _ := strings.Cut(target, " -tags ")
	if dir == "" {
		dir = "."
	}
	if c.repo == nil {
		c.repo = LoadRepo(c.root)
	}
	step := verifygate.Step{Name: "go test", Argv: append(goTestArgv(nil, CheckTimeout, tag), pkg),
		Dir: filepath.Join(c.root, filepath.FromSlash(dir)), GoTestJSON: true}
	run := runStep(ctx, step, c.env, &stepEnv{declares: c.repo.declaresTests})
	if run.Skipped || run.TimedOut || run.Interrupted {
		return Unknown, "go test did not run: " + run.Error
	}
	for _, p := range run.Packages {
		switch {
		case p.Package != pkg:
		case p.AllSkipped():
			return Holds, "every test still skips"
		case (p.Action == "pass" || p.Action == "fail") && p.Tests > p.Skipped:
			return Gone, fmt.Sprintf("%d of %d tests now run", p.Tests-p.Skipped, p.Tests)
		}
	}
	return Unknown, pkg + " was not reported by go test"
}

// checkCommand runs a cmd: check: exit 0 holds, an ordinary non-zero exit
// is gone, and a command that could not run (126, 127, a signal, the time
// limit) is unknown.
func checkCommand(ctx context.Context, root, command string, env []string) (Verdict, string) {
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	argv := []string{"sh", "-c", command}
	if runtime.GOOS == "windows" {
		argv = []string{"cmd", "/c", command}
	}
	run := runStep(ctx, verifygate.Step{Name: "check", Argv: argv, Dir: root}, env, nil)
	switch {
	case run.Error == "":
		return Holds, "`" + command + "` exited 0"
	case run.Skipped || run.TimedOut || run.Interrupted || run.ExitCode <= 0 || run.ExitCode >= 126:
		return Unknown, "`" + command + "` could not run: " + run.Error
	}
	return Gone, "`" + command + "` " + run.Error
}
