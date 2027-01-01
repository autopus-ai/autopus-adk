package changemutate

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/qa/mutate"
)

// ValueReport compares actual test results within this run. It makes no
// inference about other changes or the behavior of tests run in isolation.
type ValueReport struct {
	Undetermined []int          `json:"undetermined,omitzero"`
	Packages     []string       `json:"packages,omitempty"`
	Complete     bool           `json:"complete"`
	Tests        []TestEvidence `json:"tests"`
}

// TestEvidence uses one-based indexes into Report.Outcomes so even two
// identical expressions on the same source line are distinguishable.
type TestEvidence struct {
	// Additional is present only for new tests in a complete comparison.
	Origin          string `json:"origin,omitempty"`
	Additional      []int  `json:"additional,omitzero"`
	ReviewCandidate bool   `json:"review_candidate,omitempty"`

	Test        string   `json:"test"`
	Baseline    string   `json:"baseline"`
	Detected    []int    `json:"detected"`
	Missed      []int    `json:"missed"`
	Unjudged    []int    `json:"unjudged"`
	Unique      []int    `json:"unique"`
	OverlapWith []string `json:"overlap_with"`
}

func (t *target) testName(root string, id goTest) string {
	name := id.pkg
	if id.name != "" {
		name += "." + id.name
	}
	if module, err := filepath.Rel(root, t.modDir); err == nil && module != "." {
		name = filepath.ToSlash(module) + ":" + name
	}
	return name
}

func testValue(root string, targets []*target, queue []queued, runs []execution, r Report) *ValueReport {
	v := &ValueReport{
		Tests:    []TestEvidence{},
		Complete: len(runs) > 0 && r.Capped == 0 && len(r.Skipped)+len(r.NoTest)+len(r.NotBuilt)+len(r.Unsupported) == 0,
	}
	rows := make(map[string]*TestEvidence)
	for _, t := range targets {
		for _, g := range t.groups {
			pkg := t.testName(root, goTest{pkg: g.pkg})
			if !slices.Contains(v.Packages, pkg) {
				v.Packages = append(v.Packages, pkg)
			}
		}
		for id, baseline := range t.baseline {
			name := t.testName(root, id)
			if prior := rows[name]; prior != nil && (prior.Baseline != baseline || prior.Origin != t.origins[id]) {
				baseline = "inconsistent"
			}
			rows[name] = &TestEvidence{
				Origin: t.origins[id], Test: name, Baseline: baseline, Detected: []int{}, Missed: []int{},
				Unique: []int{}, Unjudged: []int{}, OverlapWith: []string{},
			}
			if baseline != "pass" || (t.origins != nil && t.origins[id] == "") {
				v.Complete = false
			}
		}
	}
	if len(v.Packages) > 0 {
		v.Undetermined = []int{}
	}
	for i, run := range runs {
		if !attribute(root, queue[i].t, run, rows, i+1) {
			if v.Undetermined != nil {
				v.Undetermined = append(v.Undetermined, i+1)
			}
			v.Complete = false
		}
	}
	for _, name := range slices.Sorted(maps.Keys(rows)) {
		v.Tests = append(v.Tests, *rows[name])
	}
	return v
}

// attribute requires an observed pass or failure for every eligible test
// before a single failure can be counted as unique for this mutant.
func attribute(root string, t *target, run execution, rows map[string]*TestEvidence, n int) bool {
	judged := run.Verdict == mutate.Survived || (run.Verdict == mutate.Killed && run.KilledBy != "timeout")
	complete := judged
	var failed []*TestEvidence
	for id, baseline := range t.baseline {
		row := rows[t.testName(root, id)]
		if baseline != "pass" || row.Baseline != "pass" {
			complete = false
			continue
		}
		switch {
		case judged && run.results[id] == "fail" && run.Verdict == mutate.Killed:
			row.Detected = append(row.Detected, n)
			failed = append(failed, row)
		case judged && run.results[id] == "pass":
			row.Missed = append(row.Missed, n)
		default:
			row.Unjudged = append(row.Unjudged, n)
			complete = false
		}
	}
	if run.Verdict == mutate.Killed && len(failed) == 0 {
		return false
	}
	if complete && len(failed) == 1 {
		failed[0].Unique = append(failed[0].Unique, n)
	}
	return complete
}

// Only nonempty, identical detection sets over identical trials justify
// comparing two tests. Sharing a single kill does not make them redundant.
func (v *ValueReport) compare() {
	groups := map[string][]int{}
	for i, row := range v.Tests {
		if len(row.Detected) == 0 {
			continue
		}
		key := fmt.Sprint(row.Detected, row.Missed)
		groups[key] = append(groups[key], i)
	}
	for _, group := range groups {
		for _, i := range group {
			for _, j := range group {
				if i != j {
					v.Tests[i].OverlapWith = append(v.Tests[i].OverlapWith, v.Tests[j].Test)
				}
			}
		}
	}
}

func (v *ValueReport) writeText(b *strings.Builder, outcomes []mutate.Outcome) {
	fmt.Fprintf(b, "Test value (complete=%t, selected Go tests only, baseline is the unmutated work tree):\n", v.Complete)
	if len(v.Packages) > 0 {
		fmt.Fprintf(b, "  Undetermined: %v (incomplete, skipped or invalid trials)\n", v.Undetermined)
		fmt.Fprintf(b, "  Compared packages: %s (edited tests count as existing; separate processes for new tests)\n", strings.Join(v.Packages, ", "))
	}
	for i, o := range outcomes {
		fmt.Fprintf(b, "  #%d %s:%d %s [%s]\n", i+1, o.File, o.Line, Describe(o.Mutant), o.Verdict)
	}
	for _, row := range v.Tests {
		fmt.Fprintf(b, "  %s baseline=%s detected=%v missed=%v unique=%v unjudged=%v", row.Test, row.Baseline, row.Detected, row.Missed, row.Unique, row.Unjudged)
		if row.Origin != "" {
			fmt.Fprintf(b, " origin=%s", row.Origin)
		}
		if row.Additional != nil {
			fmt.Fprintf(b, " additional=%v", row.Additional)
		}
		if row.ReviewCandidate {
			b.WriteString(" review candidate: no additional detections over existing tests")
		}
		if row.Baseline == "fail" {
			b.WriteString(" failed before mutation, verify the baseline before judging this test")
		}
		if len(row.OverlapWith) > 0 {
			fmt.Fprintf(b, " overlap with %s", strings.Join(row.OverlapWith, ", "))
		}
		b.WriteByte('\n')
	}
	if !v.Complete {
		b.WriteString("  Incomplete evidence. Overlap candidates withheld.\n")
	}
	b.WriteString("  Unique and overlapping detections apply only to the mutants and tests observed here. Review test intent separately.\n")
}
