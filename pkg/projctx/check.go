package projctx

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
)

// notRunCmd is the detail of a cmd: check that did not run.
const notRunCmd = "not run (cmd check needs --allow-cmd)"

// CheckTimeout bounds one fact's check.
const CheckTimeout = 10 * time.Minute

// Check results.
const (
	ResultAdmitted    = "admitted"     // a proposal's cmd: check passed
	ResultCheckFailed = "check_failed" // a proposal's check failed; it stays out
	ResultAwaits      = "awaits"       // a proposal only a person or a later probe run admits
	ResultNotRun      = "not_run"      // a cmd: check without --allow-cmd
	ResultOK          = "ok"           // a kept fact still holds
	ResultStale       = "stale"        // a kept fact no longer holds
	ResultRetired     = "retired"      // a stale repo fact retired by moving up (RetireStale)
	ResultUnknown     = "unknown"      // the check could not decide (a tool missing, an input unreadable)
)

// CheckOutcome is one fact's check.
type CheckOutcome struct {
	ID     string `json:"id"`
	Check  string `json:"check"`
	Where  string `json:"where"` // pending, repo or machine
	Pass   bool   `json:"pass"`
	Detail string `json:"detail,omitempty"`
	Result string `json:"result"`
}

// CheckReport is what `auto context check` did.
type CheckReport struct {
	Outcomes []CheckOutcome `json:"outcomes"`
	// Unchecked are facts with no check: only their dated evidence backs them.
	Unchecked []string `json:"unchecked"`
	Warnings  []string `json:"warnings,omitempty"`
}

// Stale names the kept facts whose check failed.
func (r CheckReport) Stale() []string {
	var out []string
	for _, o := range r.Outcomes {
		if o.Result == ResultStale {
			out = append(out, o.ID)
		}
	}
	return out
}

// CheckParams configure a check run.
type CheckParams struct {
	Env []string
	Now time.Time
	// AllowCmd lets cmd: checks run. A fact file is repository content a
	// pull request can change, so its shell command never runs unasked.
	AllowCmd bool
	// Progress receives each cmd: command before it runs.
	Progress io.Writer
	// RetireStale retires each stale repository fact into the ledger: its
	// failing check is the proof that its trap is gone.
	RetireStale bool
}

// Check proves facts again. A kept fact whose check fails is stale. A
// check that only repeats how a fact was found proves nothing new, so it
// never admits one: a scan proposal waits for a person, a probe proposal
// for a person or a second probe run. Only a cmd: check (with AllowCmd)
// admits a proposal by passing.
func (s Store) Check(ctx context.Context, opt CheckParams) (CheckReport, error) {
	rep := CheckReport{Outcomes: []CheckOutcome{}, Unchecked: []string{}}
	if opt.Progress == nil {
		opt.Progress = io.Discard
	}
	c := &checker{root: s.Root, env: opt.Env, allowCmd: opt.AllowCmd, progress: opt.Progress}
	admitted := map[string]bool{}
	for _, l := range s.groups() {
		facts, err := l.load()
		if err != nil {
			return rep, err
		}
		for _, f := range facts {
			if admitted[f.ID] {
				continue // proven a moment ago as a proposal
			}
			if f.Check == "" {
				rep.Unchecked = append(rep.Unchecked, f.ID)
				continue
			}
			o := CheckOutcome{ID: f.ID, Check: f.Check, Where: l.where}
			isCmd := strings.HasPrefix(f.Check, "cmd:")
			switch {
			case l.where == "pending" && !isCmd:
				o.Result, o.Detail = ResultAwaits, awaitsDetail(f)
			case isCmd && !opt.AllowCmd:
				o.Result, o.Detail = ResultNotRun, notRunCmd
			default:
				var v Verdict
				v, o.Detail = c.run(ctx, f)
				o.Pass = v == Holds
				o.Result = result(l.where, v)
			}
			switch o.Result {
			case ResultAdmitted:
				admitted[f.ID] = true
				d, err := s.Approve(f.ID, AdmittedByCmd, opt.Now)
				if err != nil {
					return rep, err
				}
				rep.Warnings = append(rep.Warnings, d.Warnings...)
			case ResultCheckFailed:
				f.CheckFailed = opt.Now.UTC().Format(time.RFC3339) + ": " + o.Detail
				if err := s.savePending(f); err != nil {
					return rep, err
				}
			case ResultStale:
				if opt.RetireStale && l.where == "repo" && f.Rung != RungInform {
					d, err := s.retire(f, o.Detail, opt.Now)
					if err != nil {
						return rep, err
					}
					o.Result = ResultRetired
					rep.Warnings = append(rep.Warnings, d.Warnings...)
				}
			}
			rep.Outcomes = append(rep.Outcomes, o)
		}
	}
	return rep, nil
}

// result is a check's outcome for a fact where it is kept. An unknown
// verdict changes nothing: it is neither a pass nor a proof.
func result(where string, v Verdict) string {
	switch {
	case v == Unknown:
		return ResultUnknown
	case where == "pending" && v == Holds:
		return ResultAdmitted
	case where == "pending":
		return ResultCheckFailed
	case v == Holds:
		return ResultOK
	}
	return ResultStale
}

func awaitsDetail(f Fact) string {
	if f.Source == SourceProbe {
		return fmt.Sprintf("observed by %d probe run(s); a second separate run or a person admits it", max(1, len(f.Runs)))
	}
	return "found by reading the repository; its check repeats that reading, so a person decides"
}
