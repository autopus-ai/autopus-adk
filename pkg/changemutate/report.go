package changemutate

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/mutate"
)

// NotRun is the verdict of a mutant the time limit (or an interrupt) kept
// from a verdict, beside pkg/qa/mutate's killed, survived and invalid.
const NotRun = "not-run"

// A comparison ran but one or more selected tests gave no usable verdict.
const undetermined = "undetermined"

// Status sums a check up.
type Status string

const (
	// StatusPassed: every mutant was run and the changed tests killed each.
	StatusPassed Status = "passed"
	// StatusIncomplete: no mutant survived, but some were not run.
	StatusIncomplete Status = "incomplete"
	// StatusSurvivors: at least one mutant survived.
	StatusSurvivors Status = "survivors"
	// StatusNotProven: changed Go lines have no changed test that reaches
	// them, or no mutant could be judged.
	StatusNotProven Status = "not-proven"
	// StatusNotApplicable: no changed Go line has anything to break.
	StatusNotApplicable Status = "not-applicable"
	// StatusTooLarge: the change has more Go lines than this run allows.
	StatusTooLarge Status = "too-large"
	// StatusUnavailable: the check could not run (unreadable base, the
	// changed tests fail unmutated, time ran out first, interrupted).
	StatusUnavailable Status = "unavailable"
)

// Report is the result of one check.
type Report struct {
	TestValue *ValueReport     `json:"test_value,omitempty"`
	Status    Status           `json:"status"`
	Outcomes  []mutate.Outcome `json:"outcomes,omitempty"`
	Killed    int              `json:"killed"`
	Survived  int              `json:"survived"`
	Invalid   int              `json:"invalid"`
	// NotRun were queued and got no verdict (time, interrupt); Capped were
	// left out by the count limit.
	NotRun         int           `json:"not_run"`
	Capped         int           `json:"capped"`
	Tests          []string      `json:"tests,omitempty"`
	NoTest         []string      `json:"no_test,omitempty"`
	Unsupported    []string      `json:"unsupported,omitempty"`
	NotBuilt       []string      `json:"not_built,omitempty"`
	Skipped        []Unchecked   `json:"skipped,omitempty"`
	TooLarge       int           `json:"too_large_lines,omitempty"`
	BaselineFailed string        `json:"baseline_failed,omitempty"`
	Unavailable    string        `json:"unavailable,omitempty"`
	Interrupted    bool          `json:"interrupted,omitempty"`
	Elapsed        time.Duration `json:"elapsed_ns"`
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
	r.Killed, r.Survived, r.Invalid, r.NotRun = 0, 0, 0, 0
	for _, o := range r.Outcomes {
		switch o.Verdict {
		case mutate.Killed:
			r.Killed++
		case mutate.Survived:
			r.Survived++
		case mutate.Invalid:
			r.Invalid++
		case undetermined:
			// Reported by index under test_value.undetermined.
		default:
			r.NotRun++
		}
	}
	unjudged := slices.ContainsFunc(r.Skipped, func(s Unchecked) bool { return s.unjudged })
	switch {
	case r.Unavailable != "" || r.BaselineFailed != "":
		r.Status = StatusUnavailable
	case r.TooLarge > 0:
		r.Status = StatusTooLarge
	case r.Survived > 0:
		r.Status = StatusSurvivors
	case len(r.NoTest) > 0 || len(r.NotBuilt) > 0 || unjudged || (len(r.Outcomes) > 0 && r.Killed == 0):
		r.Status = StatusNotProven
	case r.Killed > 0 && (r.NotRun > 0 || r.Capped > 0 || r.Interrupted || r.hasUndetermined()):
		r.Status = StatusIncomplete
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
	fmt.Fprintf(&b, "auto verify mutate: %d mutant(s) of changed Go lines run: %d killed, %d survived, %d did not compile",
		len(r.Outcomes)-r.NotRun, r.Killed, r.Survived, r.Invalid)
	if r.hasUndetermined() {
		fmt.Fprintf(&b, ", %d undetermined (including invalid and unrun trials)", len(r.TestValue.Undetermined))
	}
	if r.NotRun > 0 {
		fmt.Fprintf(&b, ", %d not run (time ran out or interrupted)", r.NotRun)
	}
	if r.Capped > 0 {
		fmt.Fprintf(&b, ", %d left out by the count limit (--max)", r.Capped)
	}
	fmt.Fprintf(&b, " (%s)\n", r.Elapsed)
	r.writeSurvivors(&b)
	if len(r.NoTest) > 0 {
		fmt.Fprintf(&b, "No changed test proves this change: %s (no changed Test function reaches these packages)\n",
			strings.Join(r.NoTest, ", "))
	}
	for _, s := range r.Skipped {
		b.WriteString("Not checked: " + s.Reason)
		if len(s.Files) > 0 {
			b.WriteString(" (" + strings.Join(s.Files, ", ") + ")")
		}
		b.WriteString("\n")
	}
	for _, line := range []string{r.BaselineFailed, r.Unavailable} {
		if line != "" {
			b.WriteString("Not checked: " + line + "\n")
		}
	}
	if r.TooLarge > 0 {
		fmt.Fprintf(&b, "Not checked: the change adds or edits %d Go lines, over this run's limit\n", r.TooLarge)
	}
	if len(r.NotBuilt) > 0 {
		fmt.Fprintf(&b, "Not checked: this platform's build leaves out %s (build constraints), so no test here can run their code\n",
			strings.Join(r.NotBuilt, ", "))
	}
	if len(r.Unsupported) > 0 {
		fmt.Fprintf(&b, "Not checked: mutation testing supports Go only; %s changes were not mutated (%s)\n",
			strings.Join(languages(r.Unsupported), ", "), strings.Join(r.Unsupported, ", "))
	}
	if r.Interrupted {
		b.WriteString("Interrupted: the check stopped early; the counts above are what finished.\n")
	}
	if r.TestValue != nil {
		r.TestValue.writeText(&b, r.Outcomes)
	}
	fmt.Fprintf(&b, "Result: %s (report only; nothing is blocked)", r.resultText())
	return b.String()
}

func (r Report) hasUndetermined() bool {
	return r.TestValue != nil && len(r.TestValue.Undetermined) > 0
}

func (r Report) testLabel() string {
	if r.TestValue != nil && len(r.TestValue.Packages) > 0 {
		return "selected"
	}
	return "changed"
}

func (r Report) writeSurvivors(b *strings.Builder) {
	s := r.Survivors()
	if len(s) == 0 {
		return
	}
	fmt.Fprintf(b, "Survived: the %s tests (%s) still pass with these changed lines broken, so they do not prove them "+
		"(a test that only checks none / 0 / pass is the usual cause):\n", r.testLabel(), shortNames(r.Tests))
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

func (r Report) resultText() string {
	switch r.Status {
	case StatusPassed:
		return fmt.Sprintf("passed: the %s tests killed all %d mutants", r.testLabel(), r.Killed)
	case StatusIncomplete:
		if r.hasUndetermined() {
			return "incomplete: some mutants could not be judged"
		}
		return fmt.Sprintf("incomplete: no survivor among the %d mutants run, but %d were not run; this is not a pass",
			r.Killed+r.Invalid, r.NotRun+r.Capped)
	case StatusSurvivors:
		return "mutants survived"
	case StatusNotProven:
		return "not proven"
	case StatusTooLarge:
		return "not checked: too many changed lines for this run"
	case StatusUnavailable:
		return "not checked"
	}
	return "nothing to mutate on the changed Go lines"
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
