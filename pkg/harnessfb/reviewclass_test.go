package harnessfb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindingClass_OnlyTheTagDecides(t *testing.T) {
	cases := []struct{ line, class, label string }{
		{"[class: symptom-fix] pkg/api.go:8 batch still fails", "symptom-fix", ""},
		{"1. [class: vacuous-check] pkg/a_test.go:3 asserts nothing", "vacuous-check", ""},
		{"- pkg/a.go:9 writes through a link (Class: SYMLINK-WRITE)", "symlink-write", ""},
		{"2. [class: other(Race in  temp cleanup)] pkg/a.go:5 x", ClassOther, "race in temp cleanup"},
		{"3. [class: other] pkg/a.go:6 x", ClassOther, ""},
		// No tag: the word "symlink" in the text does not make it one.
		{"4. pkg/a.go:7 follows a symlink when writing", ClassUnclassified, ""},
		// A tag that names no class is not guessed into one.
		{"5. [class: symlink] pkg/a.go:8 x", ClassUnclassified, ""},
		{"6. pkg/a.go:9 x **Class:** vacuous-check", "vacuous-check", ""},
		{"7. pkg/a.go:10 x class: `external-format`", "external-format", ""},
		// An earlier "class:" that names no class does not hide the tag.
		{"9. pkg/a_test.go:4 pins the skill count - class: change-detector-test", "change-detector-test", ""},
		{"8. pkg/a.svelte:3 drops the `class:active` directive - class: external-format", "external-format", ""},
	}
	for _, c := range cases {
		class, label := findingClass(c.line)
		assert.Equal(t, c.class, class, c.line)
		assert.Equal(t, c.label, label, c.line)
	}
	assert.Equal(t, []string{"symlink-write", "tracked-overwrite", "external-format", "vacuous-check", "change-detector-test", "symptom-fix", "other", "unclassified"}, ClassIDs())
	assert.Equal(t, "Vacuous checks", ClassName("vacuous-check"))
}

// A finished review report (one with a verdict) is kept with its findings
// counted per class; a review with no findings is kept with zero; a
// progress note without a verdict is not a review.
func TestTranscript_KeepsFinishedReviewTallies(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	esc := func(s string) string { return strings.ReplaceAll(s, "\n", `\n`) }
	tagged := "Verdict: REQUEST_CHANGES\n" +
		"1. [class: symlink-write] pkg/store/db.go:10 os.WriteFile follows a link\n" +
		"2. [class: vacuous-check] pkg/store/db_test.go:20 asserts nothing\n" +
		"3. [class: other(race in temp cleanup)] pkg/store/tmp.go:30 removes a shared dir\n" +
		"4. pkg/store/sym.go:40 follows a symlink\n"
	recs := []string{
		`{"type":"user","timestamp":"TS","cwd":"/work/proj","message":{"role":"user","content":"go"}}`,
		`{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"r1","name":"Agent","input":{"subagent_type":"reviewer","description":"Review it"}}]}}`,
		`{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"r1","content":"` + esc(tagged) + `"}]}}`,
		`{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"r2","name":"Agent","input":{"subagent_type":"reviewer","description":"Review again"}}]}}`,
		`{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"r2","content":"Async agent launched successfully.\nagentId: abc123 (internal ID)"}]}}`,
		`{"type":"user","timestamp":"TS","isMeta":true,"message":{"role":"user","content":"<agent-message from=\"abc123\">\nstill reading pkg/store/db.go:10\n</agent-message>"}}`,
		`{"type":"user","timestamp":"TS","isMeta":true,"message":{"role":"user","content":"<agent-message from=\"abc123\">\nVerdict: APPROVE\nNo findings.\n</agent-message>"}}`,
		// A reviewer teammate's report, then its idle status restating it:
		// one review.
		`{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"r3","name":"Agent","input":{"subagent_type":"reviewer","name":"rev","description":"Review as teammate"}}]}}`,
		`{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"r3","content":"Spawned successfully.\nagent_id: rev@team\nname: rev"}]}}`,
		`{"type":"user","timestamp":"TS","message":{"role":"user","content":"<teammate-message teammate_id=\"rev\">\nVerdict: REQUEST_CHANGES\n1. [class: external-format] pkg/store/db.go:11 x\n</teammate-message>"}}`,
		`{"type":"user","timestamp":"TS","message":{"role":"user","content":"<teammate-message teammate_id=\"rev\">\n{\"type\":\"idle_notification\",\"result\":\"Verdict: REQUEST_CHANGES pkg/store/db.go:11 class: external-format\"}\n</teammate-message>"}}`,
	}
	var lines []string
	for i, r := range recs {
		lines = append(lines, line(t0.Add(time.Duration(i)*time.Minute), r))
	}
	p := filepath.Join(t.TempDir(), "t.jsonl")
	require.NoError(t, os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600))
	s := Session{Metrics: Metrics{SessionID: "s1"}}
	require.NoError(t, ReadClaudeTranscript(p, &s))
	require.Len(t, s.Reviewed, 3, "the idle status is not another review")
	assert.Equal(t, map[string]int{"external-format": 1}, s.Reviewed[2].Classes)
	first := s.Reviewed[0]
	assert.Equal(t, VerdictChanges, first.Verdict)
	assert.Equal(t, 4, first.Findings)
	assert.Equal(t, map[string]int{"symlink-write": 1, "vacuous-check": 1, "other": 1, "unclassified": 1}, first.Classes)
	assert.Equal(t, []string{"race in temp cleanup"}, first.Other)
	assert.True(t, strings.HasPrefix(first.Key, "s1:"))
	second := s.Reviewed[1]
	assert.Equal(t, VerdictApprove, second.Verdict)
	assert.Equal(t, 0, second.Findings)
	assert.NotEqual(t, first.Key, second.Key)
}

