package debt

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// BaselinePath is where a project commits the debt it already carries.
const BaselinePath = ".autopus/debt/baseline.json"

// ErrNoBaseline means the project has not committed a baseline yet.
var ErrNoBaseline = errors.New("no debt baseline: run `auto debt baseline` and commit " + BaselinePath)

// Baseline is the committed record of known debt.
type Baseline struct {
	Version int    `json:"version"` // 2: markers keyed by text alone, duplicates with their windows; 3: roles and tables
	Items   []Item `json:"items"`
	// Tables are the known tables, by name: a table is not debt, so the
	// file keeps one line each instead of an item.
	Tables []string `json:"tables,omitempty"`
	// Units are every implementation of a role, "<role> <unit>".
	Units []string `json:"units,omitempty"`
}

// LoadBaseline reads root's baseline, less the items a row of
// FalsePositivesPath declares: the old place of a declared item must not
// excuse a new copy of it.
func LoadBaseline(root string) (Baseline, error) {
	b, err := readBaseline(root)
	if err != nil {
		return b, err
	}
	declared := loadFalsePositives(root).declared()
	kept := b.Items[:0:0]
	for _, it := range b.Items {
		if k := DeclKey(it); k == "" || !declared[k] {
			kept = append(kept, it)
		}
	}
	b.Items = kept
	return b, nil
}

func readBaseline(root string) (Baseline, error) {
	var b Baseline
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(BaselinePath)))
	if errors.Is(err, os.ErrNotExist) {
		return b, ErrNoBaseline
	}
	if err != nil {
		return b, err
	}
	if err := json.Unmarshal(data, &b); err != nil {
		return b, fmt.Errorf("debt: %s: %w", BaselinePath, err)
	}
	return b.withTables(), nil
}

// New are the items not in the baseline (see Unknown).
func New(items []Item, base Baseline) []Item { return Unknown(items, base, nil) }

// InChange reports an item a change added; Unknown uses it to decide which
// of several identical markers are the new ones.
type InChange func(Item) bool

// Unknown are the items the baseline does not account for, compared one by
// one: identical markers by count (one deleted and one added is still new),
// near-limit files by path, and a duplicate as known when every window of
// it was in a baseline duplicate, or it spans the same files as one and has
// not grown (a copy edited, or renamed in both). When markers outnumber the
// baseline, the ones the change added (inChange) are the new ones.
func Unknown(items []Item, base Baseline, inChange InChange) []Item {
	known := map[string]bool{}
	markerCount := map[string]int{}
	ruleCopies := map[string]int{}
	baseWins := map[string]bool{}
	setCount := map[string]int{}
	setLines := map[string]int{}
	for _, b := range base.Items {
		switch b.Kind {
		case KindMarker, KindUnsafeWrite, KindVacuous:
			markerCount[b.Key]++
		case KindRule:
			ruleCopies[b.Key] = len(b.Members)
		case KindDuplicate:
			for _, w := range b.Wins {
				baseWins[w] = true
			}
			setCount[placeSet(b)]++
			setLines[placeSet(b)] = max(setLines[placeSet(b)], b.Lines)
		}
		known[b.Key] = true
	}
	var parBase []Item
	for _, b := range base.Items {
		if b.Kind == KindParallel {
			parBase = append(parBase, b)
		}
	}
	var out []Item
	byText := map[string][]Item{}
	var dups, pars []Item
	for _, it := range items {
		switch it.Kind {
		case KindMarker, KindUnsafeWrite, KindVacuous:
			byText[it.Key] = append(byText[it.Key], it)
		case KindRule:
			// A known pair never excuses an additional copy.
			if len(it.Members) > ruleCopies[it.Key] && (base.measures(it) || inChange != nil && inChange(it)) {
				out = append(out, it)
			}
		case KindDuplicate:
			dups = append(dups, it)
		case KindParallel:
			pars = append(pars, it)
		case KindInvariant:
			out = append(out, it)
		case KindMirror, KindRoleUnit, KindOrphan, KindChurnedPin, KindCircular, KindContextRisk: // never new: a hint, a record, a report
		default:
			if !knownUnit(it, known) && (base.measures(it) || inChange != nil && inChange(it)) {
				out = append(out, it)
			}
		}
	}
	// A duplicate is known by its windows; failing that, by the files it
	// spans, but only as many duplicates per set of files as the baseline
	// had there and none larger (an edited or renamed copy, not a new one).
	used := map[string]int{}
	var byFiles []Item
	for _, it := range dups {
		if known[it.Key] || (len(it.Wins) > 0 && allIn(it.Wins, baseWins)) {
			used[placeSet(it)]++
			continue
		}
		byFiles = append(byFiles, it)
	}
	for _, it := range byFiles {
		set := placeSet(it)
		if it.Lines <= setLines[set] && used[set] < setCount[set] {
			used[set]++
			continue
		}
		out = append(out, it)
	}
	// Parallel items are counted by key (content, not file), so a moved list
	// is known; past the baseline's count, an edited known one (same file,
	// half its members kept) is still the same debt.
	out = append(out, unmatchedParallels(pars, parBase)...)
	for key, same := range byText {
		if !base.measures(same[0]) {
			out = append(out, addedOnly(same, inChange)...)
			continue
		}
		extra := len(same) - markerCount[key]
		if extra <= 0 {
			continue
		}
		if inChange != nil {
			sort.SliceStable(same, func(a, b int) bool { return inChange(same[a]) && !inChange(same[b]) })
		}
		out = append(out, same[:extra]...)
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].File != out[b].File {
			return out[a].File < out[b].File
		}
		return out[a].Line < out[b].Line
	})
	return out
}

