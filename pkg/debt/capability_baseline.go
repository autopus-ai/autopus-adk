package debt

import (
	"errors"
	"sort"
	"strings"
)

// KindRoleUnit records one implementation of a role, debt or not (the only
// one, the owner, a declared one). It is never shown and never new: the
// baseline keeps them so that when a role grows from one implementation to
// two, only the added one is new.
const KindRoleUnit Kind = "role-unit"

// baselineVersion 3 records capability items, role units and the known
// tables.
const baselineVersion = 3

// Current reports a baseline that measured roles and tables. One written
// before knows none of them: a check against it must judge roles and
// tables by the lines a change adds (see Unknown's inChange).
func (b Baseline) Current() bool { return b.Version >= baselineVersion }

// measures reports whether the baseline recorded items of kind k.
func (b Baseline) measures(k Kind) bool {
	return b.Current() || (k != KindCapability && k != KindTable && k != KindDeclaration)
}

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
		case KindMirror, KindOrphan, KindDeclaration:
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

// ErrUnjudged refuses to record roles and tables over an older baseline
// when nothing says which of them the change added.
var ErrUnjudged = errors.New("the baseline predates roles and tables, and no base to compare the change with was found: " +
	"pass --base <ref> (the branch the change started from) so new ones are refused, or --force to record them all")

func rolesOrTables(items []Item) bool {
	for _, it := range items {
		if it.Kind == KindCapability || it.Kind == KindTable || it.Kind == KindDeclaration {
			return true
		}
	}
	return false
}
