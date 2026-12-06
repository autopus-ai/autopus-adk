package uxfirst

import (
	"slices"
	"strings"
	"time"
)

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
	ID        string   `json:"id"`
	Flow      string   `json:"flow"`
	Screens   []string `json:"screens,omitempty"`
	State     string   `json:"state"`
	Refs      int      `json:"references"`
	Variants  int      `json:"variants"`
	OpenNotes int      `json:"open_notes"`
	// Problem says why the prototype cannot be approved, or why the
	// approval no longer holds.
	Problem string `json:"problem,omitempty"`
	Waiver  string `json:"waiver_reason,omitempty"`
}

// StatusOf reads one record's status, first counting a revision the
// prototype made since its notes were read.
func StatusOf(root string, rec Record, now time.Time) Status {
	ObserveRevision(root, rec.ID, now)
	s := Status{ID: rec.ID, Flow: rec.Flow, Screens: rec.Screens}
	refs, _ := Refs(root, rec.ID)
	open, _ := OpenNotes(root, rec.ID)
	p := ReadProto(root, rec.ID)
	s.Refs, s.OpenNotes, s.Variants = len(refs), len(open), len(p.Variants)
	if len(p.Files) > 0 || p.Problem != "" {
		s.Problem = p.Approvable()
	}
	a, approved := LoadApproval(root, rec.ID)
	w, waived := LoadWaiver(root, rec.ID)
	switch {
	case waived:
		s.State, s.Waiver = StateWaived, w.Reason
	case approved && a.Stale(p) == "" && len(a.Screens) == 0:
		s.State, s.Problem = StateStale, "the approval covers no screens; name them with --screen and approve again"
	case approved && a.Stale(p) == "":
		s.State = StateApproved
		if !slices.Equal(a.Screens, rec.Screens) {
			s.Problem = "the approval covers " + strings.Join(a.Screens, ", ") + "; the record's screens changed since, approve again to cover them"
		}
	case approved:
		s.State, s.Problem = StateStale, a.Stale(p)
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