func placeSet(it Item) string {
	p := it.Places()
	sort.Strings(p)
	return strings.Join(p, "\x00")
}

func allIn(ws []string, set map[string]bool) bool {
	for _, w := range ws {
		if !set[w] {
			return false
		}
	}
	return true
}

// Blocking are the new items that send a change back; a file near the
// size limit only warns.
func Blocking(items []Item) (block, warn []Item) {
	for _, it := range items {
		if it.Kind == KindMirror || it.Kind == KindOrphan || it.Kind == KindChurnedPin || it.Kind == KindRoleUnit || it.Kind == KindCircular || it.Kind == KindContextRisk {
			continue // a hint or a report, neither blocks nor warns
		}
		if it.Kind == KindNearLimit {
			warn = append(warn, it)
		} else {
			block = append(block, it)
		}
	}
	return block, warn
}

// ErrNewDebt refuses a baseline rewrite that would accept new items.
var ErrNewDebt = errors.New("the work tree has debt items the baseline does not: remove them, or pass --force to record them")

// WriteBaseline records items as root's baseline. Over an existing baseline
// it refuses to accept new items unless force: the baseline only shrinks on
// its own.
func WriteBaseline(root string, items []Item, force bool) (added, removed int, err error) {
	return WriteBaselineIn(root, items, force, nil)
}

// WriteBaselineIn is WriteBaseline judging roles and tables against an
// older baseline by the lines a change adds (inChange, against the base the
// change started from): known ones are recorded, added ones refused.
// Without inChange an older baseline cannot tell them apart, so the
// rewrite needs --force.
func WriteBaselineIn(root string, items []Item, force bool, inChange InChange) (added, removed int, err error) {
	old, err := LoadBaseline(root)
	switch {
	case errors.Is(err, ErrNoBaseline):
	case err != nil && force:
		// An unreadable baseline (a merge conflict in it) is rewritten from
		// the tree, by a person who says so.
	case err != nil:
		return 0, 0, fmt.Errorf("%w; fix the file, or rewrite it from the tree with --force", err)
	default:
		if !old.Current() && inChange == nil && !force && old.hasUnmeasured(items) {
			return 0, 0, ErrUnjudged
		}
		blockNew, _ := Blocking(Unknown(items, old, inChange))
		if len(blockNew) > 0 && !force {
			return len(blockNew), 0, ErrNewDebt
		}
		added = len(New(items, old))
		if raw, err := readBaseline(root); err == nil {
			old = raw // declared items leave the file: count them as removed
		}
		removed = len(New(old.Items, Baseline{Version: baselineVersion, Items: items}))
	}
	sorted, tables, units := recorded(items)
	for i := range sorted {
		if sorted[i].Kind == KindParallel || sorted[i].Kind == KindCapability {
			// Identity is the key, file and members; the other places
			// grow with the square of a group and are not read back.
			sorted[i].Also, sorted[i].Ends = nil, nil
		}
	}
	sort.SliceStable(sorted, func(a, b int) bool { return sorted[a].Key < sorted[b].Key })
	data, err := json.MarshalIndent(Baseline{Version: baselineVersion, Items: sorted, Tables: tables, Units: units}, "", "  ")
	if err != nil {
		return 0, 0, err
	}
	dst := filepath.Join(root, filepath.FromSlash(BaselinePath))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return 0, 0, err
	}
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return 0, 0, err
	}
	return added, removed, os.Rename(tmp, dst)
}

// unmatchedParallels matches each baseline parallel item to at most one
// current item, so one known list cannot excuse its own copy: first the
// same key in the same file (the nearest line), then the same key anywhere
// (a moved list), then an edited version in the same file (half its members
// kept, or the same name). What is left is new.
func unmatchedParallels(items, base []Item) []Item {
	owner := make([]int, len(base)) // the item a baseline item excuses, or -1
	for j := range owner {
		owner[j] = -1
	}
	movedBy := make([]bool, len(base)) // claimed by the same key in another file
	done := make([]bool, len(items))
	pass := func(moved bool, match func(it, b Item) bool) {
		for i, it := range items {
			if done[i] {
				continue
			}
			best := -1
			for j, b := range base {
				if owner[j] >= 0 || !match(it, b) {
					continue
				}
				if best < 0 || abs(b.Line-it.Line) < abs(base[best].Line-it.Line) {
					best = j
				}
			}
			if best >= 0 {
				owner[best], movedBy[best], done[i] = i, moved, true
			}
		}
	}
	edited := func(it, b Item) bool {
		if path.Dir(it.File) != path.Dir(b.File) || parallelKind(it.Key) != parallelKind(b.Key) {
			return false
		}
		if parallelKind(it.Key) == "name" {
			return it.Text == b.Text
		}
		return sameShape(it.Members, b.Members)
	}
	pass(false, func(it, b Item) bool { return it.Key == b.Key && it.File == b.File })
	pass(true, func(it, b Item) bool { return it.Key == b.Key })
	pass(false, func(it, b Item) bool { return it.File == b.File && edited(it, b) }) // the same file first
	pass(false, edited)
	// An edited original whose baseline item went to a same-key item in
	// another file takes it back: that item is the old content copied, so
	// one baseline item never excuses both.
	for i, it := range items {
		if done[i] {
			continue
		}
		for j, b := range base {
			if movedBy[j] && edited(it, b) && b.File == it.File {
				done[owner[j]] = false
				owner[j], movedBy[j], done[i] = i, false, true
				break
			}
		}
	}
	pass(false, edited) // an item the reclaim displaced gets its own edited match
	var out []Item
	for i, it := range items {
		if !done[i] {
			out = append(out, it)
		}
	}
	return out
}