// The reviewer prompts list the class tags by hand; every checklist class
// must be offered there, or reviewers can never tag a finding with it.
func TestReviewerPrompts_OfferEveryClass(t *testing.T) {
	for _, p := range []string{"content/agents/reviewer.md", "templates/gemini/agents/reviewer.md.tmpl", "templates/codex/agents/reviewer.toml.tmpl"} {
		data, err := os.ReadFile(filepath.Join("..", "..", p))
		require.NoError(t, err)
		for _, id := range ClassIDs()[:len(DefectClasses)] {
			assert.Contains(t, string(data), id+"|", "%s does not offer class %s", p, id)
		}
	}
}

func TestReviewStructureEvidence(t *testing.T) {
	var s Session
	for _, report := range []string{"Structure: PASS", "Structure: FAIL", "Structure: N/A", "quoted Structure: PASS", "```\nStructure: PASS\n```"} {
		s.noteResult("Verdict: APPROVE\n"+report, nil, time.Now())
	}
	var got []string
	for _, r := range s.Reviewed {
		got = append(got, r.Structure)
	}
	require.Equal(t, []string{"pass", "fail", "", "", ""}, got)
}

func TestCauseEvidenceAcrossSources(t *testing.T) {
	found := reviewFindings("pkg/a.go:9 class: symptom-fix cause: test:Shared stale rule", "", nil)
	require.Len(t, found, 1)
	require.Equal(t, "test:Shared", found[0].Cause)
	sessions := []Metrics{{SessionID: "s", Findings: found}}
	a := CauseEvidence{Commit: "a", Cause: "test:Shared", Summary: "first change"}
	b := CauseEvidence{Commit: "b", Cause: "test:Shared", Summary: "another change"}
	require.False(t, DetectWithEvidence(sessions, []CauseEvidence{a, a})[0].Repeated)
	got := DetectWithEvidence(sessions, []CauseEvidence{a, a, b})
	require.True(t, got[0].Repeated)
	require.Equal(t, "review-area:cause:test:Shared", got[0].ID)
	require.Len(t, got[0].Hits, 3)
}
