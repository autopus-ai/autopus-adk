package harnessfb

import (
	"fmt"
	"strings"
)

// RuleEvidence is a labelled replay of the same cases through all rules.
// Omitted detector lists mean unknown coverage and are refused.
type RuleEvidence struct {
	Rules []string   `json:"rules"`
	Cases []RuleCase `json:"cases"`
}
type RuleCase struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	DetectedBy []string `json:"detected_by"`
}
type RuleCoverage struct {
	Rule           string   `json:"rule"`
	Unique         []string `json:"unique"`
	Shared         []string `json:"shared"`
	FalsePositives []string `json:"false_positives"`
	Advice         string   `json:"advice"`
}
type CoverageComparison struct {
	Mode       string         `json:"mode"`
	Rows       []RuleCoverage `json:"rules"`
	Without    []string       `json:"without"`
	Before     int            `json:"before"`
	After      int            `json:"after"`
	Lost       []string       `json:"lost"`
	Undetected []string       `json:"undetected"`
}

// CompareRules simulates simultaneous removal. Two individually redundant
// rules may together be the only detectors of one defect.
func CompareRules(e RuleEvidence, without []string) (CoverageComparison, error) {
	result := CoverageComparison{Mode: "advisory", Without: without, Lost: []string{}, Undetected: []string{}}
	if len(e.Cases) == 0 || len(e.Rules) == 0 {
		return result, fmt.Errorf("rules and cases are required")
	}
	index := map[string]*RuleCoverage{}
	result.Rows = make([]RuleCoverage, len(e.Rules))
	for i, id := range e.Rules {
		if strings.TrimSpace(id) == "" || index[id] != nil {
			return result, fmt.Errorf("duplicate or empty rule ID")
		}
		index[id] = &result.Rows[i]
		*index[id] = RuleCoverage{Rule: id, Unique: []string{}, Shared: []string{}, FalsePositives: []string{}}
	}
	removed := map[string]bool{}
	for _, id := range without {
		if index[id] == nil || removed[id] {
			return result, fmt.Errorf("unknown or duplicate removal %q", id)
		}
		removed[id] = true
	}
	cases := map[string]bool{}
	for _, c := range e.Cases {
		if strings.TrimSpace(c.ID) == "" || cases[c.ID] || c.DetectedBy == nil || (c.Kind != "defect" && c.Kind != "clean") {
			return result, fmt.Errorf("invalid or incomplete case %q", c.ID)
		}
		cases[c.ID] = true
		remain := false
		seen := map[string]bool{}
		for _, id := range c.DetectedBy {
			row := index[id]
			if row == nil || seen[id] {
				return result, fmt.Errorf("invalid detector for %q", c.ID)
			}
			seen[id] = true
			remain = remain || !removed[id]
			switch {
			case c.Kind == "clean":
				row.FalsePositives = append(row.FalsePositives, c.ID)
			case len(c.DetectedBy) == 1:
				row.Unique = append(row.Unique, c.ID)
			default:
				row.Shared = append(row.Shared, c.ID)
			}
		}
		if c.Kind == "clean" {
			continue
		}
		if len(seen) == 0 {
			result.Undetected = append(result.Undetected, c.ID)
			continue
		}
		result.Before++
		if remain {
			result.After++
		} else {
			result.Lost = append(result.Lost, c.ID)
		}
	}
	for i := range result.Rows {
		row := &result.Rows[i]
		switch {
		case len(row.Unique) > 0:
			row.Advice = "retain_unique"
		case len(row.Shared) > 0:
			row.Advice = "review_overlap"
		case len(row.FalsePositives) > 0:
			row.Advice = "review_scope"
		default:
			row.Advice = "insufficient_evidence"
		}
	}
	return result, nil
}
