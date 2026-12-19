package uxfirst

import (
	"slices"
	"sort"
	"time"

	"github.com/insajin/autopus-adk/pkg/checklist"
)

// Uncovered is a file the gate found without an approved prototype.
type Uncovered struct {
	File   string
	Record string // the started record that put it in scope, if any
	Why    string
}

// Exempt is a new screen exempted by an autopus:ux-exempt comment.
type Exempt struct {
	File, Reason string
}

// Coverage is the gate's answer for one change.
type Coverage struct {
	Missing []Uncovered
	Exempt  []Exempt
}

// recordState is what the gate needs to know about one record.
type recordState struct {
	rec      Record
	covers   []string // screen globs a valid approval or waiver covers
	resolved bool     // approved (still valid) or waived
	why      string   // why it is not resolved
}

func loadStates(root string, now time.Time) []recordState {
	var out []recordState
	for _, rec := range List(root) {
		st := recordState{rec: rec}
		ObserveRevision(root, rec.ID, now)
		if w, ok := LoadWaiver(root, rec.ID); ok {
			st.resolved, st.covers = true, w.Screens
		} else if a, ok := LoadApproval(root, rec.ID); ok {
			if stale := a.staleFor(rec, ReadProto(root, rec.ID)); stale != "" {
				st.why = stale
			} else {
				st.resolved, st.covers = true, a.Screens
			}
		} else {
			st.why = "no approved prototype yet"
		}
		out = append(out, st)
	}
	return out
}

func matchAny(globs []string, file string) bool {
	return slices.ContainsFunc(globs, func(g string) bool { return checklist.MatchGlob(g, file) })
}

// MayApply is the gate's cheap first look: false when no changed file could
// be a screen and no record exists, so a change without UI costs no extra
// process.
func MayApply(root string, changed, globs []string) bool {
	always := func(string) bool { return true }
	if slices.ContainsFunc(changed, func(f string) bool { return IsScreen(f, globs, always) }) {
		return true
	}
	return len(List(root)) > 0
}

// Evaluate judges one change. A new screen file needs a valid approval or
// waiver whose screen globs match it, or an exemption comment with a reason;
// a changed file matching a started record that is neither approved nor
// waived is in scope too (any UI file when that record names no screens).
func Evaluate(root string, changed, added, globs []string, now time.Time) Coverage {
	states := loadStates(root, now)
	covered := func(file string) bool {
		return slices.ContainsFunc(states, func(s recordState) bool { return s.resolved && matchAny(s.covers, file) })
	}
	var v Coverage
	seen := map[string]bool{}
	webUI := WebUI(root)
	for _, file := range added {
		if !IsScreen(file, globs, webUI) || covered(file) {
			continue
		}
		seen[file] = true
		if reason, found := Exemption(root, file); found {
			if reason != "" {
				v.Exempt = append(v.Exempt, Exempt{File: file, Reason: reason})
				continue
			}
			v.Missing = append(v.Missing, Uncovered{File: file, Why: "its autopus:ux-exempt comment gives no reason"})
			continue
		}
		f := Uncovered{File: file, Why: "new screen without an approved prototype"}
		if i := slices.IndexFunc(states, func(s recordState) bool { return !s.resolved && matchAny(s.rec.Screens, file) }); i >= 0 {
			f.Record, f.Why = states[i].rec.ID, states[i].why
		}
		v.Missing = append(v.Missing, f)
	}
	for _, st := range states {
		if st.resolved {
			continue
		}
		for _, file := range changed {
			if seen[file] || covered(file) {
				continue
			}
			inScope := matchAny(st.rec.Screens, file)
			if len(st.rec.Screens) == 0 {
				inScope = IsUIFile(file)
			}
			if inScope {
				seen[file] = true
				v.Missing = append(v.Missing, Uncovered{File: file, Record: st.rec.ID, Why: st.why})
			}
		}
	}
	sort.Slice(v.Missing, func(i, j int) bool { return v.Missing[i].File < v.Missing[j].File })
	return v
}
