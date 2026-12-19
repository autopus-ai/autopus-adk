package harnessfb

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func repeatSession(id string, at time.Time, wasted bool) Metrics {
	m := Metrics{SessionID: id, Start: at, End: at.Add(time.Hour), ActiveSeconds: 3600}
	if wasted {
		m.RepeatReviews, m.RepeatReviewsNoFix, m.RepeatNoFixSeconds = 1, 1, 600
	}
	return m
}

func TestEffects(t *testing.T) {
	approvedAt := t0.Add(10 * 24 * time.Hour)
	rule := Candidate{ID: "HL-001", Pattern: "repeat-review", State: StateApproved, Decided: &approvedAt}
	var sessions []Metrics
	for i := 0; i < 4; i++ {
		sessions = append(sessions, repeatSession(fmt.Sprint("b", i), t0.Add(time.Duration(i)*24*time.Hour), i < 3))
	}
	// One session runs across the approval and counts in neither window.
	sessions = append(sessions, repeatSession("x", approvedAt.Add(-30*time.Minute), true))

	after := func(n, wasted int) []Metrics {
		out := append([]Metrics(nil), sessions...)
		for i := 0; i < n; i++ {
			out = append(out, repeatSession(fmt.Sprint("a", i), approvedAt.Add(time.Duration(i+1)*time.Hour*2), i < wasted))
		}
		return out
	}

	e := Effects(after(2, 0), []Candidate{rule})[0]
	assert.Equal(t, EffectMeasuring, e.Verdict, "too few sessions after the approval")
	assert.Equal(t, Window{Sessions: 4, Hits: 3, Cases: 3, Seconds: 1800}, e.Before)

	e = Effects(after(5, 0), []Candidate{rule})[0]
	assert.Equal(t, EffectReduced, e.Verdict)
	assert.InDelta(t, 0.75, e.Before.Rate(), 0.001)
	assert.Zero(t, e.After.Rate())

	e = Effects(after(5, 4), []Candidate{rule})[0]
	assert.Equal(t, EffectNone, e.Verdict, "80%% of sessions still show it")

	assert.Empty(t, Effects(sessions, []Candidate{{ID: "HL-002", Pattern: "x"}}), "a rule with no approval time")
}

// Time is counted from the pattern's own measure, not only in sessions
// past the detection threshold: a review time that fell 9% reads as 9%. A
// fall across the threshold still counts as reduced, through the share of
// sessions showing the pattern.
func TestEffects_TimeIsTheRawMeasure(t *testing.T) {
	approvedAt := t0.Add(10 * 24 * time.Hour)
	rule := Candidate{ID: "HL-001", Pattern: "review-heavy", State: StateApproved, Decided: &approvedAt}
	var sessions []Metrics
	mk := func(id string, at time.Time, review float64) Metrics {
		return Metrics{SessionID: id, Start: at, End: at.Add(time.Hour), ActiveSeconds: 3600, Reviews: 1, ReviewSeconds: review}
	}
	for i := 0; i < 3; i++ {
		sessions = append(sessions, mk(fmt.Sprint("b", i), t0.Add(time.Duration(i)*24*time.Hour), 1150))
	}
	for i := 0; i < 5; i++ {
		sessions = append(sessions, mk(fmt.Sprint("a", i), approvedAt.Add(time.Duration(i+1)*2*time.Hour), 1050))
	}
	e := Effects(sessions, []Candidate{rule})[0]
	assert.InDelta(t, 1150, e.Before.PerSession(), 0.01)
	assert.InDelta(t, 1050, e.After.PerSession(), 0.01)
	assert.Equal(t, EffectReduced, e.Verdict, "the share of sessions over the threshold fell from 100% to 0%")

	// With the threshold not crossed, a 9% fall is no effect.
	for i := range sessions[3:] {
		sessions[3+i].ReviewSeconds = 1100
	}
	e = Effects(sessions, []Candidate{rule})[0]
	assert.Equal(t, EffectNone, e.Verdict)
}

func TestVerdict_Boundaries(t *testing.T) {
	assert.Equal(t, EffectNoBaseline, verdict(Window{Sessions: 4}, Window{Sessions: 9}), "the pattern never showed before")
	assert.Equal(t, EffectNoBaseline, verdict(Window{}, Window{Sessions: 9, Hits: 9}))
	assert.Equal(t, EffectReduced, verdict(Window{Sessions: 10, Hits: 7}, Window{Sessions: 25, Hits: 14}), "exactly a fifth less")
	assert.Equal(t, EffectNone, verdict(Window{Sessions: 10, Hits: 7}, Window{Sessions: 25, Hits: 15}))
}

