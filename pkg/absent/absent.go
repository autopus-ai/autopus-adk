// Package absent proves that something is absent: it runs a detector on
// controls, inputs where the thing is known to be present, before it runs it
// on the real target. A "none found" from a detector that cannot find the
// thing in a control is no evidence, so that run fails instead of passing.
//
// The false zeros this guards against came from one-off shell checks: `$?`
// read after a `$(…)` inside printf arguments, zsh not splitting
// `set -- $var`, a wrong jq path printing null that became "0 proposals".
// Each looked like a clean "nothing found".
package absent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Rule is how one detector run is read as a hit or a miss.
type Rule string

const (
	// RuleOutput: non-blank stdout is a hit, blank stdout a miss.
	RuleOutput Rule = "output"
	// RuleExit: exit 0 is a hit, exit 1 a miss (the grep -q convention).
	RuleExit Rule = "exit"
	// RuleCount: stdout is one non-negative integer; above zero is a hit.
	RuleCount Rule = "count"
)

// Rules lists the hit rules in the order help text shows them.
var Rules = []Rule{RuleOutput, RuleExit, RuleCount}

// Describe says what a rule counts as a hit, for the report and the help.
func (r Rule) Describe() string {
	switch r {
	case RuleOutput:
		return "non-blank stdout is a hit, blank stdout a miss"
	case RuleExit:
		return "exit 0 is a hit, exit 1 a miss"
	case RuleCount:
		return "stdout is one integer: above 0 is a hit, 0 a miss, anything else an error"
	}
	return "unknown"
}

// Placeholder is replaced in the detector by the shell-quoted input.
const Placeholder = "{}"

// DefaultTimeout bounds each detector run.
const DefaultTimeout = 60 * time.Second

// ShellDescription is how help text names the shell (see shell.go).
const ShellDescription = "/bin/bash when it exists (for pipefail), otherwise /bin/sh"

// Options is one absence check.
type Options struct {
	Detector string   // shell command holding Placeholder
	Controls []string // inputs the detector must hit
	Targets  []string // inputs being checked
	Rule     Rule
	Timeout  time.Duration
	// AllowStderr accepts a run that wrote to stderr. By default stderr
	// marks the run as a detector error: a swallowed failure (`jq: error`
	// piped into `wc -l`) usually shows only there.
	AllowStderr bool
	Dir         string // working directory; empty is the current one
}

// Verdict is the outcome of a check.
type Verdict string

const (
	VerdictAbsent        Verdict = "absent"
	VerdictPresent       Verdict = "present"
	VerdictControlFailed Verdict = "control-failed"
	VerdictDetectorError Verdict = "detector-error"
)

// Exit codes, one per verdict; 2 is left to usage errors.
const (
	ExitAbsent        = 0
	ExitPresent       = 1
	ExitUsage         = 2
	ExitControlFailed = 3
	ExitDetectorError = 4
)

// ExitCode is the process exit status for v.
func (v Verdict) ExitCode() int {
	switch v {
	case VerdictAbsent:
		return ExitAbsent
	case VerdictPresent:
		return ExitPresent
	case VerdictControlFailed:
		return ExitControlFailed
	}
	return ExitDetectorError
}

// DetectorRun is one detector run on one input.
type DetectorRun struct {
	Role     string `json:"role"` // "control" or "target"
	Input    string `json:"input"`
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	Hit      bool   `json:"hit"`
	TimedOut bool   `json:"timed_out,omitempty"`
	// Error is why the run cannot count as a hit or a miss.
	Error string `json:"error,omitempty"`
}

// Report is the whole check.
type Report struct {
	Verdict  Verdict       `json:"verdict"`
	Rule     Rule          `json:"rule"`
	Shell    string        `json:"shell"`
	Pipefail bool          `json:"pipefail"`
	Detector string        `json:"detector"`
	Timeout  string        `json:"timeout"`
	Runs     []DetectorRun `json:"runs"`
	// Reason names the run that decided a verdict other than absent.
	Reason string `json:"reason,omitempty"`
}

// ErrUsage marks an Options problem; nothing was run.
var ErrUsage = errors.New("usage")

// Validate reports what is missing or malformed in o.
func (o Options) Validate() error {
	switch {
	case strings.TrimSpace(o.Detector) == "":
		return fmt.Errorf("%w: a detector command is required", ErrUsage)
	case !strings.Contains(o.Detector, Placeholder):
		return fmt.Errorf("%w: the detector must name its input as %s (it is replaced by the shell-quoted control or target)", ErrUsage, Placeholder)
	case len(o.Controls) == 0:
		return fmt.Errorf("%w: at least one --control is required: an input where the detector must report a hit", ErrUsage)
	case len(o.Targets) == 0:
		return fmt.Errorf("%w: at least one --target is required", ErrUsage)
	case o.Timeout <= 0:
		return fmt.Errorf("%w: --timeout must be positive", ErrUsage)
	case strings.Contains(o.Detector, "'"+Placeholder+"'") || strings.Contains(o.Detector, `"`+Placeholder+`"`):
		// {} is replaced by an already quoted word; quoting it again
		// closes that quoting and leaves the input to the shell.
		return fmt.Errorf("%w: write %s bare, not quoted: it is replaced by a shell-quoted word", ErrUsage, Placeholder)
	}
	for _, in := range append(append([]string{}, o.Controls...), o.Targets...) {
		if strings.HasPrefix(in, "-") {
			return fmt.Errorf("%w: input %q starts with a dash and would be read as an option; write it as ./%s", ErrUsage, in, in)
		}
	}
	for _, r := range Rules {
		if o.Rule == r {
			return nil
		}
	}
	return fmt.Errorf("%w: unknown hit rule %q (want output, exit or count)", ErrUsage, o.Rule)
}

// Check runs every control, then every target. A control that misses or
// errors ends the check before any target runs: a broken detector's verdict
// on the target means nothing, and its side effects there are not wanted.
func Check(ctx context.Context, o Options) (Report, error) {
	if err := o.Validate(); err != nil {
		return Report{}, err
	}
	shell, pipefail := Shell()
	if shell == "" {
		return Report{}, fmt.Errorf("no shell to run the detector in: none of %s exists", strings.Join(shellCandidates, ", "))
	}
	rep := Report{Rule: o.Rule, Shell: shell, Pipefail: pipefail, Detector: o.Detector, Timeout: o.Timeout.String()}
	for _, in := range o.Controls {
		run := runDetector(ctx, o, "control", in)
		rep.Runs = append(rep.Runs, run)
		if run.Error != "" || !run.Hit {
			rep.Verdict = VerdictControlFailed
			why := "reported no hit"
			if run.Error != "" {
				why = run.Error
			}
			rep.Reason = fmt.Sprintf("control %q: %s; the detector is broken, so a miss on the target would prove nothing", in, why)
			return rep, nil
		}
	}
	rep.Verdict = VerdictAbsent
	for _, in := range o.Targets {
		run := runDetector(ctx, o, "target", in)
		rep.Runs = append(rep.Runs, run)
		switch {
		case run.Error != "":
			// An error outranks a hit elsewhere: the check is incomplete.
			rep.Verdict = VerdictDetectorError
			rep.Reason = fmt.Sprintf("target %q: %s", in, run.Error)
		case run.Hit && rep.Verdict == VerdictAbsent:
			rep.Verdict = VerdictPresent
			rep.Reason = fmt.Sprintf("target %q: hit", in)
		}
	}
	return rep, nil
}
