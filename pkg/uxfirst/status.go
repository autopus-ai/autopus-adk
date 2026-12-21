package uxfirst

import "time"

// Record states, most settled first.
const (
	StateWaived     = "waived"
	StateApproved   = "approved"
	StateStale      = "approval-stale"
	StateNotesOpen  = "notes-open"
	StatePrototype  = "prototype"
	StateReferences = "references"
	StateStarted    = "started"
)

// Status is one record's state for `auto ux status`.
type Status struct {
	Evidence  []ScreenEvidence `json:"evidence,omitempty"`
	ID        string           `json:"id"`
	Flow      string           `json:"flow"`
	Choice    string           `json:"choice,omitempty"`
	Review    string           `json:"review,omitempty"`
	Screens   []string         `json:"screens,omitempty"`
	State     string           `json:"state"`
	Refs      int              `json:"references"`
	Variants  int              `json:"variants"`
	OpenNotes int              `json:"open_notes"`
	// Problem says why the prototype cannot be approved, or why the
	// approval no longer holds.
	Problem string `json:"problem,omitempty"`
	Waiver  string `json:"waiver_reason,omitempty"`
}

// StatusOf reads one record's status, first counting a revision the
// prototype made since its notes were read.
func StatusOf(root string, rec Record, now time.Time) Status {
	ObserveRevision(root, rec.ID, now)
	return statusOf(root, rec, ReadProto(root, rec.ID))
}

func statusOf(root string, rec Record, p Proto) Status {
	s := Status{ID: rec.ID, Flow: rec.Flow, Screens: rec.Screens, Choice: rec.Choice}
	refs, _ := Refs(root, rec.ID)
	s.Evidence = screenEvidence(root, rec, refs)
	open, _ := OpenNotes(root, rec.ID)
	if p.Approvable() == "" {
		s.Review = reviewID(rec, p)
	}
	s.Refs, s.OpenNotes, s.Variants = len(refs), len(open), len(p.Variants)
	if len(p.Files) > 0 || p.Problem != "" {
		s.Problem = p.Approvable()
	}
	a, approved := LoadApproval(root, rec.ID)
	w, waived := LoadWaiver(root, rec.ID)
	switch {
	case waived:
		s.State, s.Waiver = StateWaived, w.Reason
	case approved:
		if why := a.staleFor(rec, p); why != "" {
			s.State, s.Problem = StateStale, why
		} else {
			s.State, s.Choice = StateApproved, a.Choice
		}
	case len(open) > 0:
		s.State = StateNotesOpen
	case len(p.Files) > 0:
		s.State = StatePrototype
	case len(refs) > 0:
		s.State = StateReferences
	default:
		s.State = StateStarted
	}
	return s
}
