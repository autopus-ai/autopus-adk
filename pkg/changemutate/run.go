package changemutate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/mutate"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// listTimeout bounds one `go list`.
const listTimeout = 2 * time.Minute

// Options bound one check.
type Options struct {
	Root string
	// Base is the commit the change is measured against (default HEAD).
	Base string
	// Max caps the mutants run; the rest are counted as not run.
	Max int
	// Budget is the time for the whole check, the unmutated run included.
	Budget time.Duration
	// Parallel is how many packages are mutated at once (at least 1). The
	// mutants of one package always run one after another: tests that
	// share a fixed path would fail each other and read as kills.
	Parallel int
	// Tags are the build tags passed to go list and go test.
	Tags string
	// MaxLines, when positive, skips the check when the change adds or
	// edits more Go lines than this (the Stop hook's cost bound).
	MaxLines int
}

// Defaults used when an option is zero.
const (
	DefaultMax      = 40
	DefaultBudget   = 5 * time.Minute
	DefaultParallel = 2
	// minMutantTimeout is the least a mutant gets: overlaying a file
	// recompiles its package and every test binary above it.
	minMutantTimeout = 60 * time.Second
)

// Check runs the mutation check on the change Options describes. SIGINT or
// SIGTERM stops it: the go test process trees are killed and the scratch
// directory removed before it returns what it has.
func Check(parent context.Context, o Options) Report {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()
	started := time.Now()
	r := check(ctx, withDefaults(o), started)
	r.Elapsed = time.Since(started).Round(time.Second)
	if ctx.Err() != nil && parent.Err() == nil {
		r.Interrupted = true
	}
	return r.finish()
}

func check(ctx context.Context, o Options, started time.Time) Report {
	deadline := started.Add(o.Budget)
	change, err := verifygate.ChangeSince(ctx, o.Root, o.Base)
	if err != nil {
		return Report{Unavailable: err.Error()}
	}
	r := Report{}
	if goDeleted := goFiles(change.DeletedOnly); len(goDeleted) > 0 {
		r.Skipped = append(r.Skipped, Unchecked{Reason: "only deleted lines: deletions are not mutated (no line is left to break)", Files: goDeleted})
	}
	if n := goLines(o.Root, change.Added); o.MaxLines > 0 && n > o.MaxLines {
		r.TooLarge = n
		return r
	}
	p := makePlan(ctx, o.Root, o.Tags, change.Added)
	r.Unsupported, r.NoTest, r.NotBuilt, r.Tests = p.unsupported, p.noTest, p.notBuilt, p.tests
	r.Skipped = append(r.Skipped, p.skipped...)
	if len(p.targets) == 0 {
		return r
	}
	scratch, err := os.MkdirTemp("", "autopus-mutate-")
	if err != nil {
		r.Unavailable = err.Error()
		return r
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	perMutant, ok := baseline(ctx, o, &p, &r, deadline)
	if !ok {
		return r
	}
	queue := spread(p.targets, o.Max, &r)
	r.Outcomes = runAll(ctx, o, scratch, queue, perMutant, deadline)
	return r
}

func withDefaults(o Options) Options {
	if o.Base == "" {
		o.Base = "HEAD"
	}
	if o.Max <= 0 {
		o.Max = DefaultMax
	}
	if o.Budget <= 0 {
		o.Budget = DefaultBudget
	}
	o.Parallel = max(o.Parallel, 1)
	return o
}

// baseline runs each target's changed tests unmutated, with -json, and
// keeps only the tests that ran and passed: a test a build tag or t.Skip
// kept from running proves nothing, and must not be called vacuous. It
// returns the time each mutant gets.
func baseline(ctx context.Context, o Options, p *plan, r *Report, deadline time.Time) (time.Duration, bool) {
	perMutant := minMutantTimeout
	passed := map[string]bool{}
	var kept []*target
	for _, t := range p.targets {
		res, err := runTests(ctx, o, t, "", time.Until(deadline), true)
		switch {
		case err != nil:
			r.Unavailable = err.Error()
			return 0, false
		case res.TimedOut:
			r.Unavailable = "the changed tests did not finish within the budget before any mutation"
			return 0, false
		case res.Exit != 0:
			r.BaselineFailed = fmt.Sprintf("the changed tests fail with no mutation applied (%s):\n%s", t.dir, tail(res.Output))
			return 0, false
		}
		ran := passedTests(res.Output)
		var tests []string
		for _, name := range t.tests {
			if ran[name] {
				tests, passed[name] = append(tests, name), true
			}
		}
		if t.tests = tests; len(tests) == 0 {
			r.Skipped = append(r.Skipped, Unchecked{Reason: "no changed test that reaches it ran (build tags or t.Skip)",
				Files: appendFiles(nil, t.mutants), unjudged: true})
			continue
		}
		kept = append(kept, t)
		perMutant = max(perMutant, 3*res.took)
	}
	var idle []string
	for _, name := range p.tests {
		if !passed[name] {
			idle = append(idle, name)
		}
	}
	if len(idle) > 0 {
		r.Skipped = append(r.Skipped, Unchecked{Reason: "these changed tests did not run, so they were not judged (a build tag the run " +
			"lacks: set verify.mutation.tags; or t.Skip): " + strings.Join(idle, ", ")})
	}
	p.targets = kept
	return perMutant, true
}

// passedTests reads `go test -json` output: the top-level tests that ran
// and passed (a skipped test reports "skip", not "pass").
func passedTests(out []byte) map[string]bool {
	passed := map[string]bool{}
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev struct{ Action, Test string }
		if len(line) == 0 || line[0] != '{' || json.Unmarshal(line, &ev) != nil {
			continue
		}
		if ev.Action == "pass" && ev.Test != "" && !strings.Contains(ev.Test, "/") {
			passed[ev.Test] = true
		}
	}
	return passed
}

