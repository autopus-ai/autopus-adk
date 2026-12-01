package debt

import (
	"fmt"
	"path"
	"sort"
	"strings"
	"unicode"
)

// Kinds of the capability measures.
const (
	// KindCapability is an implementation of a role that has another
	// implementation: outside the role's owner when one is confirmed.
	KindCapability Kind = "capability"
	// KindTable is a table no declaration accounts for. It is not debt: the
	// baseline lists the known tables, and only a new one blocks, until it
	// says what it replaces or that it is new.
	KindTable Kind = "new-table"
)

// capabilityEvidence fills a file's role evidence: tables and enums from
// its SQL (a migration, or SQL in a string), declarations, and in product
// code the role signatures and approval-shaped types.
func capabilityEvidence(e *fileEntry, f string, data []byte, lines []string, product bool, custom []customRole) {
	text := string(data)
	e.Decls = decls(lines)
	e.Tables, e.Enums = sqlOps(text)
	if !product || !(path.Ext(f) == ".go" || isJS(f)) {
		return
	}
	e.Caps = codeHits(f, lines, custom)
	if (strings.Contains(text, "ending") || strings.Contains(text, "ENDING")) && pendingRe.MatchString(text) && decidedRe.MatchString(text) {
		for _, t := range types(f, data, lines) {
			if approvalFields(t.Members) {
				e.Caps = append(e.Caps, capHit{Role: RoleApproval, Line: t.Line, End: t.End, Unit: "table:" + typeTable(t.Name),
					What: "type " + t.Name + " (states pending/decided, a decision field)"})
			}
		}
	}
}

func approvalFields(members []string) bool {
	var state, decided bool
	for _, m := range members {
		state = state || stateCol.MatchString(m)
		decided = decided || decisionCol.MatchString(m)
	}
	return state && decided
}

