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
	// TestValue collects individual test events without stopping at the first failure.
	TestValue bool
	// CompareExisting includes active tests already present at Base.
	CompareExisting bool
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
	o.TestValue = o.TestValue || o.CompareExisting
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()
	started := time.Now()
	r := check(ctx, withDefaults(o), started)
	r.Elapsed = time.Since(started).Round(time.Second)
	if ctx.Err() != nil && parent.Err() == nil {
		r.Interrupted = true
	}
	if o.TestValue && r.TestValue == nil {
		r.TestValue = &ValueReport{Tests: []TestEvidence{}}
	}
	if r.TestValue != nil {
		r.TestValue.Complete = r.TestValue.Complete && ctx.Err() == nil
		if r.TestValue.Complete {
			if o.CompareExisting {
				r.TestValue.additional()
			} else {
				r.TestValue.compare()
			}
		}
	}
	return r.finish()
}

func check(ctx context.Context, o Options, started time.Time) Report {
	deadline := started.Add(o.Budget)
	if o.CompareExisting {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, deadline)
		defer cancel()
		pinned, err := compareBase(ctx, o)
		if err != nil {
			return Report{Unavailable: err.Error()}
		}
		o.Base = pinned
	}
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
	if err := p.prepareComparison(ctx, o); err != nil {
		r.Unavailable = err.Error()
		return r
	}
	if len(p.targets) == 0 {
		return r
	}
	scratch, err := os.MkdirTemp("", "autopus-mutate-")
	if err != nil {
		r.Unavailable = err.Error()
		return r
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	targets := p.targets
	perMutant, ok := baseline(ctx, o, &p, &r, deadline)
	var queue []queued
	var runs []execution
	if ok {
		queue = spread(p.targets, o.Max, &r)
		runs = runAll(ctx, o, scratch, queue, perMutant, deadline)
		for _, run := range runs {
			r.Outcomes = append(r.Outcomes, run.Outcome)
		}
	}
	if o.TestValue {
		r.TestValue = testValue(o.Root, targets, queue, runs, r)
		if o.CompareExisting && len(r.TestValue.Tests) > 0 {
			r.Tests = nil
			for _, row := range r.TestValue.Tests {
				r.Tests = append(r.Tests, row.Test)
			}
		}
	}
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

func goFiles(files []string) []string {
	var out []string
	for _, f := range files {
		if strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") && !vendored(f) {
			out = append(out, f)
		}
	}
	return out
}

// execution keeps the optional test evidence next to its mutant verdict.
type execution struct {
	mutate.Outcome
	results map[goTest]string
}

// runAll runs the queue: up to o.Parallel test-package groups at once, the
// mutants of one group one after another.
func runAll(ctx context.Context, o Options, scratch string, queue []queued, perMutant time.Duration, deadline time.Time) []execution {
	out := make([]execution, len(queue))
	groups := map[string][]int{}
	var order []string
	for i, q := range queue {
		key := q.t.modDir
		if !o.CompareExisting {
			key += "\x00" + strings.Join(q.t.testPkgs, "\x00")
		}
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
func runOne(ctx context.Context, o Options, scratch string, i int, q queued, perMutant time.Duration, deadline time.Time) execution {
	out := execution{Outcome: mutate.Outcome{Mutant: q.m.Mutant, Verdict: NotRun}}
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
	res, err := runTests(ctx, o, q.t, overlay, timeout, o.TestValue)
	if o.CompareExisting && (res.TimedOut || res.uncertain && !buildFailed(res.Output)) {
		if !res.TimedOut {
			out.Verdict = undetermined
		}
		return out
	}
	if o.TestValue && err == nil && !res.TimedOut {
		out.results = testResults(res.Output)
	}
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

// runTests runs the target's changed tests in its module, with overlay
// when set.
func runTests(ctx context.Context, o Options, t *target, overlay string, timeout time.Duration, asJSON bool) (testRun, error) {
	if len(t.groups) > 0 {
		return runGroups(ctx, o, t, overlay, timeout)
	}
	failfast := "-failfast"
	if o.TestValue {
		failfast = "-failfast=false"
	}
	argv := []string{"go", "test", "-count=1", "-vet=off", failfast, "-run", "^(" + strings.Join(t.tests, "|") + ")$"}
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
	return testRun{Captured: res, took: time.Since(started)}, err
}

// buildFailed reports output of a mutant that did not compile: not a
// verdict on the tests.
func buildFailed(out []byte) bool {
	return bytes.Contains(out, []byte("[build failed]")) || bytes.Contains(out, []byte("[setup failed]"))
}
