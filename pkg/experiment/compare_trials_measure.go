package experiment

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"

	"github.com/insajin/autopus-adk/pkg/replay"
)

type trialDecision struct {
	Actual *string  `json:"actual"`
	Metric *float64 `json:"metric"`
	Unit   string   `json:"unit"`
}

func (s Comparison) sample(ctx context.Context, digest, sha string, inputs []string) ([]string, error) {
	dir, err := replay.ExtractTree(ctx, s.Root, sha)
	if err != nil {
		return nil, err
	}
	// autopus:allow unsafe-write remove only the private snapshot allocated by ExtractTree
	defer func() { _ = os.RemoveAll(dir) }()
	if h, e := driverDigest(s.Driver); e != nil || h != digest {
		return nil, errors.New("driver changed before execution")
	}
	lines, err := replay.RunExecutable(ctx, dir, s.Driver, inputs)
	if err != nil {
		return nil, errors.New("driver failed or returned an invalid decision count")
	}
	if h, e := driverDigest(s.Driver); e != nil || h != digest {
		return nil, errors.New("driver changed during execution")
	}
	return lines, nil
}

func (s Comparison) measure(ctx context.Context, digest string, r *TrialResult) error {
	var inputs []string
	for _, c := range s.Cases {
		inputs = append(inputs, c.Input)
		r.Outcomes = append(r.Outcomes, TrialOutcome{ID: c.ID, Kind: c.Kind})
	}
	var samples []float64
	for n := 0; n < s.Runs; n++ {
		lines, err := s.sample(ctx, digest, r.Commit, inputs)
		if err != nil {
			return fmt.Errorf("run %d: %w", n+1, err)
		}
		total := 0.
		for i, line := range lines {
			var d trialDecision
			c := s.Cases[i]
			if DecodeEvidence([]byte(line), &d) != nil || d.Actual == nil {
				return fmt.Errorf("invalid driver result for %q", c.ID)
			}
			pass := *d.Actual == c.Expected
			if pass {
				r.Outcomes[i].Passed++
			}
			if r.Role == "baseline" {
				if c.Kind == "original" || c.Kind == "related" {
					if pass || (c.Kind == "original" && s.CandidateID != "" && *d.Actual != s.OriginalActual) {
						return fmt.Errorf("failure not reproduced for %q", c.ID)
					}
				} else if !pass {
					return fmt.Errorf("baseline contract failed for %q", c.ID)
				}
			}
			if c.Kind == "benchmark" {
				if d.Metric == nil || *d.Metric < 0 || d.Unit != s.Unit {
					return fmt.Errorf("missing metric or mismatched unit for %q", c.ID)
				}
				total += *d.Metric
			}
		}
		if math.IsInf(total, 0) {
			return errors.New("benchmark overflow")
		}
		samples = append(samples, total)
	}
	value := median(samples)
	if math.IsInf(value, 0) {
		return errors.New("median overflow")
	}
	r.Value = &value
	return nil
}
