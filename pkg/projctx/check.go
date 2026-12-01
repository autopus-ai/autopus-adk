package projctx

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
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
				o.Pass, o.Detail = c.run(ctx, f)
				o.Result = verdict(l.where, o.Pass)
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
				if opt.RetireStale && l.where == "repo" && o.Detail != notRunCmd {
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

func verdict(where string, pass bool) string {
	switch {
	case where == "pending" && pass:
		return ResultAdmitted
	case where == "pending":
		return ResultCheckFailed
	case pass:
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

// checker runs checks, loading the repository and running each detector
// at most once per check run.
type checker struct {
	root     string
	env      []string
	allowCmd bool
	progress io.Writer
	repo     *Repo
	found    map[string][]Fact
	goenv    map[string]string
}

// RunCheck proves one fact again (cmd: checks included), for callers that
// already decided it may run.
func RunCheck(ctx context.Context, root string, f Fact, env []string) (bool, string) {
	return (&checker{root: root, env: env, allowCmd: true, progress: io.Discard}).run(ctx, f)
}

// run proves a fact again. The forms are scan:<detector> (the detector
// still finds the fact), skip:<package> (the package's tests still all
// skip), env:<NAME> (the shell still sets it) and cmd:<command> (the shell
// command exits 0).
func (c *checker) run(ctx context.Context, f Fact) (bool, string) {
	kind, arg, _ := strings.Cut(f.Check, ":")
	arg = strings.TrimSpace(arg)
	switch kind {
	case "scan":
		facts, ok := c.detect(arg)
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
		for _, kv := range c.env {
			if strings.HasPrefix(kv, arg+"=") {
				return true, arg + " is set"
			}
		}
		if c.goenv == nil {
			c.goenv = goEnvChanged(ctx, c.root, c.env)
		}
		if c.goenv[arg] != "" {
			return true, arg + " is set in go env"
		}
		return false, arg + " is not set"
	case "skip":
		return c.checkAllSkip(ctx, arg)
	case "cmd":
		if !c.allowCmd {
			return false, notRunCmd
		}
		fmt.Fprintf(c.progress, "실행 (%s의 검사): %s\n", f.ID, arg)
		return checkCommand(ctx, c.root, arg, c.env)
	}
	return false, "unknown check " + f.Check
}

func (c *checker) loaded() *Repo {
	if c.repo == nil {
		c.repo, c.found = LoadRepo(c.root), map[string][]Fact{}
	}
	return c.repo
}

func (c *checker) detect(id string) ([]Fact, bool) {
	c.loaded()
	if facts, ok := c.found[id]; ok {
		return facts, true
	}
	facts, ok := runDetector(c.repo, id)
	if ok {
		c.found[id] = facts
	}
	return facts, ok
}

// checkAllSkip runs the package of a skip: check, written
// "<import path>[ -tags <tag>][ in <module dir>]", and passes while every
// test in it still skips.
func (c *checker) checkAllSkip(ctx context.Context, target string) (bool, string) {
	ctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	target, dir, _ := strings.Cut(target, " in ")
	pkg, tag, _ := strings.Cut(target, " -tags ")
	if dir == "" {
		dir = "."
	}
	step := verifygate.Step{Name: "go test", Argv: append(goTestArgv(nil, CheckTimeout, tag), pkg),
		Dir: filepath.Join(c.root, filepath.FromSlash(dir)), GoTestJSON: true}
	run := runStep(ctx, step, c.env, &stepEnv{declares: c.loaded().declaresTests})
	for _, p := range run.Packages {
		if p.Package == pkg && p.AllSkipped() {
			return true, "every test still skips"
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
	run := runStep(ctx, verifygate.Step{Name: "check", Argv: argv, Dir: root}, env, nil)
	if run.Error == "" {
		return true, "`" + command + "` exited 0"
	}
	return false, "`" + command + "` " + run.Error
}
