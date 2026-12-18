package fieldmetrics

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

func review(key string, at time.Time, classes map[string]int, labels ...string) harnessfb.ReviewTally {
	n := 0
	for _, c := range classes {
		n += c
	}
	return harnessfb.ReviewTally{Key: key, At: at, Verdict: harnessfb.VerdictChanges, Findings: n, Classes: classes, Other: labels}
}

func classOf(s ReviewSummary, id string) ClassCount {
	for _, c := range s.Classes {
		if c.Class == id {
			return c
		}
	}
	return ClassCount{}
}

// AC-1..AC-7: reviews add up per class, a review with no findings counts
// as a review with zero, the same report recorded twice counts once, a
// checklist class seen in two reviews is a lint candidate, and an "other"
// label seen in two reviews is a checklist-item candidate.
func TestSummarizeReviews_PerClassAndCandidates(t *testing.T) {
	git := t.TempDir()
	first := review("s1:a", t0, map[string]int{"symlink-write": 1, "vacuous-check": 1, "other": 1}, "race in temp cleanup")
	require.NoError(t, Record(git, ReviewEvents([]harnessfb.ReviewTally{first})...))
	require.NoError(t, Record(git, ReviewEvents([]harnessfb.ReviewTally{
		first, // read again by another observation
		review("s2:b", t0.Add(time.Hour), map[string]int{"external-format": 2, "other": 1, "unclassified": 1}, "race in temp cleanup"),
		review("s2:c", t0.Add(2*time.Hour), map[string]int{"external-format": 1}),
		{Key: "s3:d", At: t0.Add(3 * time.Hour), Verdict: harnessfb.VerdictApprove},
	})...))
	s := SummarizeReviews(Load(git), time.Time{})
	assert.Equal(t, 4, s.Reviews)
	assert.Equal(t, 8, s.Findings)
	require.NotNil(t, s.PerReview)
	assert.InDelta(t, 2.0, *s.PerReview, 1e-9)
	assert.True(t, s.Baseline, "4 reviews are below the baseline")
	assert.Nil(t, s.Earlier)
	require.Len(t, s.Rows, 4)
	assert.Equal(t, 0, s.Rows[3].Findings, "a review with no findings is a row with zero")
	assert.Equal(t, 3, s.Rows[0].Findings)

	total := 0
	for _, c := range s.Classes {
		total += c.Findings
	}
	assert.Equal(t, s.Findings, total, "the classes add up to the findings")
	assert.Len(t, s.Classes, len(harnessfb.ClassIDs()), "one row per class")
	ext := classOf(s, "external-format")
	assert.Equal(t, ClassCount{Class: "external-format", Name: "Misreading external formats", Findings: 3, Reviews: 2, Candidate: true}, ext)
	assert.False(t, classOf(s, "symlink-write").Candidate, "one review is not a repeat")
	assert.False(t, classOf(s, "other").Candidate, "other is not a lint candidate; its labels are")
	assert.Equal(t, 1, classOf(s, "unclassified").Findings)
	assert.Equal(t, []LabelCount{{Label: "race in temp cleanup", Reviews: 2, Candidate: true}}, s.Other)
}

// AC-8..AC-10: the baseline note holds until MinReviews; then the older and
// newer halves are compared. No events is zero reviews and no error.
func TestSummarizeReviews_Baseline(t *testing.T) {
	empty := SummarizeReviews(nil, time.Time{})
	assert.Equal(t, 0, empty.Reviews)
	assert.True(t, empty.Baseline)
	assert.Nil(t, empty.PerReview)
	data, err := json.Marshal(empty)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"findings_per_review":null`)

	var evs []Event
	for i := range MinReviews {
		n := 4
		if i >= MinReviews/2 {
			n = 1
		}
		evs = append(evs, ReviewEvents([]harnessfb.ReviewTally{
			review(string(rune('a'+i)), t0.Add(time.Duration(i)*time.Hour), map[string]int{"vacuous-check": n})})...)
	}
	below := SummarizeReviews(evs[:MinReviews-1], time.Time{})
	assert.True(t, below.Baseline)
	s := SummarizeReviews(evs, time.Time{})
	assert.False(t, s.Baseline)
	require.NotNil(t, s.Earlier)
	assert.InDelta(t, 4.0, *s.Earlier, 1e-9)
	assert.InDelta(t, 1.0, *s.Later, 1e-9)
	recent := SummarizeReviews(evs, t0.Add(time.Duration(MinReviews-2)*time.Hour))
	assert.Equal(t, 2, recent.Reviews, "--since counts only recent reviews")
}

func TestStructureCompliance(t *testing.T) {
	events := []Event{
		{Kind: ReviewFindings, Key: "a", At: t0, Subject: "approve"},
		{Kind: ReviewFindings, Key: "b", At: t0, Detail: "pass"},
		{Kind: ReviewFindings, Key: "b", At: t0, Detail: "pass"},
		{Kind: ReviewFindings, Key: "c", At: t0, Detail: "pass", Classes: map[string]int{"symptom-fix": 2}},
	}
	s := SummarizeReviews(events, time.Time{})
	require.Equal(t, 2, s.Structure.Checked)
	require.Equal(t, 1, s.Structure.Passed)
	require.Equal(t, 1, s.Structure.Unknown)
	require.Equal(t, 50., *s.Structure.Percent)
	require.Nil(t, SummarizeReviews(events[:1], time.Time{}).Structure.Percent)
}
