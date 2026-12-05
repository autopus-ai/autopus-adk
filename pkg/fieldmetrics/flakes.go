package fieldmetrics

import (
	"slices"
	"sort"
	"time"
)

// A flake is a test that failed and then passed on the same commit: on a
// rerun of a CI job, or in the Stop hook's check of a failure on HEAD, which
// runs the test more than once there. The ledger only reports: nothing is
// skipped or quarantined because of it.

// MinFlakes is how many recorded flakes make a test worth listing.
const MinFlakes = 2

// Flake sources.
const (
	FlakeLocal = "local" // the Stop hook's runs on HEAD
	FlakeCI    = "ci"    // a CI rerun, read through gh
)

// FlakeEvent is one observed flake of test on commit. key names the
// observation (a CI run attempt, a local run), so scanning it again does
// not count it twice; seconds is the failed run's time, 0 when unknown.
func FlakeEvent(at time.Time, test, commit, source, key, ref string, seconds float64) Event {
	return Event{At: at, Kind: TestFlake, Subject: test, Commit: commit, Source: source,
		Key: source + ":" + key + ":" + test, Detail: ref, Seconds: seconds}
}

// Flake is a test's recorded flakes.
type Flake struct {
	Test       string    `json:"test"`
	Count      int       `json:"count"`
	First      time.Time `json:"first_seen"`
	Last       time.Time `json:"last_seen"`
	Commits    []string  `json:"commits"`
	Sources    []string  `json:"sources"`
	MaxSeconds float64   `json:"max_failed_seconds,omitempty"`
	LastRef    string    `json:"last_ref,omitempty"`
}

// Flakes are the tests with at least min recorded flakes at or after
// since, the most flaky first.
func Flakes(events []Event, since time.Time, min int) []Flake {
	by := map[string]*Flake{}
	for _, e := range latestByKey(events, TestFlake, since) {
		f := by[e.Subject]
		if f == nil {
			f = &Flake{Test: e.Subject, First: e.At}
			by[e.Subject] = f
		}
		f.Count++
		f.Last, f.LastRef = e.At, e.Detail
		if e.Commit != "" && !slices.Contains(f.Commits, e.Commit) {
			f.Commits = append(f.Commits, e.Commit)
		}
		if e.Source != "" && !slices.Contains(f.Sources, e.Source) {
			f.Sources = append(f.Sources, e.Source)
		}
		f.MaxSeconds = max(f.MaxSeconds, e.Seconds)
	}
	out := []Flake{}
	for _, f := range by {
		if f.Count >= min {
			out = append(out, *f)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Test < out[j].Test
	})
	return out
}
