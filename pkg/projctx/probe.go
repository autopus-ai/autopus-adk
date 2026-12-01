package projctx

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// DefaultProbeTimeout bounds a whole probe run.
const DefaultProbeTimeout = 30 * time.Minute

// ProbeOptions configure one observed run.
type ProbeOptions struct {
	// Timeout bounds the whole run; the step running when it passes is
	// killed with its process group.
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
}

// ProbeResult is what one run observed.
type ProbeResult struct {
	Root      string        `json:"root"`
	Budget    time.Duration `json:"budget"`
	Steps     []StepRun     `json:"steps"`
	TimedOut  bool          `json:"timed_out,omitempty"`
	Proposals []Fact        `json:"proposals"`
	Notes     []string      `json:"notes,omitempty"`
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
// failing or interrupted step still contributes what it showed before.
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
	res := ProbeResult{Root: root, Budget: opts.Budget}
	if res.Budget <= 0 {
		res.Budget = config.DefaultVerifyStopBudget
		if cfg, err := config.LoadPreview(root); err == nil {
			if b, err := cfg.Hooks.VerifyStopBudgetDuration(); err == nil {
				res.Budget = b
			}
		}
	}
	steps := probeSteps(ctx, root)
	if len(steps) == 0 {
		res.Notes = append(res.Notes, "로컬 검증이 실행할 단계가 없습니다 (Go, Node, Python, Rust 소스를 찾지 못함)")
	}
	runCtx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()
	for _, step := range steps {
		if runCtx.Err() != nil {
			res.TimedOut = true
			res.Steps = append(res.Steps, StepRun{Name: step.Name, Command: displayCommand(step.Argv), Skipped: true, Error: "not run: time limit reached"})
			continue
		}
		fmt.Fprintf(opts.Progress, "실행: %s\n", displayCommand(step.Argv))
		run := runStep(runCtx, step, opts.Env, opts.Now)
		res.TimedOut = res.TimedOut || run.TimedOut
		fmt.Fprintf(opts.Progress, "  %s (%s)\n", stepVerdict(run), roundDuration(run.Elapsed))
		res.Steps = append(res.Steps, run)
	}
	now := opts.Now().UTC()
	facts := append(runFacts(res, now), ambientFacts(opts.Env, SkipEnvNames(root))...)
	facts = append(facts, toolFacts(root, opts.Version)...)
	for _, f := range facts {
		f.Source = SourceProbe
		f.Scope = Classify(f, Home())
		if f.ObservedAt.IsZero() {
			f.ObservedAt = now
		}
		res.Proposals = append(res.Proposals, f)
	}
	return res
}

// probeSteps is the plan `auto verify` would run for a change to every
// source file git does not ignore, without the steps a later one repeats.
func probeSteps(ctx context.Context, root string) []verifygate.Step {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	var files []string
	if err == nil && len(out) > 0 {
		files = strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
	} else {
		files, _ = walkGoFiles(root)
	}
	var steps []verifygate.Step
	for _, s := range verifygate.Plan(root, files) {
		if !s.CoveredLater {
			steps = append(steps, s)
		}
	}
	return steps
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

// runFacts turn the observed steps into proposals: packages that pass
// with every test skipped, and packages or steps slower than the budget.
func runFacts(res ProbeResult, now time.Time) []Fact {
	var out []Fact
	date := now.Format("2006-01-02")
	for _, s := range res.Steps {
		if s.Skipped {
			continue
		}
		for _, p := range s.Packages {
			if p.AllSkipped() {
				why := ""
				if p.SkipLine != "" {
					why = fmt.Sprintf(" (%q)", p.SkipLine)
				}
				f := Fact{ID: Slug("probe-all-skip", p.Package), Check: "skip:" + p.Package,
					Claim: fmt.Sprintf("`go test` reports %s ok, but all %d of its tests skipped%s: a pass there proves nothing until "+
						"they get what they need.", p.Package, p.Tests, why),
					Evidence: []string{fmt.Sprintf("observed %s: %s passed with %d/%d tests skipped", date, p.Package, p.Skipped, p.Tests)}}
				if p.SkipLine != "" {
					f.Evidence = append(f.Evidence, "output: "+p.SkipLine)
				}
				out = append(out, f)
			}
			if p.Elapsed > res.Budget {
				verb := "takes"
				if p.Action == "" {
					verb = "did not finish in"
				}
				out = append(out, Fact{ID: Slug("probe-slow", p.Package),
					Claim: fmt.Sprintf("%s %s %s under `go test`, over the %s Stop-hook verify budget: the Stop hook cannot run it whole, "+
						"so commit a change there to a branch and let CI run the package.", p.Package, verb, roundDuration(p.Elapsed), roundDuration(res.Budget)),
					Evidence: []string{fmt.Sprintf("measured %s: %s %s (budget %s)", date, p.Package, roundDuration(p.Elapsed), roundDuration(res.Budget))}})
			}
		}
		if len(s.Packages) == 0 && s.Elapsed > res.Budget {
			out = append(out, Fact{ID: Slug("probe-slow-step", s.Name),
				Claim: fmt.Sprintf("The verification step `%s` takes %s, over the %s Stop-hook verify budget: the Stop hook cannot finish it.",
					s.Command, roundDuration(s.Elapsed), roundDuration(res.Budget)),
				Evidence: []string{fmt.Sprintf("measured %s: %s %s (budget %s)", date, s.Name, roundDuration(s.Elapsed), roundDuration(res.Budget))}})
		}
	}
	return out
}

// roundDuration keeps a duration readable: whole seconds from ten seconds
// up, hundredths below.
func roundDuration(d time.Duration) time.Duration {
	if d >= 10*time.Second {
		return d.Round(time.Second)
	}
	return d.Round(10 * time.Millisecond)
}
