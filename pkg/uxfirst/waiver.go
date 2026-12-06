package uxfirst

import (
	"errors"
	"strings"
	"time"
)

// Waiver is a deliberate decision to implement a flow's screens without
// an approved prototype, with the reason a reviewer can read.
type Waiver struct {
	ID      string    `json:"id"`
	Reason  string    `json:"reason"`
	Screens []string  `json:"screens,omitempty"`
	At      time.Time `json:"at"`
}

// Waive records a waiver. Without a record one is started from the
// screens; a waiver must name what it covers, so a record without screens
// needs them here.
func Waive(root, id, reason string, screens []string, now time.Time) (Waiver, error) {
	if err := ValidID(id); err != nil {
		return Waiver{}, err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Waiver{}, errors.New("a waiver needs --reason: why this flow ships without an approved prototype")
	}
	screens, err := NormalizeGlobs(screens)
	if err != nil {
		return Waiver{}, err
	}
	rec, err := Load(root, id)
	if err != nil && !errors.Is(err, ErrNoRecord) {
		return Waiver{}, err
	}
	if len(screens) == 0 {
		screens = rec.Screens
	}
	if len(screens) == 0 {
		return Waiver{}, errors.New("a waiver needs --screen globs naming the screens it covers")
	}
	w := Waiver{ID: id, Reason: reason, Screens: screens, At: now.UTC()}
	if errors.Is(err, ErrNoRecord) {
		if _, _, err := Start(root, id, "waived: "+reason, screens, now); err != nil {
			return Waiver{}, err
		}
	}
	if err := writeJSON(root, rel(id, waiverFile), w); err != nil {
		return Waiver{}, err
	}
	// Keyed by content: running the same waiver again is one waiver.
	record(root, event(KindWaived, id, "waive:"+id+":"+reason+"\x00"+strings.Join(screens, "\x00"), now))
	return w, nil
}

// LoadWaiver reads a record's waiver; ok is false without one.
func LoadWaiver(root, id string) (Waiver, bool) {
	var w Waiver
	if err := readJSON(root, rel(id, waiverFile), &w); err != nil || strings.TrimSpace(w.Reason) == "" {
		return Waiver{}, false
	}
	return w, true
}
