package debt

import (
	"fmt"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// NotMember is a registry entry saying an implementation the heuristics
// match is not a member of the role: a table (`table: ai_models`) or a path
// (a file, or a directory and everything under it), with the reason a person
// gave. It is the way out for a member that cannot carry a declaration
// comment, such as a table created by an applied migration.
type NotMember struct {
	Table  string `yaml:"table,omitempty" json:"table,omitempty"`
	Path   string `yaml:"path,omitempty" json:"path,omitempty"`
	Reason string `yaml:"reason" json:"reason"`
	// Line is where the entry is in the registry, for a stale entry's report.
	Line int `yaml:"-" json:"line,omitempty"`
	// Matched reports, after a scan, whether the entry excluded anything.
	Matched bool `yaml:"-" json:"matched"`
}

// Target is the entry as an owner-style unit or path.
func (n NotMember) Target() string {
	if n.Table != "" {
		return "table:" + strings.TrimPrefix(n.Table, "table:")
	}
	return n.Path
}

// parseNot reads a role's `not:` entries: each names exactly one of table
// or path, and gives a reason.
func parseNot(role string, node yaml.Node) ([]NotMember, error) {
	if node.Kind == 0 || node.Kind == yaml.ScalarNode && node.Tag == "!!null" {
		return nil, nil
	}
	if node.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%w: role %q: not must be a list", ErrConcepts, role)
	}
	var out []NotMember
	for _, item := range node.Content {
		var n NotMember
		if err := item.Decode(&n); err != nil {
			return nil, fmt.Errorf("%w: role %q: not entry at line %d: %v", ErrConcepts, role, item.Line, err)
		}
		n.Table, n.Path, n.Reason = strings.TrimSpace(n.Table), strings.TrimSpace(n.Path), strings.TrimSpace(n.Reason)
		if n.Path != "" {
			n.Path = path.Clean(n.Path)
		}
		n.Line = item.Line
		switch {
		case (n.Table == "") == (n.Path == ""):
			return nil, fmt.Errorf("%w: role %q: not entry at line %d names exactly one of table or path", ErrConcepts, role, n.Line)
		case n.Reason == "":
			return nil, fmt.Errorf("%w: role %q: not entry at line %d needs a reason", ErrConcepts, role, n.Line)
		}
		out = append(out, n)
	}
	return out, nil
}

// notFor is the exclusion list of a role as gathered: its own name, or the
// name without a group label.
func (c Concepts) notFor(role string) []*NotMember {
	var out []*NotMember
	for i := range c.Roles {
		r := &c.Roles[i]
		if r.Name != role && r.Name != baseRole(role) {
			continue
		}
		for j := range r.Not {
			out = append(out, &r.Not[j])
		}
	}
	return out
}

// excludeMembers removes from byRole every implementation a registry entry
// says is not a member, marks the entries that matched, and returns a
// bad-declaration item for each entry that matched nothing: an exclusion
// that outlived its member would hide the next one silently.
func excludeMembers(byRole map[string][]*impl, reg Concepts) []Item {
	for i := range reg.Roles {
		for j := range reg.Roles[i].Not {
			reg.Roles[i].Not[j].Matched = false
		}
	}
	var excluded []Item
	for role, ims := range byRole {
		nots := reg.notFor(role)
		if len(nots) == 0 {
			continue
		}
		kept := ims[:0]
		for _, im := range ims {
			if n := excludedBy(nots, im); n != nil {
				n.Matched = true
				// The baseline still records it as one of the role's units:
				// dropping the entry later must bring it back as known, not new.
				excluded = append(excluded, Item{Kind: KindRoleUnit, Key: roleUnitKey(role, im.unit), File: im.hits[0].file,
					Line: im.hits[0].Line, Members: []string{baseRole(role), im.unit}})
				continue
			}
			kept = append(kept, im)
		}
		byRole[role] = kept
	}
	out := excluded
	for _, r := range reg.Roles {
		for _, n := range r.Not {
			if n.Matched {
				continue
			}
			msg := fmt.Sprintf("not %s names no %s implementation; remove the entry", n.Target(), r.Name)
			out = append(out, Item{Kind: KindDeclaration, Key: string(KindDeclaration) + "\x00" + ConceptsPath + "\x00" + digest(r.Name, n.Target()),
				File: ConceptsPath, Line: n.Line, Lines: 1, Text: msg})
		}
	}
	return out
}

func excludedBy(nots []*NotMember, im *impl) *NotMember {
	for _, n := range nots {
		if n.Table != "" {
			if isTableOf(n.Table, im) {
				return n
			}
			continue
		}
		if owns(n.Path, im.unit, im.files()) {
			return n
		}
	}
	return nil
}

// isTableOf reports whether a table entry names an implementation's table
// by the name it was created with or any name it was renamed to, compared
// the way table names are read from SQL (no schema, no quotes, any case).
func isTableOf(table string, im *impl) bool {
	origin, ok := strings.CutPrefix(im.unit, "table:")
	if !ok {
		return false
	}
	want := tableName(strings.TrimPrefix(table, "table:"))
	for _, name := range append([]string{origin}, im.aliases...) {
		if tableName(name) == want {
			return true
		}
	}
	return false
}
