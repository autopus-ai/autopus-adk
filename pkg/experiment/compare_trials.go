package experiment

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// TrialCase supplies the oracle outside the tree being evaluated.
type TrialCase struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Input    string `json:"input"`
	Expected string `json:"expected"`
}

type Comparison struct {
	Root, Driver, Base, Final string
	Trials                    []string
	Metric, Unit              string
	Target                    float64
	Direction                 Direction
	Runs                      int
	Cases                     []TrialCase
	CandidateID               string
	OriginalActual            string
}

type TrialOutcome struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Passed int    `json:"passed"`
}

type TrialResult struct {
	Role          string         `json:"role"`
	Commit        string         `json:"commit"`
	Diff          string         `json:"diff"`
	Outcomes      []TrialOutcome `json:"cases"`
	ElapsedMS     int64          `json:"elapsed_ms"`
	Value         *float64       `json:"value"`
	Delta         *float64       `json:"delta"`
	ChangePercent *float64       `json:"change_percent"`
	RootFixed     bool           `json:"root_fixed"`
	Qualified     bool           `json:"qualified"`
	MeetsGoal     bool           `json:"meets_goal"`
	Failure       string         `json:"failure,omitempty"`
}

type TrialReport struct {
	CandidateID string        `json:"candidate_id,omitempty"`
	DriverHash  string        `json:"driver_sha256"`
	CasesHash   string        `json:"cases_sha256"`
	Metric      string        `json:"metric"`
	Unit        string        `json:"unit"`
	Direction   string        `json:"direction"`
	Target      float64       `json:"target"`
	Runs        int           `json:"runs"`
	Results     []TrialResult `json:"results"`
	Achieved    bool          `json:"achieved"`
}

func (s Comparison) validate() error {
	if len(s.Trials) == 0 || len(s.Trials) > 16 || s.Runs < 1 || s.Runs > 50 || len(s.Cases) > 512 {
		return errors.New("require 1–16 trials, 1–50 runs and at most 512 cases")
	}
	if strings.TrimSpace(s.Metric) == "" || strings.TrimSpace(s.Unit) == "" || math.IsNaN(s.Target) || math.IsInf(s.Target, 0) || s.Target < 0 {
		return errors.New("require metric, unit and a finite nonnegative target")
	}
	ids, inputs := map[string]bool{}, map[string]bool{}
	kinds := map[string]int{}
	for _, c := range s.Cases {
		if strings.TrimSpace(c.ID) == "" || ids[c.ID] || inputs[c.Input] {
			return errors.New("case IDs and inputs must be distinct")
		}
		switch c.Kind {
		case "original", "related", "control", "benchmark":
		default:
			return fmt.Errorf("invalid case kind %q", c.Kind)
		}
		ids[c.ID], inputs[c.Input] = true, true
		kinds[c.Kind]++
	}
	if kinds["benchmark"] == 0 {
		return errors.New("a benchmark case is required")
	}
	if s.CandidateID != "" || kinds["original"]+kinds["related"] > 0 {
		if kinds["original"] != 1 || kinds["related"] == 0 {
			return errors.New("require one original failure and at least one related case")
		}
	}
	return nil
}

func gitSnapshot(ctx context.Context, root string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (s Comparison) revisions(ctx context.Context) ([]TrialResult, error) {
	refs := append([]string{s.Base}, s.Trials...)
	if s.Final != "" {
		refs = append(refs, s.Final)
	}
	var out []TrialResult
	for i, ref := range refs {
		sha, err := gitSnapshot(ctx, s.Root, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
		if err != nil {
			return nil, fmt.Errorf("revision %q: %w", ref, err)
		}
		r := TrialResult{Commit: sha, Role: "baseline"}
		if i > 0 {
			base := out[0].Commit
			r.Role = "trial"
			if i == len(refs)-1 && s.Final != "" {
				r.Role = "final"
			}
			if _, err = gitSnapshot(ctx, s.Root, "merge-base", "--is-ancestor", base, sha); err != nil {
				return nil, fmt.Errorf("%q must descend from the baseline", ref)
			}
			for _, prev := range out {
				if prev.Commit == sha {
					return nil, errors.New("each revision requires a distinct commit")
				}
				if r.Role == "final" && prev.Role == "trial" {
					_, e := gitSnapshot(ctx, s.Root, "merge-base", "--is-ancestor", prev.Commit, sha)
					var exit *exec.ExitError
					if !errors.As(e, &exit) || exit.ExitCode() != 1 {
						return nil, errors.New("final implementation must not contain a trial commit")
					}
				}
			}
			r.Diff, err = gitSnapshot(ctx, s.Root, "diff", "--no-ext-diff", "--shortstat", base, sha, "--")
			if err != nil || r.Diff == "" {
				return nil, fmt.Errorf("%q has no measurable diff from baseline", ref)
			}
		}
		out = append(out, r)
	}
	return out, nil
}

func driverDigest(file string) (string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

// CompareTrials never updates refs or the caller's files. A trusted driver
// runs in fresh checkouts. These isolate edits, not hostile programs.
func CompareTrials(ctx context.Context, s Comparison) (TrialReport, error) {
	var report TrialReport
	if err := s.validate(); err != nil {
		return report, err
	}
	abs, err := filepath.Abs(s.Driver)
	if err != nil {
		return report, err
	}
	s.Driver = abs
	info, err := os.Stat(abs)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 256<<20 {
		return report, errors.New("driver must be a regular executable up to 256 MiB")
	}
	digest, err := driverDigest(abs)
	if err != nil {
		return report, err
	}
	revisions, err := s.revisions(ctx)
	if err != nil {
		return report, err
	}
	raw, _ := json.Marshal(s.Cases)
	report = TrialReport{CandidateID: s.CandidateID, DriverHash: digest, CasesHash: fmt.Sprintf("%x", sha256.Sum256(raw)), Metric: s.Metric, Unit: s.Unit, Target: s.Target, Direction: s.Direction.String(), Runs: s.Runs}
	for _, r := range revisions {
		start := time.Now()
		err := s.measure(ctx, digest, &r)
		r.ElapsedMS = time.Since(start).Milliseconds()
		if err != nil {
			r.Failure = err.Error()
		} else if r.Role == "baseline" {
			r.Qualified = true
		} else if report.Results[0].Qualified {
			s.score(&r, *report.Results[0].Value)
		}
		report.Results = append(report.Results, r)
		if r.Role == "final" {
			report.Achieved = r.MeetsGoal
		}
		if ctx.Err() != nil {
			return report, ctx.Err()
		}
	}
	if !report.Results[0].Qualified {
		return report, errors.New("invalid baseline")
	}
	return report, nil
}

func (s Comparison) score(r *TrialResult, baseline float64) {
	for _, o := range r.Outcomes {
		if o.Passed != s.Runs {
			return
		}
	}
	r.Qualified = true
	for _, o := range r.Outcomes {
		if o.Kind == "original" {
			r.RootFixed = true
		}
	}
	diff := *r.Value - baseline
	r.Delta = &diff
	if baseline > 0 {
		pct := diff / baseline * 100
		if !math.IsInf(pct, 0) {
			r.ChangePercent = &pct
		}
	}
	r.MeetsGoal = *r.Value == s.Target || s.Direction.IsBetter(*r.Value, s.Target)
}
