package projctx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/insajin/autopus-adk/pkg/config"
)

// DefaultProbeTimeout bounds a whole probe run.
const DefaultProbeTimeout = 30 * time.Minute

// ProbeOptions configure one observed run.
type ProbeOptions struct {
	// Timeout bounds the whole run; the step running when it passes is
	// killed with its process group. Each go test binary gets it as its
	// -timeout, so go's own 10m default does not cut a package short.
	Timeout time.Duration
	// Budget is the Stop hook's verify budget; zero reads
	// hooks.verify_stop_budget from autopus.yaml.
	Budget time.Duration
	Env    []string
	// Progress receives each command before it runs and its result after.
	Progress io.Writer
	// Version is the installed auto's version.
	Version string
	Now     func() time.Time
	// RunID names this run; a proposal a second run observes is admitted.
	RunID string
}

// ProbeResult is what one run observed.
type ProbeResult struct {
	Root        string        `json:"root"`
	RunID       string        `json:"run_id"`
	Budget      time.Duration `json:"budget"`
	Steps       []StepRun     `json:"steps"`
	TimedOut    bool          `json:"timed_out,omitempty"`
	Interrupted bool          `json:"interrupted,omitempty"`
	Proposals   []Fact        `json:"proposals"`
	Notes       []string      `json:"notes,omitempty"`
}

// FailedSteps names the steps that ran and did not pass.
func (r ProbeResult) FailedSteps() []string {
	var out []string
	for _, s := range r.Steps {
		if s.Failed() {
			out = append(out, s.Name)
		}
	}
	return out
}

// Probe runs the local verification once and proposes what it observed. A
// failing, timed-out or interrupted (Ctrl-C) step still contributes what it
// showed before; an interrupt kills the step's whole process group at once.
func Probe(ctx context.Context, root string, opts ProbeOptions) ProbeResult {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultProbeTimeout
	}
	if opts.Progress == nil {
		opts.Progress = io.Discard
	}
	if opts.RunID == "" {
		opts.RunID = strconv.FormatInt(opts.Now().UnixNano(), 36) + "-" + strconv.Itoa(os.Getpid())
	}
	res := ProbeResult{Root: root, RunID: opts.RunID, Budget: opts.Budget, Steps: []StepRun{}, Proposals: []Fact{}}
	if res.Budget <= 0 {
		res.Budget = config.DefaultVerifyStopBudget
		if cfg, err := config.LoadPreview(root); err == nil {
			if b, err := cfg.Hooks.VerifyStopBudgetDuration(); err == nil {
				res.Budget = b
			}
		}
	}
	sigCtx, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	runCtx, cancel := context.WithTimeout(sigCtx, opts.Timeout)
	defer cancel()
	repo := LoadRepo(root)
	steps := probeSteps(runCtx, repo, opts.Timeout)
	if len(steps) == 0 {
		res.Notes = append(res.Notes, "로컬 검증이 실행할 단계가 없습니다: Go 모듈, package.json, Cargo.toml, pytest 설정 아래의 소스를 찾지 못했습니다")
	}
	se := &stepEnv{now: opts.Now, declares: repo.declaresTests,
		hard: func() bool { return errors.Is(sigCtx.Err(), context.Canceled) }}
	for _, ps := range steps {
		if runCtx.Err() != nil {
			res.TimedOut = res.TimedOut || errors.Is(runCtx.Err(), context.DeadlineExceeded)
			res.Interrupted = res.Interrupted || errors.Is(sigCtx.Err(), context.Canceled)
			res.Steps = append(res.Steps, StepRun{Name: ps.step.Name, Command: localize(displayCommand(ps.step.Argv), root),
				Skipped: true, Error: "not run: the probe stopped"})
			continue
		}
		fmt.Fprintf(opts.Progress, "실행: %s\n", localize(ps.display(), root))
		run := runStep(runCtx, ps.step, opts.Env, se)
		run.Command = localize(ps.display(), root)
		if ps.prep != nil && run.Failed() && !run.TimedOut && !run.Interrupted && ps.prep.explains(run) {
			run.Prepared, run.Skipped = ps.prep.via, true
			run.Error = "needs CI's preparation (`" + ps.prep.via + "`) first; probe does not run it"
		}
		res.TimedOut = res.TimedOut || run.TimedOut
		res.Interrupted = res.Interrupted || run.Interrupted
		fmt.Fprintf(opts.Progress, "  %s (%s)\n", stepVerdict(run), roundDuration(run.Elapsed))
		res.Steps = append(res.Steps, run)
	}
	now := opts.Now().UTC()
	facts := runFacts(res, steps, now)
	facts = append(facts, ambientFacts(opts.Env, goEnvChanged(ctx, root, opts.Env), SkipEnvNames(repo))...)
	facts = append(facts, toolFacts(root, opts.Version)...)
	local := MachinePaths(root)
	for _, f := range uniqueIDs(facts) {
		f.Claim = localize(f.Claim, root)
		for i, e := range f.Evidence {
			f.Evidence[i] = localize(e, root)
		}
		f.Source, f.Scope = SourceProbe, Classify(f, local)
		f = f.Labelled()
		if f.ObservedAt.IsZero() {
			f.ObservedAt = now
		}
		res.Proposals = append(res.Proposals, f)
	}
	return res
}

func stepVerdict(s StepRun) string {
	switch {
	case s.Skipped:
		return "건너뜀: " + s.Error
	case s.Error != "":
		return "실패: " + s.Error
	}
	return "통과"
}

// roundDuration keeps a duration readable: whole seconds from ten seconds
// up, hundredths below.
func roundDuration(d time.Duration) time.Duration {
	if d >= 10*time.Second {
		return d.Round(time.Second)
	}
	return d.Round(10 * time.Millisecond)
}
