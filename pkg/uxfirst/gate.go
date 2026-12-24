package uxfirst

import (
	"fmt"
	"slices"
	"sort"

	"github.com/insajin/autopus-adk/pkg/checklist"
)

// Uncovered is a file the gate found designed without references.
type Uncovered struct {
	File   string
	Record string // the record that names it, if any
	Why    string
}

// Exempt is a screen exempted by an autopus:ux-exempt comment.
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
	rec     Record
	refs    []Ref
	covers  []string // screen globs that are researched, waived or approved earlier
	settled bool     // waived or approved earlier: its other screens are not in scope
}

func loadStates(root string) []recordState {
	var out []recordState
	for _, rec := range List(root) {
		st := recordState{rec: rec}
		st.refs, _ = Refs(root, rec.ID)
		st.covers = Researched(rec, st.refs)
		if w, ok := LoadWaiver(root, rec.ID); ok {
			st.settled, st.covers = true, append(st.covers, w.Screens...)
		}
		if approved := approvedScreens(root, rec.ID); len(approved) > 0 {
			st.settled, st.covers = true, append(st.covers, approved...)
		}
		out = append(out, st)
	}
	return out
}

// names reports whether the record puts file in scope: it matches a screen
// glob and is no test or story, or the record has no globs yet and file is any
// UI file.
func (s recordState) names(file string) bool {
	if len(s.rec.Screens) == 0 {
		return IsUIFile(file)
	}
	return matchAny(s.rec.Screens, file) && !testOrStory(file)
}

// why says what the record still lacks for file.
func (s recordState) why(file string) string {
	if len(s.rec.Screens) == 0 {
		return "the record names no --screen globs yet"
	}
	best := 0
	for _, g := range s.rec.Screens {
		if checklist.MatchGlob(g, file) {
			best = max(best, productRefs(s.refs, g))
		}
	}
	return fmt.Sprintf("%d of %d product references recorded", best, MinRefs)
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

// Evaluate judges one change. A new or largely rewritten screen file needs a
// record whose screen globs match it and hold MinRefs product references, a
// waiver, or an exemption comment with a reason. Any other changed file that
// an unsettled record names is in scope too.
func Evaluate(root string, changed, added, rewritten, globs []string) Coverage {
	states := loadStates(root)
	covered := func(file string) bool {
		return slices.ContainsFunc(states, func(s recordState) bool { return matchAny(s.covers, file) })
	}
	var v Coverage
	webUI := WebUI(root)
	for _, file := range changed {
		isNew := slices.Contains(added, file)
		designed := (isNew || slices.Contains(rewritten, file)) && IsScreen(file, globs, webUI)
		named := slices.IndexFunc(states, func(s recordState) bool { return !s.settled && s.names(file) })
		if (!designed && named < 0) || covered(file) {
			continue
		}
		f := Uncovered{File: file, Why: "rewritten screen without references"}
		if isNew {
			f.Why = "new screen without references"
		}
		if named >= 0 {
			f.Record, f.Why = states[named].rec.ID, states[named].why(file)
		}
		if reason, found := Exemption(root, file); found && reason != "" {
			v.Exempt = append(v.Exempt, Exempt{File: file, Reason: reason})
			continue
		} else if found {
			f.Why = "its autopus:ux-exempt comment gives no reason"
		}
		v.Missing = append(v.Missing, f)
	}
	sort.Slice(v.Missing, func(i, j int) bool { return v.Missing[i].File < v.Missing[j].File })
	return v
}
