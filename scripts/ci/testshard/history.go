package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
)

type planInputs struct {
	names           []string
	total, maxBytes int
	skip            *regexp.Regexp
}

// Each shard must use the same immutable history. Read top-level passes
// only, as a parent's elapsed time already includes its subtests.
func (in planInputs) weights(path, pkg string) (map[string]float64, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	samples := map[string][]float64{}
	scan := bufio.NewScanner(f)
	scan.Buffer(nil, 1<<20)
	complete := false
	for scan.Scan() {
		var event struct {
			Package, Test, Action string
			Elapsed               *float64
		}
		if err := json.Unmarshal(scan.Bytes(), &event); err != nil {
			return nil, 0, fmt.Errorf("invalid go test -json: %w", err)
		}
		if event.Package != pkg {
			continue
		}
		if event.Action == "fail" || event.Action == "build-fail" {
			return nil, 0, errors.New("history contains a failed run")
		}
		complete = event.Action == "pass" && event.Test == ""
		if event.Action != "pass" || !runnableName.MatchString(event.Test) {
			continue
		}
		if event.Elapsed == nil || *event.Elapsed < 0 {
			return nil, 0, errors.New("invalid elapsed time")
		}
		samples[event.Test] = append(samples[event.Test], *event.Elapsed)
	}
	if err := scan.Err(); err != nil {
		return nil, 0, err
	}
	if !complete {
		return nil, 0, errors.New("missing successful package result")
	}
	durations := map[string]float64{}
	var known []float64
	for _, name := range in.names {
		if in.skip != nil && in.skip.MatchString(name) {
			continue
		}
		if times := samples[name]; len(times) > 0 {
			sort.Float64s(times)
			durations[name] = times[(len(times)-1)/2]
			if durations[name] > 0 {
				known = append(known, durations[name])
			}
		}
	}
	if len(known) == 0 {
		return nil, 0, errors.New("no usable test durations")
	}
	sort.Float64s(known)
	unknown := 0
	for _, name := range in.names {
		if _, seen := durations[name]; !seen && (in.skip == nil || !in.skip.MatchString(name)) {
			unknown++
			durations[name] = known[(len(known)-1)/2]
		}
	}
	return durations, unknown, nil
}

// Longest processing time first. Sorted names break ties deterministically.
// Skipped tests remain in the exact cover and carry zero estimated cost.
func (in planInputs) build(weights map[string]float64) (*plan, error) {
	var owners map[string]int
	if weights != nil {
		order := append([]string(nil), in.names...)
		sort.SliceStable(order, func(i, j int) bool { return weights[order[i]] > weights[order[j]] })
		loads := make([]float64, in.total)
		owners = make(map[string]int, len(order))
		for _, name := range order {
			if cost, ok := weights[name]; !ok || cost == 0 {
				// Spread zero-cost and skipped names independently of elapsed time.
				owners[name] = shardOf(name, in.total)
				continue
			}
			idx := 0
			for i, load := range loads {
				if load < loads[idx] {
					idx = i
				}
			}
			owners[name] = idx
			loads[idx] += weights[name]
		}
	}
	p, err := partition(in.names, in.total, in.maxBytes, owners)
	if err != nil {
		return nil, err
	}
	if err := p.verify(); err != nil {
		return nil, err
	}
	for i := range p.shards {
		if p.effective(i, in.skip) == 0 {
			return nil, fmt.Errorf("shard %d of %d has nothing left to run after -skip", i, in.total)
		}
	}
	return p, nil
}

func (in planInputs) selectPlan(path, pkg string, stderr io.Writer) (*plan, error) {
	if path != "" {
		w, unknown, err := in.weights(path, pkg)
		if err == nil {
			var p *plan
			p, err = in.build(w)
			if err == nil {
				fmt.Fprintf(stderr, "testshard: timing plan, %d tests estimated by median\n", unknown)
				return p, nil
			}
		}
		fmt.Fprintf(stderr, "testshard: hash fallback: %v\n", err)
	}
	return in.build(nil)
}

type estimate struct {
	Max    float64       `json:"max_seconds"`
	Total  float64       `json:"total_seconds"`
	Shards []estimateRow `json:"shards"`
}

type estimateRow struct {
	Index     int      `json:"index"`
	Tests     []string `json:"tests"`
	Effective int      `json:"effective"`
	Seconds   float64  `json:"seconds"`
}

func (in planInputs) estimate(p *plan, weights map[string]float64) estimate {
	var out estimate
	for i, names := range p.shards {
		row := estimateRow{Index: i, Tests: names, Effective: p.effective(i, in.skip)}
		for _, name := range names {
			row.Seconds += weights[name]
		}
		out.Max = max(out.Max, row.Seconds)
		out.Total += row.Seconds
		out.Shards = append(out.Shards, row)
	}
	return out
}

func (in planInputs) compare(path, pkg string, stdout io.Writer) error {
	w, unknown, err := in.weights(path, pkg)
	if err != nil {
		return err
	}
	base, err := in.build(nil)
	if err != nil {
		return err
	}
	timed, err := in.build(w)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(struct {
		Hash     estimate `json:"hash"`
		Balanced estimate `json:"balanced"`
		Imputed  int      `json:"imputed"`
		Model    string   `json:"model"`
	}{in.estimate(base, w), in.estimate(timed, w), unknown, "estimated sum of top-level elapsed seconds per shard, excluding setup"})
}
