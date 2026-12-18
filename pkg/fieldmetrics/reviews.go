package fieldmetrics

import (
	"sort"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Review findings measure the implementation checklist: if it works, the
// findings an independent review still reports go down, and the classes it
// names stop appearing. The harness observation records one event per
// finished review report it reads from a session's transcript; the class of
// each finding is the tag the reviewer wrote, never a guess.

const (
	// MinReviews is how many recorded reviews the report needs before it
	// reads a trend from them; below it the counts are shown with a note.
	MinReviews = 10
	// maxReviewRows bounds the per-review lines the report lists.
	maxReviewRows = 20
	// repeatAcross is how many reviews a class or label must appear in to
	// be named a candidate (a lint for a checklist class, a new checklist
	// item for an "other" label).
	repeatAcross = 2
)

// ReviewEvents turns finished review reports into events to record.
func ReviewEvents(results []harnessfb.ReviewTally) []Event {
	out := make([]Event, 0, len(results))
	for _, r := range results {
		out = append(out, Event{At: r.At, Kind: ReviewFindings, Subject: r.Verdict, Key: r.Key,
			Detail: r.Structure, Count: r.Findings, Classes: r.Classes, Labels: r.Other})
	}
	return out
}

// ReviewRow is one recorded review.
type ReviewRow struct {
	At       time.Time      `json:"at"`
	Verdict  string         `json:"verdict"`
	Findings int            `json:"findings"`
	Classes  map[string]int `json:"classes,omitempty"`
}

// ClassCount is a class's findings and the reviews it appeared in.
// Candidate marks a checklist class that kept escaping (a lint candidate).
type ClassCount struct {
	Class     string `json:"class"`
	Name      string `json:"name"`
	Findings  int    `json:"findings"`
	Reviews   int    `json:"reviews"`
	Candidate bool   `json:"candidate"`
}

// LabelCount is an "other" label and the reviews it appeared in; Candidate
// marks one seen in several reviews (a new checklist item candidate).
type LabelCount struct {
	Label     string `json:"label"`
	Reviews   int    `json:"reviews"`
	Candidate bool   `json:"candidate"`
}

// StructureCompliance excludes reviews without an explicit assessment.
type StructureCompliance struct {
	Checked int      `json:"checked"`
	Passed  int      `json:"passed"`
	Failed  int      `json:"failed"`
	Unknown int      `json:"unknown"`
	Percent *float64 `json:"percent"`
}

// ReviewSummary is what recorded reviews found. Baseline is true while
// fewer than MinReviews reviews exist: the counts are real, a trend is not.
// Earlier and Later are the findings per review of the older and newer half
// of the reviews, set only past the baseline.
type ReviewSummary struct {
	Structure  StructureCompliance `json:"structure"`
	Reviews    int                 `json:"reviews"`
	Findings   int                 `json:"findings"`
	PerReview  *float64            `json:"findings_per_review"`
	MinReviews int                 `json:"min_reviews"`
	Baseline   bool                `json:"baseline"`
	Earlier    *float64            `json:"earlier_half_per_review,omitempty"`
	Later      *float64            `json:"later_half_per_review,omitempty"`
	Rows       []ReviewRow         `json:"recent"`
	Classes    []ClassCount        `json:"classes"`
	Other      []LabelCount        `json:"other_labels"`
}

// SummarizeReviews counts the review events at or after since.
func SummarizeReviews(events []Event, since time.Time) ReviewSummary {
	evs := latestByKey(events, ReviewFindings, since)
	s := ReviewSummary{Reviews: len(evs), MinReviews: MinReviews, Baseline: len(evs) < MinReviews,
		Rows: []ReviewRow{}, Classes: []ClassCount{}, Other: []LabelCount{}}
	byClass := map[string]*ClassCount{}
	for _, id := range harnessfb.ClassIDs() {
		c := &ClassCount{Class: id, Name: harnessfb.ClassName(id)}
		byClass[id] = c
	}
	labels := map[string]int{}
	for _, e := range evs {
		switch {
		case e.Classes["symptom-fix"] > 0 || e.Detail == "fail":
			s.Structure.Failed++
		case e.Detail == "pass":
			s.Structure.Passed++
		default:
			s.Structure.Unknown++
		}
		s.Findings += e.Count
		s.Rows = append(s.Rows, ReviewRow{At: e.At, Verdict: e.Subject, Findings: e.Count, Classes: e.Classes})
		for class, n := range e.Classes {
			c := byClass[class]
			if c == nil {
				c = byClass[harnessfb.ClassUnclassified] // a class this version does not know
			}
			c.Findings += n
			c.Reviews++
		}
		seen := map[string]bool{}
		for _, l := range e.Labels {
			if !seen[l] {
				seen[l] = true
				labels[l]++
			}
		}
	}
	c := &s.Structure
	c.Checked = c.Passed + c.Failed
	if c.Checked > 0 {
		rate := 100 * float64(c.Passed) / float64(c.Checked)
		c.Percent = &rate
	}
	if s.Reviews > 0 {
		v := perReview(evs)
		s.PerReview = &v
	}
	for _, id := range harnessfb.ClassIDs() {
		c := *byClass[id]
		c.Candidate = id != harnessfb.ClassOther && id != harnessfb.ClassUnclassified && c.Reviews >= repeatAcross
		s.Classes = append(s.Classes, c)
	}
	for l, n := range labels {
		s.Other = append(s.Other, LabelCount{Label: l, Reviews: n, Candidate: n >= repeatAcross})
	}
	sort.Slice(s.Other, func(i, j int) bool {
		if s.Other[i].Reviews != s.Other[j].Reviews {
			return s.Other[i].Reviews > s.Other[j].Reviews
		}
		return s.Other[i].Label < s.Other[j].Label
	})
	if !s.Baseline {
		half := len(evs) / 2
		e, l := perReview(evs[:half]), perReview(evs[half:])
		s.Earlier, s.Later = &e, &l
	}
	if len(s.Rows) > maxReviewRows {
		s.Rows = s.Rows[len(s.Rows)-maxReviewRows:]
	}
	return s
}

func perReview(evs []Event) float64 {
	if len(evs) == 0 {
		return 0
	}
	n := 0
	for _, e := range evs {
		n += e.Count
	}
	return float64(n) / float64(len(evs))
}

// latestByKey are the events of kind at or after since, oldest first; of
// the events sharing a key only the last recorded one is kept.
func latestByKey(events []Event, kind string, since time.Time) []Event {
	var out []Event
	at := map[string]int{}
	for _, e := range events {
		if e.Kind != kind || (!since.IsZero() && e.At.Before(since)) {
			continue
		}
		if i, ok := at[e.Key]; ok && e.Key != "" {
			out[i] = e
			continue
		}
		at[e.Key] = len(out)
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
