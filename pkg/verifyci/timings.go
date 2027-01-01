package verifyci

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
)

// TestDuration is a single completed test. A parent's elapsed time can
// include its subtests, so these rows are never summed into a time saving.
type TestDuration struct {
	Package string  `json:"package"`
	Test    string  `json:"test"`
	Status  string  `json:"status"`
	Seconds float64 `json:"seconds"`
}

// SetupTiming sums only durations explicitly reported by the test.
type SetupTiming struct {
	Package  string   `json:"package"`
	Name     string   `json:"name"`
	Evidence string   `json:"evidence"`
	Calls    int      `json:"calls"`
	Tests    []string `json:"tests"`
	Seconds  float64  `json:"seconds"`
}

type TimingReport struct {
	Tests      []TestDuration   `json:"tests"`
	Setup      []SetupTiming    `json:"setup"`
	Candidates []SetupCandidate `json:"setup_candidates"`
	measured   map[setupKey]*setupObservations
}

type setupKey struct{ pkg, name string }
type setupObservations struct {
	elapsed time.Duration
	calls   int
	tests   map[string]bool
}

var setupName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,95}$`)

func (r *TimingReport) recordSetup(e observedEvent) error {
	name, value, _ := strings.Cut(e.Value, " ")
	elapsed, err := time.ParseDuration(value)
	if !setupName.MatchString(name) || err != nil || elapsed < 0 {
		return errors.New("expected autopus.setup attribute: helper duration")
	}
	key := setupKey{e.Package, name}
	o := r.measured[key]
	if o == nil {
		o = &setupObservations{tests: map[string]bool{}}
		r.measured[key] = o
	}
	if o.elapsed+elapsed < o.elapsed {
		return errors.New("setup duration overflow")
	}
	o.calls++
	o.elapsed += elapsed
	o.tests[e.Test] = true
	return nil
}

// ReadTimings consumes one complete go test -json stream. Test failures
// remain visible; malformed and partial streams never become a report.
func ReadTimings(in io.Reader) (TimingReport, error) {
	r := TimingReport{Tests: []TestDuration{}, Setup: []SetupTiming{}, Candidates: []SetupCandidate{}, measured: map[setupKey]*setupObservations{}}
	if _, err := scanPackages(in, io.Discard, &r); err != nil {
		return TimingReport{}, fmt.Errorf("invalid go test -json stream: %w", err)
	}
	if len(r.Tests) == 0 {
		return TimingReport{}, errors.New("no finished tests in go test -json stream")
	}
	slices.SortStableFunc(r.Tests, func(a, b TestDuration) int {
		return cmp.Or(cmp.Compare(b.Seconds, a.Seconds), strings.Compare(a.Package, b.Package), strings.Compare(a.Test, b.Test))
	})
	for key, o := range r.measured {
		if o.calls < 2 {
			continue
		}
		row := SetupTiming{Package: key.pkg, Name: key.name, Evidence: "measured", Calls: o.calls, Seconds: o.elapsed.Seconds()}
		for name := range o.tests {
			row.Tests = append(row.Tests, name)
		}
		slices.Sort(row.Tests)
		r.Setup = append(r.Setup, row)
	}
	slices.SortFunc(r.Setup, func(a, b SetupTiming) int {
		return cmp.Or(cmp.Compare(b.Seconds, a.Seconds), strings.Compare(a.Package, b.Package), strings.Compare(a.Name, b.Name))
	})
	return r, nil
}
