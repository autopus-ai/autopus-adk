package projctx

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// CheckTimeout bounds one fact's check.
const CheckTimeout = 10 * time.Minute

// CheckOutcome is one check run.
type CheckOutcome struct {
	ID     string `json:"id"`
	Check  string `json:"check"`
	Where  string `json:"where"` // pending, repo or machine
	Pass   bool   `json:"pass"`
	Detail string `json:"detail,omitempty"`
	// Result is admitted (a passing proposal entered), check_failed (a
	// proposal stays out), ok (a kept fact still holds) or stale (a kept
	// fact no longer holds).
	Result string `json:"result"`
}

// CheckReport is what `auto context check` did.
type CheckReport struct {
	Outcomes []CheckOutcome `json:"outcomes"`
	// Unchecked are facts with no check: only their dated evidence backs them.
	Unchecked []string `json:"unchecked,omitempty"`
}

// Stale names the kept facts whose check failed.
func (r CheckReport) Stale() []string {
	var out []string
	for _, o := range r.Outcomes {
		if o.Result == "stale" {
			out = append(out, o.ID)
		}
	}
	return out
}

// Check runs every fact's check. A pending proposal whose check passes is
// admitted without a person; one whose check fails stays out and is marked.
// A kept fact whose check fails is reported stale.
func (s Store) Check(ctx context.Context, env []string, now time.Time) (CheckReport, error) {
	var rep CheckReport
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
			pass, detail := RunCheck(ctx, s.Root, f, env)
			o := CheckOutcome{ID: f.ID, Check: f.Check, Where: l.where, Pass: pass, Detail: detail}
			switch {
			case l.where == "pending" && pass:
				o.Result = "admitted"
				admitted[f.ID] = true
				if _, err := s.Approve(f.ID, AdmittedByCheck, now); err != nil {
					return rep, err
				}
			case l.where == "pending":
				o.Result = "check_failed"
				f.CheckFailed = now.UTC().Format(time.RFC3339) + ": " + detail
				if err := s.savePending(f); err != nil {
					return rep, err
				}
			case pass:
				o.Result = "ok"
			default:
				o.Result = "stale"
			}
			rep.Outcomes = append(rep.Outcomes, o)
		}
	}
	return rep, nil
}

// RunCheck proves a fact again. The forms are scan:<detector> (the detector
// still finds the fact), skip:<package> (the package's tests still all
// skip), env:<NAME> (the shell still sets it) and cmd:<command> (the shell
// command exits 0).
func RunCheck(ctx context.Context, root string, f Fact, env []string) (bool, string) {
	kind, arg, _ := strings.Cut(f.Check, ":")
	arg = strings.TrimSpace(arg)
	switch kind {
	case "scan":
		facts, ok := RunDetector(root, arg)
		if !ok {
			return false, "unknown detector " + arg
		}
		for _, found := range facts {
			if found.ID == f.ID {
				return true, "the " + arg + " detector still finds it"
			}
		}
		return false, "the " + arg + " detector no longer finds it"
	case "env":
		for _, kv := range env {
			if strings.HasPrefix(kv, arg+"=") {
				return true, arg + " is set"
			}
		}
		return false, arg + " is not set"
	case "skip":
		return checkAllSkip(ctx, root, arg, env)
	case "cmd":
		return checkCommand(ctx, root, arg, env)
	}
	return false, "unknown check " + f.Check
}

func checkAllSkip(ctx context.Context, root, pkg string, env []string) (bool, string) {
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	step := verifygate.Step{Name: "go test", Argv: []string{"go", "test", "-json", "-count=1", pkg}, Dir: root, GoTestJSON: true}
	run := runStep(ctx, step, env, time.Now)
	for _, p := range run.Packages {
		if p.Package == pkg && p.AllSkipped() {
			return true, fmt.Sprintf("%d/%d tests still skip", p.Skipped, p.Tests)
		}
	}
	return false, pkg + " no longer skips every test"
}

func checkCommand(ctx context.Context, root, command string, env []string) (bool, string) {
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	argv := []string{"sh", "-c", command}
	if runtime.GOOS == "windows" {
		argv = []string{"cmd", "/c", command}
	}
	run := runStep(ctx, verifygate.Step{Name: "check", Argv: argv, Dir: root}, env, time.Now)
	if run.Error == "" {
		return true, "`" + command + "` exited 0"
	}
	return false, "`" + command + "` " + run.Error
}
