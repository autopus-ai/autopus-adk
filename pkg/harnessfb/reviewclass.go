package harnessfb

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/learn"
	"github.com/insajin/autopus-adk/pkg/secretscan"
)

// A finished review's findings are counted per implementation-checklist
// class, so a person can see whether the checklist lowers what reviews find
// and which classes still escape it. The class comes only from the tag the
// reviewer writes on the finding's line ("class: vacuous-check"); a finding
// without one is unclassified. Words in the finding are never used to guess
// a class: a guess would count what the checklist is meant to measure.

// Finding classes besides the checklist's own IDs.
const (
	// ClassOther is a finding the reviewer placed outside every checklist
	// class; "class: other(<short label>)" names what it is instead.
	ClassOther = "other"
	// ClassUnclassified is a finding whose line carries no known class tag.
	ClassUnclassified = "unclassified"
	maxLabel          = 60
	maxOtherLabels    = 5
)

// classTag is "class: <id>" with an optional "(<label>)" after it; the
// markdown a reviewer may put around it ("**Class:** `id`") is allowed.
var classTag = regexp.MustCompile("(?i)\\bclass[*`]*\\s*:[*`\\s]*([a-z][a-z-]*)`?(?:\\s*\\(([^)\\n]{1,120})\\))?")

// ClassIDs are the classes a finding can be counted in, in report order:
// the checklist's classes, then other and unclassified.
func ClassIDs() []string {
	ids := make([]string, 0, len(DefectClasses)+2)
	for _, c := range DefectClasses {
		ids = append(ids, c.ID)
	}
	return append(ids, ClassOther, ClassUnclassified)
}

// ClassName is a class's readable name, the ID itself for other and
// unclassified.
func ClassName(id string) string {
	for _, c := range DefectClasses {
		if c.ID == id {
			return c.Name
		}
	}
	return id
}

// findingClass reads the class tag of a finding's line: the first tag that
// names a checklist ID or "other" (with its label); unclassified for no tag
// or only unknown ones (another "class:" in the text, such as a Svelte
// directive, is skipped).
func findingClass(line string) (class, label string) {
	for _, m := range classTag.FindAllStringSubmatch(line, -1) {
		id := strings.ToLower(m[1])
		if id == ClassOther {
			return ClassOther, normalizeLabel(m[2])
		}
		for _, c := range DefectClasses {
			if c.ID == id {
				return id, ""
			}
		}
	}
	return ClassUnclassified, ""
}

func normalizeLabel(s string) string {
	s, _ = secretscan.Redact(s)
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	if r := []rune(s); len(r) > maxLabel {
		s = string(r[:maxLabel])
	}
	return s
}

// ReviewTally is one finished review report: how many file:line findings
// it gave, how many fell in each class, and the labels of its "other"
// findings. Key names the report, so the same report read again (another
// observation of a rewritten transcript) is not counted twice.
type ReviewTally struct {
	Key       string         `json:"key"`
	At        time.Time      `json:"at"`
	Verdict   string         `json:"verdict"`
	Findings  int            `json:"findings"`
	Classes   map[string]int `json:"classes,omitempty"`
	Structure string         `json:"structure,omitempty"`
	Other     []string       `json:"other,omitempty"`
}

// noteResult keeps a finished review report with its findings. A report
// without a verdict is a progress note, not a finished review. Findings are
// the file:line lines reviewFindings reads (at most maxReportFindings), so
// a finding written without a location is not counted.
func (s *Session) noteResult(report string, found []Finding, at time.Time) {
	v := verdictOf(report)
	if v == "" {
		return
	}
	// Distinct tasks may produce identical short verdicts. Preserve the
	// legacy key for reports without a structured assessment.
	identity := report
	if strings.Contains(report, "Structure:") {
		identity = at.UTC().Format(time.RFC3339Nano) + "\x00" + report
	}
	sum := sha256.Sum256([]byte(identity))
	r := ReviewTally{Key: s.SessionID + ":" + hex.EncodeToString(sum[:8]), At: at.UTC(), Verdict: v, Findings: len(found)}
	for _, f := range found {
		class := f.Class
		if class == "" {
			class = ClassUnclassified
		}
		if r.Classes == nil {
			r.Classes = map[string]int{}
		}
		r.Classes[class]++
		if class == ClassOther && f.Label != "" && len(r.Other) < maxOtherLabels {
			r.Other = append(r.Other, f.Label)
		}
	}
	r.Structure = structureVerdict(report, r.Classes)
	s.Reviewed = append(s.Reviewed, r)
}

var causeTag = regexp.MustCompile(`(?:^|[[:space:]\[])cause:[[:space:]]*([[:alnum:]_:/.-]+)`)

func findingCause(line string) string {
	m := causeTag.FindStringSubmatch(line)
	if len(m) == 2 && learn.ValidCause(m[1]) {
		return m[1]
	}
	return ""
}

// StructuralFailure reads explicit reviewer tags from a single evidence line.
func StructuralFailure(line string) (failed bool, class, cause string) {
	class, _ = findingClass(line)
	if class == ClassUnclassified {
		class = ""
	}
	return class == "symptom-fix" || strings.Contains(line, "Structure: FAIL"), class, findingCause(line)
}
