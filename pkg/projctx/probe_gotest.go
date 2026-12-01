package projctx

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// PkgRun is what one package did in a `go test -json` run.
type PkgRun struct {
	Package string `json:"package"`
	// Action is pass, fail or skip, or "" when the run ended before the
	// package reported.
	Action  string        `json:"action,omitempty"`
	Elapsed time.Duration `json:"elapsed"`
	// Tests counts top-level tests; Skipped those in which no test body
	// ran unskipped (a table whose every case skipped counts as skipped).
	Tests   int `json:"tests"`
	Skipped int `json:"skipped"`
	// NoTestRan marks a package that passed without running any test
	// although it declares some (a TestMain that exits before m.Run).
	NoTestRan bool `json:"no_test_ran,omitempty"`
	// SkipLine is the first line a skipped test printed, usually why.
	SkipLine string `json:"skip_line,omitempty"`
	start    time.Time
}

// AllSkipped reports a package `go test` calls ok although no test body in
// it ran.
func (p PkgRun) AllSkipped() bool {
	return p.Action == "pass" && (p.Tests > 0 && p.Skipped == p.Tests || p.NoTestRan)
}

// testState is one test or subtest.
type testState struct {
	action   string
	children bool
}

// goTestWatch folds `go test -json` events into per-package results as
// they arrive, so an interrupted run still reports what it saw.
type goTestWatch struct {
	pkgs   map[string]*PkgRun
	order  []string
	tests  map[string]map[string]*testState // package -> test name -> state
	output map[string]string                // first line each test printed
	skips  map[string]string                // first skip line per package
	now    func() time.Time
	// declares reports whether a package declares Test functions.
	declares func(pkg string) bool
}

func newGoTestWatch(now func() time.Time, declares func(string) bool) *goTestWatch {
	if declares == nil {
		declares = func(string) bool { return false }
	}
	return &goTestWatch{pkgs: map[string]*PkgRun{}, tests: map[string]map[string]*testState{}, output: map[string]string{},
		skips: map[string]string{}, now: now, declares: declares}
}

func (w *goTestWatch) pkg(name string) *PkgRun {
	p := w.pkgs[name]
	if p == nil {
		p = &PkgRun{Package: name, start: w.now()}
		w.pkgs[name] = p
		w.order = append(w.order, name)
		w.tests[name] = map[string]*testState{}
	}
	return p
}

func (w *goTestWatch) test(pkg, name string) *testState {
	t := w.tests[pkg][name]
	if t == nil {
		t = &testState{}
		w.tests[pkg][name] = t
		if i := strings.LastIndex(name, "/"); i > 0 {
			w.test(pkg, name[:i]).children = true
		}
	}
	return t
}

// line takes one output line; non-event lines (build errors) are ignored.
func (w *goTestWatch) line(raw string) {
	var ev verifygate.GoTestEvent
	if !strings.HasPrefix(raw, "{") || json.Unmarshal([]byte(raw), &ev) != nil || ev.Package == "" {
		return
	}
	p := w.pkg(ev.Package)
	key := ev.Package + "\x00" + ev.Test
	switch {
	case ev.Test == "" && (ev.Action == "pass" || ev.Action == "fail" || ev.Action == "skip"):
		p.Action = ev.Action
		p.Elapsed = time.Duration(ev.Elapsed * float64(time.Second))
	case ev.Test == "":
	case ev.Action == "output":
		if t := strings.TrimSpace(ev.Output); t != "" && !strings.HasPrefix(t, "=== ") && !strings.HasPrefix(t, "--- ") {
			if _, seen := w.output[key]; !seen {
				w.output[key] = t
			}
		}
	case ev.Action == "pass" || ev.Action == "fail" || ev.Action == "skip":
		w.test(ev.Package, ev.Test).action = ev.Action
		if ev.Action == "skip" && w.skips[ev.Package] == "" {
			w.skips[ev.Package] = w.output[key]
		}
	default:
		w.test(ev.Package, ev.Test)
	}
}

// ran names the tests that ran a body that was not skipped: every leaf
// that passed or failed, and the tests above it.
func (w *goTestWatch) ran(pkg string) map[string]bool {
	real := map[string]bool{}
	for name, t := range w.tests[pkg] {
		if t.children || (t.action != "pass" && t.action != "fail") {
			continue
		}
		for n := name; !real[n]; {
			real[n] = true
			i := strings.LastIndex(n, "/")
			if i < 0 {
				break
			}
			n = n[:i]
		}
	}
	return real
}

// results lists the packages in the order they first reported; one still
// running is given the time it has run so far.
func (w *goTestWatch) results() []PkgRun {
	out := make([]PkgRun, 0, len(w.order))
	for _, name := range w.order {
		p := *w.pkgs[name]
		if p.Action == "" {
			p.Elapsed = w.now().Sub(p.start)
		}
		real := w.ran(name)
		for test := range w.tests[name] {
			if strings.Contains(test, "/") {
				continue
			}
			p.Tests++
			if !real[test] {
				p.Skipped++
			}
		}
		p.SkipLine = w.skips[name]
		p.NoTestRan = p.Action == "pass" && p.Tests == 0 && w.declares(name)
		out = append(out, p)
	}
	return out
}
