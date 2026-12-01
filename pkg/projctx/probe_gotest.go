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
	Tests   int           `json:"tests"`
	Skipped int           `json:"skipped"`
	// SkipLine is the first line a skipped test printed, usually why.
	SkipLine string `json:"skip_line,omitempty"`
	start    time.Time
}

// AllSkipped reports a package `go test` calls ok although none of its
// tests ran.
func (p PkgRun) AllSkipped() bool {
	return p.Action == "pass" && p.Tests > 0 && p.Skipped == p.Tests
}

// goTestWatch folds `go test -json` events into per-package results as
// they arrive, so an interrupted run still reports what it saw.
type goTestWatch struct {
	pkgs   map[string]*PkgRun
	order  []string
	output map[string]string // last line each test printed, by pkg+test
	now    func() time.Time
}

func newGoTestWatch(now func() time.Time) *goTestWatch {
	return &goTestWatch{pkgs: map[string]*PkgRun{}, output: map[string]string{}, now: now}
}

func (w *goTestWatch) pkg(name string) *PkgRun {
	p := w.pkgs[name]
	if p == nil {
		p = &PkgRun{Package: name, start: w.now()}
		w.pkgs[name] = p
		w.order = append(w.order, name)
	}
	return p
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
	case ev.Action == "output" && ev.Test != "":
		if t := strings.TrimSpace(ev.Output); t != "" && !strings.HasPrefix(t, "=== ") && !strings.HasPrefix(t, "--- ") {
			if _, seen := w.output[key]; !seen {
				w.output[key] = t
			}
		}
	case ev.Test != "" && strings.Contains(ev.Test, "/"):
		// Subtests are counted through their parent.
	case ev.Test != "" && (ev.Action == "pass" || ev.Action == "fail" || ev.Action == "skip"):
		p.Tests++
		if ev.Action == "skip" {
			p.Skipped++
			if p.SkipLine == "" {
				p.SkipLine = w.output[key]
			}
		}
	case ev.Test == "" && (ev.Action == "pass" || ev.Action == "fail" || ev.Action == "skip"):
		p.Action = ev.Action
		p.Elapsed = time.Duration(ev.Elapsed * float64(time.Second))
	}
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
		out = append(out, p)
	}
	return out
}
