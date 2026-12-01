package projctx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// runFacts turn the observed steps into proposals: packages that pass with
// no test body run, packages or steps slower than the budget, and steps
// the machine could not run. Claims stay the same from run to run;
// measurements go in the evidence.
func runFacts(res ProbeResult, steps []probeStep, now time.Time) []Fact {
	var out []Fact
	date := now.Format("2006-01-02")
	for i, s := range res.Steps {
		tag, dir := "", "."
		if i < len(steps) {
			tag, dir = steps[i].tag, steps[i].dir
		}
		if s.Prepared != "" && i < len(steps) {
			out = append(out, prepareFact(tag, steps[i].prep, s))
			continue
		}
		if s.Skipped {
			if f, ok := environmentFact(s); ok {
				out = append(out, f)
			}
			continue
		}
		for _, p := range s.Packages {
			if p.AllSkipped() {
				out = append(out, allSkipFact(p, tag, dir, date))
			}
			if p.Elapsed > res.Budget {
				state := fmt.Sprintf("%s after %s", p.Action, roundDuration(p.Elapsed))
				if p.Action == "" {
					state = fmt.Sprintf("still running after %s", roundDuration(p.Elapsed))
				}
				out = append(out, Fact{ID: Slug("probe-slow", p.Package),
					Claim: fmt.Sprintf("%s takes longer under `go test` than the %s Stop-hook verify budget: the Stop hook cannot run it whole, "+
						"so commit a change there to a branch and let CI run the package.", p.Package, roundDuration(res.Budget)),
					Evidence: []string{fmt.Sprintf("measured %s: %s %s (budget %s)", date, p.Package, state, roundDuration(res.Budget))}})
			}
		}
		if len(s.Packages) == 0 && s.Elapsed > res.Budget {
			out = append(out, Fact{ID: Slug("probe-slow-step", s.Name),
				Claim: fmt.Sprintf("The verification step %q takes longer than the %s Stop-hook verify budget: the Stop hook cannot finish it.",
					s.Name, roundDuration(res.Budget)),
				Evidence: []string{fmt.Sprintf("measured %s: %s took %s (budget %s)", date, s.Command, roundDuration(s.Elapsed), roundDuration(res.Budget))}})
		}
	}
	return out
}

func allSkipFact(p PkgRun, tag, dir, date string) Fact {
	cmd, check := "`go test`", "skip:"+p.Package
	if tag != "" {
		cmd, check = "`go test -tags "+tag+"`", check+" -tags "+tag
	}
	if dir != "." {
		check += " in " + dir
	}
	what := "every test in it skipped"
	if p.NoTestRan {
		what = "none of its tests ran (TestMain exits before running them)"
	}
	f := Fact{ID: Slug("probe-all-skip", p.Package, tag), Check: check,
		Claim: fmt.Sprintf("%s reports %s ok, but %s: a pass there proves nothing until the tests get what they need "+
			"(the skip line is in the evidence).", cmd, p.Package, what),
		Evidence: []string{fmt.Sprintf("observed %s: %s passed, %d of %d top-level tests ran no unskipped body", date, p.Package, p.Skipped, p.Tests)}}
	if p.SkipLine != "" {
		f.Evidence = append(f.Evidence, "output: "+p.SkipLine)
	}
	return f
}

// environmentFact is a step the machine could not run: a tool missing,
// dependencies not installed, a command inside it not found. Nothing about
// the code; the fact says what to do before verifying here.
func environmentFact(s StepRun) (Fact, bool) {
	if !strings.Contains(s.Error, "does not exist") && !strings.Contains(s.Error, "not found") && !strings.Contains(s.Error, "not installed") {
		return Fact{}, false
	}
	hint := "install what it needs"
	if strings.Contains(s.Error, "node_modules") {
		hint = "install the dependencies (`npm ci`, or the project's own install) before verifying"
	}
	return Fact{ID: Slug("probe-env-cannot-run", s.Name),
		Claim:    fmt.Sprintf("The verification step %q cannot run on this machine: %s.", s.Name, hint),
		Evidence: []string{EvidenceTool + s.Name + ": " + s.Error}}, true
}

// localize rewrites this machine's absolute paths that have a portable
// name: the work tree becomes ".", the running auto its command name.
func localize(text, root string) string {
	if exe, err := os.Executable(); err == nil && filepath.IsAbs(exe) {
		text = strings.ReplaceAll(text, exe, filepath.Base(exe))
	}
	for _, r := range []string{root, evalOr(root)} {
		if len(r) > 1 {
			text = strings.ReplaceAll(text, r+string(filepath.Separator), "./")
			text = strings.ReplaceAll(text, r, ".")
		}
	}
	return text
}

func evalOr(p string) string {
	if real, err := filepath.EvalSymlinks(p); err == nil {
		return real
	}
	return p
}