func goFiles(files []string) []string {
	var out []string
	for _, f := range files {
		if strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") && !vendored(f) {
			out = append(out, f)
		}
	}
	return out
}

// goLines counts the added or edited lines of non-test Go files (a whole
// new file counts as its line count).
func goLines(root string, a verifygate.Added) int {
	n := 0
	for f, lines := range a.Lines {
		if len(goFiles([]string{f})) > 0 {
			n += len(lines)
		}
	}
	for f := range a.Whole {
		if len(goFiles([]string{f})) > 0 && a.Lines[f] == nil {
			if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f))); err == nil {
				n += bytes.Count(data, []byte("\n"))
			} else {
				n++
			}
		}
	}
	return n
}

// runAll runs the queue: up to o.Parallel test-package groups at once, the
// mutants of one group one after another.
func runAll(ctx context.Context, o Options, scratch string, queue []queued, perMutant time.Duration, deadline time.Time) []mutate.Outcome {
	out := make([]mutate.Outcome, len(queue))
	groups := map[string][]int{}
	var order []string
	for i, q := range queue {
		key := q.t.modDir + "\x00" + strings.Join(q.t.testPkgs, "\x00")
		if groups[key] == nil {
			order = append(order, key)
		}
		groups[key] = append(groups[key], i)
	}
	jobs := make(chan []int)
	var wg sync.WaitGroup
	for w := 0; w < o.Parallel; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				for _, i := range idx {
					out[i] = runOne(ctx, o, scratch, i, queue[i], perMutant, deadline)
				}
			}
		}()
	}
	for _, key := range order {
		jobs <- groups[key]
	}
	close(jobs)
	wg.Wait()
	return out
}

// runOne lays the mutant over its file and runs the target's tests. A run
// the remaining budget cut short is not a verdict; only a mutant that used
// its whole time is a hang the tests noticed.
func runOne(ctx context.Context, o Options, scratch string, i int, q queued, perMutant time.Duration, deadline time.Time) mutate.Outcome {
	out := mutate.Outcome{Mutant: q.m.Mutant, Verdict: NotRun}
	left := time.Until(deadline)
	if left < perMutant/3 || ctx.Err() != nil {
		return out
	}
	src, err := os.ReadFile(filepath.Join(o.Root, filepath.FromSlash(q.m.File)))
	if err != nil {
		return out
	}
	mutated := filepath.Join(scratch, fmt.Sprintf("m%d.go", i))
	overlay := filepath.Join(scratch, fmt.Sprintf("m%d.json", i))
	key := filepath.Join(q.t.absDir, filepath.Base(filepath.FromSlash(q.m.File)))
	data, _ := json.Marshal(map[string]map[string]string{"Replace": {key: mutated}})
	if os.WriteFile(mutated, q.m.Apply(src), 0o600) != nil || os.WriteFile(overlay, data, 0o600) != nil {
		return out
	}
	timeout := min(perMutant, left)
	res, err := runTests(ctx, o, q.t, overlay, timeout, false)
	switch {
	case err != nil || ctx.Err() != nil:
	case res.TimedOut && timeout < perMutant:
		// Cut by the budget, not by a hang: not run.
	case res.TimedOut:
		out.Verdict, out.KilledBy = mutate.Killed, "timeout"
	case res.Exit == 0:
		out.Verdict = mutate.Survived
	case buildFailed(res.Output):
		out.Verdict = mutate.Invalid
	default:
		out.Verdict = mutate.Killed
	}
	return out
}

type testRun struct {
	verifygate.Captured
	took time.Duration
}

// runTests runs the target's changed tests in its module, with overlay
// when set.
func runTests(ctx context.Context, o Options, t *target, overlay string, timeout time.Duration, asJSON bool) (testRun, error) {
	argv := []string{"go", "test", "-count=1", "-vet=off", "-failfast", "-run", "^(" + strings.Join(t.tests, "|") + ")$"}
	if asJSON {
		argv = append(argv, "-json")
	}
	if o.Tags != "" {
		argv = append(argv, "-tags", o.Tags)
	}
	if overlay != "" {
		argv = append(argv, "-overlay", overlay)
	}
	started := time.Now()
	res, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: "go test", Argv: append(argv, t.testPkgs...), Dir: t.modDir}, nil, timeout)
	return testRun{res, time.Since(started)}, err
}

// buildFailed reports output of a mutant that did not compile: not a
// verdict on the tests.
func buildFailed(out []byte) bool {
	return bytes.Contains(out, []byte("[build failed]")) || bytes.Contains(out, []byte("[setup failed]"))
}

func tail(out []byte) string {
	s := strings.TrimSpace(string(out))
	if lines := strings.Split(s, "\n"); len(lines) > 15 {
		return strings.Join(lines[len(lines)-15:], "\n")
	}
	return s
}
