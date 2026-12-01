package changemutate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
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
	// Parallel is how many mutants run at once (at least 1).
	Parallel int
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

// Check runs the mutation check on the change Options describes.
func Check(ctx context.Context, o Options) Report {
	started := time.Now()
	r := check(ctx, withDefaults(o), started)
	r.Elapsed = time.Since(started).Round(time.Second)
	return r
}

func check(ctx context.Context, o Options, started time.Time) Report {
	deadline := started.Add(o.Budget)
	added := verifygate.AddedLinesSince(ctx, o.Root, o.Base)
	p, err := makePlan(ctx, o.Root, added)
	r := Report{Unsupported: p.unsupported, NoTest: p.noTest, NotBuilt: p.notBuilt, Tests: p.tests}
	if err != nil {
		r.Unavailable = err.Error()
		return r.finish()
	}
	queue := spread(p.targets, o.Max, &r)
	if len(queue) == 0 {
		return r.finish()
	}
	scratch, err := os.MkdirTemp("", "autopus-mutate-")
	if err != nil {
		r.Unavailable = err.Error()
		return r.finish()
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	perMutant := minMutantTimeout
	for _, t := range p.targets {
		res, err := runTests(ctx, o.Root, t, "", time.Until(deadline))
		switch {
		case err != nil:
			r.Unavailable = err.Error()
			return r.finish()
		case res.TimedOut:
			r.Unavailable = "the changed tests did not finish within the budget before any mutation"
			return r.finish()
		case res.Exit != 0:
			r.BaselineFailed = fmt.Sprintf("the changed tests fail with no mutation applied (%s):\n%s", t.dir, tail(res.Output))
			return r.finish()
		}
		perMutant = max(perMutant, 3*res.took)
	}
	r.Outcomes = runAll(ctx, o, scratch, queue, perMutant, deadline)
	return r.finish()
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

// queued is a mutant and the target whose tests judge it.
type queued struct {
	m Planted
	t *target
}

// spread takes up to limit mutants, breadth first: every changed file
// gets a turn before any file gets a second, and within a file every
// changed line gets one mutant before any line gets a second. A large
// change is sampled across all of it instead of its first file.
func spread(targets []*target, limit int, r *Report) []queued {
	var groups [][]queued
	total := 0
	for _, t := range targets {
		byFile := map[string][]queued{}
		var files []string
		for _, m := range t.mutants {
			if byFile[m.File] == nil {
				files = append(files, m.File)
			}
			byFile[m.File] = append(byFile[m.File], queued{m, t})
		}
		for _, f := range files {
			groups = append(groups, byLineRank(byFile[f]))
		}
		total += len(t.mutants)
	}
	var queue []queued
	for round := 0; len(queue) < min(limit, total); round++ {
		for _, g := range groups {
			if round < len(g) && len(queue) < limit {
				queue = append(queue, g[round])
			}
		}
	}
	r.NotRun = total - len(queue)
	return queue
}

// byLineRank orders one file's mutants as the first of each line, then the
// second of each line, and so on.
func byLineRank(qs []queued) []queued {
	rank := map[int]int{}
	type ranked struct {
		q    queued
		rank int
	}
	rs := make([]ranked, len(qs))
	for i, q := range qs {
		rs[i] = ranked{q, rank[q.m.Line]}
		rank[q.m.Line]++
	}
	slices.SortStableFunc(rs, func(a, b ranked) int { return a.rank - b.rank })
	out := make([]queued, len(rs))
	for i, r := range rs {
		out[i] = r.q
	}
	return out
}

// runAll runs the queue on o.Parallel workers until the deadline.
func runAll(ctx context.Context, o Options, scratch string, queue []queued, perMutant time.Duration, deadline time.Time) []mutate.Outcome {
	out := make([]mutate.Outcome, len(queue))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < o.Parallel; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				out[i] = runOne(ctx, o.Root, scratch, i, queue[i], perMutant, deadline)
			}
		}()
	}
	for i := range queue {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out
}

// runOne lays the mutant over its file and runs the target's tests.
func runOne(ctx context.Context, root, scratch string, i int, q queued, perMutant time.Duration, deadline time.Time) mutate.Outcome {
	o := mutate.Outcome{Mutant: q.m.Mutant, Verdict: NotRun}
	left := time.Until(deadline)
	if left < perMutant/3 || ctx.Err() != nil {
		return o
	}
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(q.m.File)))
	if err != nil {
		return o
	}
	mutated := filepath.Join(scratch, fmt.Sprintf("m%d.go", i))
	overlay := filepath.Join(scratch, fmt.Sprintf("m%d.json", i))
	key := filepath.Join(q.t.absDir, filepath.Base(filepath.FromSlash(q.m.File)))
	data, _ := json.Marshal(map[string]map[string]string{"Replace": {key: mutated}})
	if os.WriteFile(mutated, q.m.Apply(src), 0o600) != nil || os.WriteFile(overlay, data, 0o600) != nil {
		return o
	}
	res, err := runTests(ctx, root, q.t, overlay, min(perMutant, left))
	switch {
	case err != nil:
	case res.TimedOut:
		o.Verdict, o.KilledBy = mutate.Killed, "timeout" // a break that hangs the tests is noticed
	case res.Exit == 0:
		o.Verdict = mutate.Survived
	case buildFailed(res.Output):
		o.Verdict = mutate.Invalid
	default:
		o.Verdict = mutate.Killed
	}
	return o
}

type testRun struct {
	verifygate.Captured
	took time.Duration
}

// runTests runs the target's changed tests, with overlay when set.
func runTests(ctx context.Context, root string, t *target, overlay string, timeout time.Duration) (testRun, error) {
	argv := []string{"go", "test", "-count=1", "-vet=off", "-failfast", "-run", "^(" + strings.Join(t.tests, "|") + ")$"}
	if overlay != "" {
		argv = append(argv, "-overlay", overlay)
	}
	started := time.Now()
	res, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: "go test", Argv: append(argv, t.testPkgs...), Dir: root}, nil, timeout)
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