// typeTable is the table name a type is stored in by convention:
// ApprovalRequest is approval_requests, so a type and its table are one
// implementation.
func typeTable(name string) string {
	var b strings.Builder
	rs := []rune(name)
	for i, r := range rs {
		if unicode.IsUpper(r) && i > 0 && (unicode.IsLower(rs[i-1]) || i+1 < len(rs) && unicode.IsLower(rs[i+1])) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	toks := strings.Split(b.String(), "_")
	for len(toks) > 1 {
		switch toks[len(toks)-1] {
		case "row", "record", "model", "entity", "dto", "db":
			toks = toks[:len(toks)-1]
			continue
		}
		break
	}
	return pluralTable(strings.Join(toks, "_"))
}

func pluralTable(s string) string {
	switch {
	case strings.HasSuffix(s, "s"):
		return s
	case strings.HasSuffix(s, "y") && !strings.HasSuffix(s, "ay") && !strings.HasSuffix(s, "ey"):
		return s[:len(s)-1] + "ies"
	}
	return s + "s"
}

// impl is one implementation of a role: the evidence of one unit.
type impl struct {
	role, unit string
	hits       []placedHit
	lines      int
	declared   string // the declaration that accounts for it
}

type placedHit struct {
	file string
	capHit
}

// gather collects the role evidence of the tree into implementations by
// role, and the declarations that name roles as new.
func gather(files []string, entries map[string]*fileEntry, custom []customRole) map[string][]*impl {
	byRole := map[string]map[string]*impl{}
	add := func(file string, h capHit) {
		if byRole[h.Role] == nil {
			byRole[h.Role] = map[string]*impl{}
		}
		im := byRole[h.Role][h.Unit]
		if im == nil {
			im = &impl{role: h.Role, unit: h.Unit}
			byRole[h.Role][h.Unit] = im
		}
		im.hits = append(im.hits, placedHit{file, h})
		im.lines += h.End - h.Line + 1
		from := 0
		if strings.HasPrefix(h.Unit, "table:") {
			from = prevEnd(entries[file].Tables, h.Line)
		}
		if d := declaredBy(entries[file].Decls, h, from); d != "" && im.declared == "" {
			im.declared = d
		}
	}
	live, enums := liveTables(files, entries)
	for _, f := range files {
		for _, h := range entries[f].Caps {
			// Where a schema defines the tables, a queue is its table; the
			// types are its rows (and their DTOs), not more queues.
			if len(live) > 0 && h.Role == RoleApproval && strings.HasPrefix(h.What, "type ") {
				continue
			}
			add(f, h)
		}
	}
	for _, h := range tableHits(live, enums) {
		add(live[strings.TrimPrefix(h.Unit, "table:")].File, h)
	}
	for _, c := range custom {
		for n, t := range live {
			if c.matchTable(n) {
				add(t.File, capHit{Role: c.Name, Line: t.Line, End: t.End, Unit: "table:" + n, What: "table " + n})
			}
		}
	}
	out := map[string][]*impl{}
	for role, units := range byRole {
		for _, im := range units {
			sort.Slice(im.hits, func(a, b int) bool {
				if im.hits[a].file != im.hits[b].file {
					return im.hits[a].file < im.hits[b].file
				}
				return im.hits[a].Line < im.hits[b].Line
			})
			out[role] = append(out[role], im)
		}
		sort.Slice(out[role], func(a, b int) bool { return out[role][a].unit < out[role][b].unit })
	}
	return out
}

// declaredBy is the declaration before a hit in its file, past line from,
// that accounts for it: one naming its role, or one declaring a new role
// (any declaration, for a hit with no role: a table's own declaration).
func declaredBy(ds []capDecl, h capHit, from int) string {
	found := ""
	for _, d := range ds {
		if d.Line > h.Line {
			break
		}
		if d.Line <= from {
			continue
		}
		if d.How == "new" || d.Role == h.Role || h.Role == "" || strings.HasPrefix(h.Role, d.Role+"/") {
			found = d.Role + " " + d.How
		}
	}
	return found
}

func (im *impl) files() []string {
	var out []string
	for _, h := range im.hits {
		if len(out) == 0 || out[len(out)-1] != h.file {
			out = append(out, h.file)
		}
	}
	return out
}

func (im *impl) where() string { return fmt.Sprintf("%s:%d", im.hits[0].file, im.hits[0].Line) }

// capabilityItems are the implementations of a role that has another one:
// every undeclared implementation outside the confirmed owner, when the
// role counts two or more. Without a confirmed owner every implementation
// of such a role is an item. The key is the role and the unit, so an edit
// inside an implementation keeps its identity and a new one is new.
func capabilityItems(byRole map[string][]*impl, reg Concepts) []Item {
	var out []Item
	roles := make([]string, 0, len(byRole))
	for r := range byRole {
		roles = append(roles, r)
	}
	sort.Strings(roles)
	for _, role := range roles {
		owner, confirmed := reg.Confirmed(role)
		var rest []*impl
		for _, im := range byRole[role] {
			switch {
			case confirmed && owns(owner.Owner, im.unit, im.files()):
			case im.declared == "":
				rest = append(rest, im)
			}
		}
		if len(rest) == 0 || (!confirmed && len(rest) < 2) {
			continue
		}
		for _, im := range rest {
			var also []string
			for _, o := range byRole[role] {
				if o != im {
					also = append(also, o.where())
				}
			}
			h := im.hits[0]
			text := role + ": " + strings.TrimPrefix(im.unit, "file:") + " (" + h.What + ")"
			if confirmed {
				text += "; owner " + owner.Owner
			}
			out = append(out, Item{Kind: KindCapability, Key: string(KindCapability) + "\x00" + role + "\x00" + im.unit,
				File: h.file, Line: h.Line, Lines: im.lines, Text: text, Also: also, Members: []string{role, im.unit},
				Ends: []int{h.End}})
		}
	}
	return out
}

// tableItems are the tables no declaration accounts for: the baseline
// lists the known ones, so only a table a change adds is new.
func tableItems(files []string, entries map[string]*fileEntry) []Item {
	live, _ := liveTables(files, entries)
	var out []Item
	for n, t := range live {
		if partitionOf(n, live) || declaredBy(entries[t.File].Decls, capHit{Line: t.Line}, prevEnd(entries[t.File].Tables, t.Line)) != "" {
			continue
		}
		out = append(out, Item{Kind: KindTable, Key: string(KindTable) + "\x00" + n, File: t.File, Line: t.Line, Lines: 1,
			Text: "table " + n})
	}
	return out
}

// prevEnd is the last line of the table created before line in a file: a
// table's declaration comes after it, so one comment covers one table.
func prevEnd(ops []tableOp, line int) int {
	end := 0
	for _, op := range ops {
		if op.Op == "create" && op.Line < line {
			end = max(end, op.End)
		}
	}
	return end
}

// baselineVersion 3 records capability items and the known tables.
const baselineVersion = 3

// measures reports whether the baseline recorded items of kind k. One
// written before roles and tables were measured knows none of them, so
// they are new only where a change adds them (the Stop hook), and the next
// `auto debt baseline` records them without --force.
func (b Baseline) measures(k Kind) bool {
	return b.Version >= baselineVersion || (k != KindCapability && k != KindTable)
}

// withTables expands the baseline's table names into items.
func (b Baseline) withTables() Baseline {
	for _, t := range b.Tables {
		b.Items = append(b.Items, Item{Kind: KindTable, Key: string(KindTable) + "\x00" + t, Text: "table " + t})
	}
	b.Tables = nil
	return b
}

// recorded are the items a baseline keeps and its table names: hints and
// reports are measured each time, not recorded.
func recorded(items []Item) (kept []Item, tables []string) {
	for _, it := range items {
		switch it.Kind {
		case KindMirror, KindOrphan:
		case KindTable:
			tables = append(tables, strings.TrimPrefix(it.Key, string(KindTable)+"\x00"))
		default:
			kept = append(kept, it)
		}
	}
	sort.Strings(tables)
	return kept, tables
}
