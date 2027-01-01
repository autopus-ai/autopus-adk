package debt

import (
	"errors"
	"path"
	"sort"
	"strings"
)

// KindRoleUnit records one implementation of a role, debt or not (the only
// one, the owner, a declared one). It is never shown and never new: the
// baseline keeps them so that when a role grows from one implementation to
// two, only the added one is new.
const KindRoleUnit Kind = "role-unit"

// baselineVersion 3 records capability items, role units and the known
// tables; 4 raw writes and vacuous tests; 5 duplicate Go rules;
// 6 duplicate Python, Rust and TypeScript rules; 7 non-independent Go assertions.
// 8 distinguishes swallowed external command failures from other vacuous tests.
const baselineVersion = 8

// Current reports a baseline that measured every kind. One written before
// a kind existed knows none of its items: a check against it judges that
// kind by the lines a change adds (see Unknown's inChange).
func (b Baseline) Current() bool { return b.Version >= baselineVersion }

// sinceVersion is the baseline version that first recorded a kind.
func sinceVersion(it Item) int {
	switch it.Kind {
	case KindRule:
		if path.Ext(it.File) != ".go" {
			return 6
		}
		return 5
	case KindCapability, KindTable, KindDeclaration:
		return 3
	case KindVacuous:
		if strings.HasPrefix(it.Key, commandCheckPrefix) {
			return 8
		}
		if strings.HasPrefix(it.Key, independentCheckPrefix) {
			return 7
		}
		return 4
	case KindUnsafeWrite, KindSafeHelper:
		return 4
	}
	return 0
}

// measures reports whether the baseline recorded this kind for this language.
func (b Baseline) measures(it Item) bool { return b.Version >= sinceVersion(it) }

// withTables expands the baseline's table names and role units into items.
func (b Baseline) withTables() Baseline {
	for _, t := range b.Tables {
		b.Items = append(b.Items, Item{Kind: KindTable, Key: string(KindTable) + "\x00" + t, Text: "table " + t})
	}
	for _, u := range b.Units {
		role, unit, _ := strings.Cut(u, " ")
		b.Items = append(b.Items, Item{Kind: KindRoleUnit, Key: roleUnitKey(role, unit), Members: []string{role, unit}})
	}
	b.Tables, b.Units = nil, nil
	return b
}

// recorded are the items a baseline keeps, its table names and its role
// units: hints, reports and bad declarations are measured each time.
func recorded(items []Item) (kept []Item, tables, units []string) {
	for _, it := range items {
		switch it.Kind {
		case KindMirror, KindOrphan, KindChurnedPin, KindDeclaration, KindCircular, KindContextRisk, KindInvariant:
		case KindTable:
			tables = append(tables, strings.TrimPrefix(it.Key, string(KindTable)+"\x00"))
		case KindRoleUnit:
			units = append(units, it.Members[0]+" "+it.Members[1])
		default:
			kept = append(kept, it)
		}
	}
	sort.Strings(tables)
	sort.Strings(units)
	return kept, tables, units
}

// knownUnit reports a capability item whose implementation the baseline
// already had: as an item, or as a role's only (or owning) implementation.
func knownUnit(it Item, known map[string]bool) bool {
	return known[it.Key] || it.Kind == KindCapability && len(it.Members) == 2 && known[roleUnitKey(it.Members[0], it.Members[1])]
}

// ErrUnjudged refuses to record previously unmeasured items
// when nothing says which of them the change added.
var ErrUnjudged = errors.New("the baseline predates some measured kinds (roles, tables, raw writes, vacuous tests, duplicate rules, non-independent assertions), and no base to compare the change with was found: " +
	"pass --base <ref> (the branch the change started from) so new ones are refused, or --force to record them all")

func (b Baseline) hasUnmeasured(items []Item) bool {
	for _, it := range items {
		if !b.measures(it) {
			return true
		}
	}
	return false
}

// addedOnly are the items a change added, for a kind the baseline never
// measured: none when nothing says what the change added.
func addedOnly(items []Item, inChange InChange) []Item {
	var out []Item
	for _, it := range items {
		if inChange != nil && inChange(it) {
			out = append(out, it)
		}
	}
	return out
}
