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
	e.Decls = decls(f, lines)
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
	aliases    []string // a renamed table's current name
	hits       []placedHit
	lines      int
	decl       *declAt // the declaration that accounts for it, once it holds
	bad        string  // why its declaration does not hold
}

type placedHit struct {
	file string
	capHit
}

// gather collects the role evidence of the tree into implementations by
// role, each with the declaration above it.
func gather(files []string, entries map[string]*fileEntry, custom []customRole) map[string][]*impl {
	byRole := map[string]map[string]*impl{}
	add := func(file string, h capHit, d *declAt, alias string) {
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
		if alias != "" && !containsStr(im.aliases, alias) {
			im.aliases = append(im.aliases, alias)
		}
		if d != nil && im.decl == nil {
			im.decl = d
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
			add(f, h, declBefore(f, entries[f].Decls, 0, h.Line), "")
		}
	}
	byOrigin := map[string]liveTable{}
	for _, t := range live {
		byOrigin[t.Origin] = t
	}
	for _, h := range tableHits(live, enums) {
		t := byOrigin[strings.TrimPrefix(h.Unit, "table:")]
		add(t.File, h, tableDecl(entries, t), t.Name)
	}
	for _, c := range custom {
		for n, t := range live {
			if c.matchTable(n) {
				add(t.File, capHit{Role: c.Name, Line: t.Line, End: t.End, Unit: "table:" + t.Origin, What: "table " + n},
					tableDecl(entries, t), n)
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

// tableDecl is a table's declaration: right above its CREATE TABLE (after
// the previous table in that file), or right above the statement in a
// later migration that renamed it. An applied migration is never edited.
func tableDecl(entries map[string]*fileEntry, t liveTable) *declAt {
	if t.AtFile != t.File || t.AtLine != t.Line {
		if d := declBefore(t.AtFile, entries[t.AtFile].Decls, prevOp(entries[t.AtFile].Tables, t.AtLine), t.AtLine); d != nil {
			return d
		}
	}
	return declBefore(t.File, entries[t.File].Decls, prevOp(entries[t.File].Tables, t.Line), t.Line)
}

func (im *impl) files() []string {
	var out []string
	for _, h := range im.hits {
		if !containsStr(out, h.file) {
			out = append(out, h.file)
		}
	}
	return out
}

func (im *impl) where() string { return fmt.Sprintf("%s:%d", im.hits[0].file, im.hits[0].Line) }

// capabilityItems are the implementations of a role that has another one:
// every undeclared implementation outside the confirmed owner, when the
// role counts two or more (without a confirmed owner, every one of them);
// a role-unit record for every implementation, so a role growing from one
// to two reports only the added one; and a bad-declaration item for every
// declaration that does not hold. The key is the role (without a group
// label) and the unit, so an edit inside an implementation keeps its
// identity and a new one is new.
func capabilityItems(byRole map[string][]*impl, reg Concepts, kn known, declared *[]string) []Item {
	var out []Item
	roles := make([]string, 0, len(byRole))
	names := map[string]bool{RoleScheduler: true, RoleApproval: true, RoleNotification: true, RoleSimilarTable: true}
	for r := range byRole {
		roles = append(roles, r)
		names[r] = true
	}
	for _, r := range reg.Roles {
		names[r.Name] = true
	}
	sort.Strings(roles)
	for _, role := range roles {
		owner, confirmed := reg.Confirmed(role)
		var rest []*impl
		for _, im := range byRole[role] {
			out = append(out, Item{Kind: KindRoleUnit, Key: roleUnitKey(role, im.unit), File: im.hits[0].file, Line: im.hits[0].Line,
				Members: []string{baseRole(role), im.unit}})
			if im.decl != nil {
				if msg := checkDecl(im.decl, im, byRole[role], reg, names, kn); msg != "" {
					out = append(out, badDecl(im.decl, msg))
					im.bad, im.decl = msg, nil
				}
			}
			switch {
			case confirmed && owns(owner.Owner, im.unit, append(im.files(), im.aliases...)):
			case im.decl == nil:
				rest = append(rest, im)
			default:
				noteDeclared(declared, capabilityKey(role, im.unit))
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
			out = append(out, Item{Kind: KindCapability, Key: capabilityKey(role, im.unit),
				File: h.file, Line: h.Line, Lines: im.lines, Text: text, Also: also, Members: []string{role, im.unit},
				Ends: []int{h.End}})
		}
	}
	return out
}

// capabilityKey is the key of a role implementation's capability item.
func capabilityKey(role, unit string) string {
	return string(KindCapability) + "\x00" + baseRole(role) + "\x00" + unit
}

// noteDeclared adds key to the declared keys a scan reports, when asked.
func noteDeclared(declared *[]string, key string) {
	if declared != nil {
		*declared = append(*declared, key)
	}
}

func roleUnitKey(role, unit string) string {
	return string(KindRoleUnit) + "\x00" + baseRole(role) + "\x00" + unit
}

// tableItems are the tables no declaration accounts for, keyed by the name
// they were created with (a rename keeps the identity) and placed at the
// statement that last named them: the baseline lists the known ones, so
// only a table a change adds is new. A declaration on a table that does
// not hold is a bad-declaration item.
func tableItems(files []string, entries map[string]*fileEntry, kn known, roleTables map[string]bool, declared *[]string) []Item {
	live, _ := liveTables(files, entries)
	var out []Item
	for n, t := range live {
		if partitionOf(n, live) {
			continue
		}
		if d := tableDecl(entries, t); d != nil {
			kind, target, _ := strings.Cut(d.How, "=")
			_, isLive := live[target]
			switch {
			case roleTables[t.Origin]:
				continue // a role's table: its declaration was checked with the role
			case kind == "new" || target != "" && (isLive || kn.tables[target] || kind == "extends"):
				noteDeclared(declared, string(KindTable)+"\x00"+t.Origin)
				continue
			default:
				out = append(out, badDecl(d, fmt.Sprintf("%s=%s names no table", kind, target)))
			}
		}
		out = append(out, Item{Kind: KindTable, Key: string(KindTable) + "\x00" + t.Origin, File: t.AtFile, Line: t.AtLine, Lines: 1,
			Text: "table " + n})
	}
	return out
}
