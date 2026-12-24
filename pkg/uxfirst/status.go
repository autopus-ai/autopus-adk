package uxfirst

// Record states, most settled first.
const (
	StateWaived     = "waived"
	StateApproved   = "approved" // by a version that still had approvals
	StateResearched = "researched"
	StateReferences = "references"
	StateStarted    = "started"
)

// approvalFile is the approval an earlier version recorded for a prototype.
const approvalFile = "approval.json"

// approvedScreens are the screens a person approved with a version that still
// had prototype approval. They stay covered, so an update does not reopen
// screens that are already built.
func approvedScreens(root, id string) []string {
	var a struct {
		Screens []string `json:"screens"`
	}
	if err := readJSON(root, rel(id, approvalFile), &a); err != nil {
		return nil
	}
	return a.Screens
}

// Status is one record's state for `auto ux status`.
type Status struct {
	Evidence []ScreenEvidence `json:"evidence,omitempty"`
	ID       string           `json:"id"`
	Flow     string           `json:"flow"`
	Screens  []string         `json:"screens,omitempty"`
	State    string           `json:"state"`
	Refs     int              `json:"references"`
	Waiver   string           `json:"waiver_reason,omitempty"`
}

// StatusOf reads one record's status.
func StatusOf(root string, rec Record) Status {
	refs, _ := Refs(root, rec.ID)
	s := Status{ID: rec.ID, Flow: rec.Flow, Screens: rec.Screens, Refs: len(refs), Evidence: screenEvidence(rec, refs)}
	w, waived := LoadWaiver(root, rec.ID)
	switch {
	case waived:
		s.State, s.Waiver = StateWaived, w.Reason
	case len(rec.Screens) > 0 && len(Researched(rec, refs)) == len(rec.Screens):
		s.State = StateResearched
	case len(approvedScreens(root, rec.ID)) > 0:
		s.State = StateApproved
	case len(refs) > 0:
		s.State = StateReferences
	default:
		s.State = StateStarted
	}
	return s
}
