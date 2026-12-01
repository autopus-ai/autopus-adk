package changemutate

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/mutate"
)

// NotRun is the verdict of a mutant the count or time limit left out,
// beside pkg/qa/mutate's killed, survived and invalid.
const NotRun = "not-run"

// Status sums a check up.
type Status string

const (
	// StatusPassed: mutants ran and the changed tests killed every one.
	StatusPassed Status = "passed"
	// StatusSurvivors: at least one mutant survived.
	StatusSurvivors Status = "survivors"
	// StatusNotProven: changed Go lines have no changed test that reaches
	// them, or no mutant could be judged.
	StatusNotProven Status = "not-proven"
	// StatusNotApplicable: no changed Go line has anything to break.
	StatusNotApplicable Status = "not-applicable"
	// StatusUnavailable: the check could not run (go list failed, the
	// changed tests fail unmutated, or time ran out first).
	StatusUnavailable Status = "unavailable"
)

// Report is the result of one check.
type Report struct {
	Status         Status           `json:"status"`
	Outcomes       []mutate.Outcome `json:"outcomes,omitempty"`
	Killed         int              `json:"killed"`
	Survived       int              `json:"survived"`
	Invalid        int              `json:"invalid"`
	NotRun         int              `json:"not_run"`
	Tests          []string         `json:"tests,omitempty"`
	NoTest         []string         `json:"no_test,omitempty"`
	Unsupported    []string         `json:"unsupported,omitempty"`
	NotBuilt       []string         `json:"not_built,omitempty"`
	BaselineFailed string           `json:"baseline_failed,omitempty"`
	Unavailable    string           `json:"unavailable,omitempty"`
	Elapsed        time.Duration    `json:"elapsed_ns"`
}

// Survivors are the mutants the changed tests did not notice.
func (r Report) Survivors() []mutate.Outcome {
	var out []mutate.Outcome
	for _, o := range r.Outcomes {
		if o.Verdict == mutate.Survived {
			out = append(out, o)
		}
	}
	return out
}

func (r Report) finish() Report {
	for _, o := range r.Outcomes {
		switch o.Verdict {
		case mutate.Killed:
			r.Killed++
		case mutate.Survived:
			r.Survived++
		case mutate.Invalid:
			r.Invalid++
		default:
			r.NotRun++
		}
	}
	switch {
	case r.Unavailable != "" || r.BaselineFailed != "":
		r.Status = StatusUnavailable
	case r.Survived > 0:
		r.Status = StatusSurvivors
	case len(r.NoTest) > 0 || len(r.NotBuilt) > 0 || (len(r.Outcomes) > 0 && r.Killed == 0):
		r.Status = StatusNotProven
	case r.Killed > 0:
		r.Status = StatusPassed
	default:
		r.Status = StatusNotApplicable
	}
	return r
}

// Text renders the report for a person or an agent.
func (r Report) Text() string {
	var b strings.Builder
	run := r.Killed + r.Survived + r.Invalid
	fmt.Fprintf(&b, "auto verify mutate: %d mutant(s) of changed Go lines run: %d killed, %d survived, %d did not compile",
		run, r.Killed, r.Survived, r.Invalid)
	if r.NotRun > 0 {
		fmt.Fprintf(&b, ", %d not run (count or time limit)", r.NotRun)
	}
	fmt.Fprintf(&b, " (%s)\n", r.Elapsed)
	if s := r.Survivors(); len(s) > 0 {
		fmt.Fprintf(&b, "Survived: the changed tests (%s) still pass with these changed lines broken, so they do not prove them "+
			"(a test that only checks none / 0 / pass is the usual cause):\n", shortNames(r.Tests))
		seen := map[string]int{}
		var order []string
		for _, o := range s {
			line := fmt.Sprintf("%s:%d: %s", o.File, o.Line, Describe(o.Mutant))
			if seen[line] == 0 {
				order = append(order, line)
			}
			seen[line]++
		}
		for _, line := range order {
			if n := seen[line]; n > 1 {
				line += fmt.Sprintf(" (%d places on this line)", n)
			}
			b.WriteString("  " + line + "\n")
		}
	}
	if len(r.NoTest) > 0 {
		fmt.Fprintf(&b, "No changed test proves this change: %s (no changed Test function reaches these packages)\n",
			strings.Join(r.NoTest, ", "))
	}
	if r.BaselineFailed != "" {
		b.WriteString("Not checked: " + r.BaselineFailed + "\n")
	}
	if r.Unavailable != "" {
		b.WriteString("Not checked: " + r.Unavailable + "\n")
	}
	if len(r.NotBuilt) > 0 {
		fmt.Fprintf(&b, "Not checked: this platform's build leaves out %s (build constraints), so no test here can run their code\n",
			strings.Join(r.NotBuilt, ", "))
	}
	if len(r.Unsupported) > 0 {
		fmt.Fprintf(&b, "Not checked: mutation testing supports Go only; %s changes were not mutated (%s)\n",
			strings.Join(languages(r.Unsupported), ", "), strings.Join(r.Unsupported, ", "))
	}
	fmt.Fprintf(&b, "Result: %s (report only; nothing is blocked)", statusText[r.Status])
	return b.String()
}

var statusText = map[Status]string{
	StatusPassed:        "passed: the changed tests killed every mutant",
	StatusSurvivors:     "mutants survived",
	StatusNotProven:     "not proven",
	StatusNotApplicable: "nothing to mutate on the changed Go lines",
	StatusUnavailable:   "not checked",
}

// shortNames lists up to five test names and counts the rest.
func shortNames(names []string) string {
	if len(names) <= 5 {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:5], ", ") + fmt.Sprintf(" and %d more", len(names)-5)
}

func languages(files []string) []string {
	var exts []string
	for _, f := range files {
		if e := path.Ext(f); !slices.Contains(exts, e) {
			exts = append(exts, e)
		}
	}
	slices.Sort(exts)
	return exts
}
