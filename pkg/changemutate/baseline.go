package changemutate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// baseline runs each target's changed tests unmutated, with -json, and
// keeps only the tests that ran and passed: a test a build tag or t.Skip
// kept from running proves nothing, and must not be called vacuous. It
// returns the time each mutant gets.
func baseline(ctx context.Context, o Options, p *plan, r *Report, deadline time.Time) (time.Duration, bool) {
	label := "changed"
	if o.CompareExisting {
		label = "selected"
	}
	perMutant := minMutantTimeout
	passed := map[string]bool{}
	var kept []*target
	for _, t := range p.targets {
		res, err := runTests(ctx, o, t, "", time.Until(deadline), true)
		t.baseline = testResults(res.Output)
		switch {
		case err != nil:
			r.Unavailable = err.Error()
			return 0, false
		case res.TimedOut:
			r.Unavailable = "the " + label + " tests did not finish within the budget before any mutation"
			return 0, false
		case res.Exit != 0:
			r.BaselineFailed = fmt.Sprintf("the %s tests fail with no mutation applied (%s):\n%s", label, t.dir, tail(res.Output))
			return 0, false
		}
		if res.uncertain {
			r.Skipped = append(r.Skipped, Unchecked{Reason: "existing/new comparison contains skipped or incomplete baseline tests", Files: appendFiles(nil, t.mutants), unjudged: true})
			return 0, false
		}
		ran := make(map[string]bool)
		for id, result := range t.baseline {
			if result == "pass" {
				ran[id.name] = true
			}
		}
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

// goTest distinguishes tests with the same name in different packages.
type goTest struct{ pkg, name string }

// testResults reads only top-level test events. A subtest failure is
// attributed by Go to its parent. An interrupted test has no verdict.
func testResults(out []byte) map[goTest]string {
	results := make(map[goTest]string)
	for line := range bytes.SplitSeq(out, []byte("\n")) {
		var ev struct{ Action, Package, Test string }
		if len(line) == 0 || line[0] != '{' || json.Unmarshal(line, &ev) != nil ||
			ev.Package == "" || ev.Test == "" || strings.Contains(ev.Test, "/") {
			continue
		}
		id := goTest{ev.Package, ev.Test}
		switch ev.Action {
		case "run":
			results[id] = "incomplete"
		case "pass", "fail", "skip":
			results[id] = ev.Action
		}
	}
	return results
}

func tail(out []byte) string {
	s := strings.TrimSpace(string(out))
	if lines := strings.Split(s, "\n"); len(lines) > 15 {
		return strings.Join(lines[len(lines)-15:], "\n")
	}
	return s
}

type testRun struct {
	verifygate.Captured
	took      time.Duration
	uncertain bool
}