func TestEffects_PerRuleBaselineCountsCasesAndSessionsSeparately(t *testing.T) {
	first := t0.AddDate(0, 0, 10)
	second := t0.AddDate(0, 0, 60)
	rules := []Candidate{
		{ID: "HL-001", Pattern: "repeat-review", Decided: &first},
		{ID: "HL-002", Pattern: "repeat-review", Decided: &second},
	}
	a := repeatSession("a", t0, true)
	b := repeatSession("b", second.AddDate(0, 0, -1), true)
	b.RepeatReviewsNoFix = 4
	c := repeatSession("c", second.AddDate(0, 0, 1), true)
	es := Effects([]Metrics{a, b, c}, rules)
	require.Len(t, es, 2)
	assert.Equal(t, 1, es[0].Before.Cases)
	assert.Equal(t, 5, es[0].After.Cases)
	assert.Equal(t, 1, es[1].Before.Hits)
	assert.Equal(t, 4, es[1].Before.Cases)
	require.NotNil(t, es[1].CaseChange)
	assert.Equal(t, -3, *es[1].CaseChange)
	assert.Equal(t, EffectMeasuring, es[1].Verdict)
	assert.Empty(t, es[1].Recommendations)
	assert.Nil(t, Effects([]Metrics{a, b}, rules)[1].CaseChange)
}

func TestEffects_AssessmentRequiresApprovalAndMatchingEvidence(t *testing.T) {
	root := gitRepo(t)
	c := Candidate{ID: "HL-001", Pattern: "repeat-review", Lesson: "review once", State: StateApproved, Decided: &t0}
	require.NoError(t, SaveCandidate(root, c))
	m := repeatSession("post", t0.Add(time.Hour), true)
	require.NoError(t, writeJSON(root, sessionRel(m.SessionID), m))
	assess := func() error {
		return Assess(root, c.ID, m.SessionID, "false-positive", "reviewed two distinct changes", m.End)
	}
	require.Error(t, assess(), "a worktree candidate cannot grant approval")
	require.NoError(t, saveRecord(root, approvalsGitPath, verdictRecord{ID: c.ID, Digest: digest(c)}))
	require.NoError(t, assess())
	measure := func() Effect {
		es, err := MeasuredEffects(root, []Metrics{m}, []Candidate{c})
		require.NoError(t, err)
		require.Len(t, es, 1)
		return es[0]
	}
	e := measure()
	assert.Equal(t, 1, e.FalsePositives)
	assert.Equal(t, 0, e.After.Hits)
	require.Len(t, e.Recommendations, 1)
	assert.True(t, e.Recommendations[0].RequiresApproval)
	m.RepeatReviewsNoFix++
	e = measure()
	assert.Equal(t, 1, e.After.Hits)
	assert.Nil(t, e.FalsePositiveRate, "the original decision cannot label a changed signal")
}

func TestEffects_ExplicitCauseComparisonExcludesUntaggedSessions(t *testing.T) {
	rule := Candidate{ID: "HL-001", Pattern: "review-area:cause:test:TestShared", Decided: &t0}
	hit := Finding{Cause: "test:TestShared", File: "pkg/item.go", Line: 10}
	before := repeatSession("before", t0.Add(-2*time.Hour), false)
	before.Findings = []Finding{hit}
	sessions := []Metrics{before}
	for i := 1; i <= 5; i++ {
		m := repeatSession(fmt.Sprintf("after-%d", i), t0.Add(time.Duration(i)*time.Hour), false)
		m.Findings = []Finding{{File: "pkg/item.go", Line: 11}}
		sessions = append(sessions, m)
	}
	e := Effects(sessions, []Candidate{rule})[0]
	assert.Equal(t, 1, e.Before.Cases)
	assert.Equal(t, EffectMeasuring, e.Verdict)
	for i := 1; i <= 5; i++ {
		sessions[i].Findings = []Finding{hit}
	}
	e = Effects(sessions, []Candidate{rule})[0]
	require.Len(t, e.Recommendations, 1)
	assert.Equal(t, "review_retirement", e.Recommendations[0].Action)
	sessions[1].Findings[0].Cause = "test:Other"
	e = Effects(sessions, []Candidate{rule})[0]
	assert.Equal(t, 4, e.After.Cases)
	assert.Equal(t, EffectReduced, e.Verdict)
}

func TestEffects_AssessmentRefusesLinkedLedger(t *testing.T) {
	for _, parent := range []bool{false, true} {
		t.Run(fmt.Sprintf("linked-parent-%t", parent), func(t *testing.T) {
			root, outside := gitRepo(t), t.TempDir()
			c := Candidate{ID: "HL-001", Pattern: "repeat-review", Lesson: "review once", State: StateApproved, Decided: &t0}
			require.NoError(t, SaveCandidate(root, c))
			require.NoError(t, saveRecord(root, approvalsGitPath, verdictRecord{ID: c.ID, Digest: digest(c)}))
			m := repeatSession("post", t0.Add(time.Hour), true)
			require.NoError(t, writeJSON(root, sessionRel(m.SessionID), m))
			git, err := GitDir(root)
			require.NoError(t, err)
			file := "HL-001.jsonl"
			require.NoError(t, WritePrivateFile(outside, file, []byte("keep")))
			dir := filepath.Join(git, "autopus", "harness-assessments")
			if parent {
				require.NoError(t, os.Symlink(outside, dir))
			} else {
				require.NoError(t, prepareDir(git, "autopus/harness-assessments"))
				require.NoError(t, os.Symlink(filepath.Join(outside, file), filepath.Join(dir, file)))
			}
			require.ErrorIs(t, Assess(root, c.ID, m.SessionID, "confirmed", "review repeated", m.End), errUnsafePath)
			got, err := ReadFile(outside, file)
			require.NoError(t, err)
			assert.Equal(t, "keep", string(got))
		})
	}
}
