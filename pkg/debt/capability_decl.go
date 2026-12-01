package debt

import (
	"fmt"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"path"
	"regexp"
	"sort"
	"strings"
)

// KindDeclaration is an `autopus:capability` comment that does not hold:
// a new role named like an existing one, an owner that is not the owner, a
// replaced implementation that does not exist. It blocks until fixed and
// is never recorded in the baseline.
const KindDeclaration Kind = "bad-declaration"

// capDecl is an `autopus:capability <role> replaces=<x>|extends=<x>|new`
// comment: the evidence after it in its file is declared.
type capDecl struct {
	Role string
	Line int
	How  string // "new", "replaces=<x>" or "extends=<x>"
}

var declRe = regexp.MustCompile(`^autopus:capability\s+([A-Za-z0-9_./-]+)\s+(new|replaces=\S*|extends=\S*)`)

// decls are the capability declarations in a file's comments: after one of
// the file's comment openers, not inside a string literal.
func decls(file string, lines []string) []capDecl {
	var out []capDecl
	opens := openers(file)
	for i, l := range lines {
		at := strings.Index(l, "autopus:capability")
		if at < 0 || inString(l[:at]) {
			continue
		}
		before := strings.TrimRight(l[:at], " \t")
		commented := false
		for _, op := range opens {
			if k := strings.LastIndex(before, op); k >= 0 && !inString(before[:k]) && strings.TrimSpace(before[k+len(op):]) == "" {
				commented = true
			}
		}
		if !commented && !(path.Ext(file) != "" && strings.HasPrefix(strings.TrimSpace(before), "*")) {
			continue
		}
		if m := declRe.FindStringSubmatch(l[at:]); m != nil {
			how := strings.TrimRight(m[2], "*/->")
			out = append(out, capDecl{Role: m[1], Line: i + 1, How: how})
		}
	}
	return out
}

// declAt is a declaration and its file.
type declAt struct {
	file string
	capDecl
}

// declBefore is the last declaration in ds on a line after from and before
// line: the comment right above the code it explains.
func declBefore(file string, ds []capDecl, from, line int) *declAt {
	var found *declAt
	for _, d := range ds {
		if d.Line > line {
			break
		}
		if d.Line > from {
			found = &declAt{file, d}
		}
	}
	return found
}

// known is what the committed baseline knew, for a `replaces=` that names
// an implementation or table the same change removed.
type known struct {
	units  map[string]bool // role-unit keys
	tables map[string]bool
}

func knownFrom(b *Baseline) known {
	k := known{units: map[string]bool{}, tables: map[string]bool{}}
	if b == nil {
		return k
	}
	for _, it := range b.Items {
		switch it.Kind {
		case KindRoleUnit, KindCapability:
			if len(it.Members) == 2 {
				k.units[it.Members[0]+"\x00"+it.Members[1]] = true
			}
		case KindTable:
			k.tables[strings.TrimPrefix(it.Key, string(KindTable)+"\x00")] = true
		}
	}
	return k
}

// sameRole reports a declaration naming the role of an implementation; the
// tables of one purpose answer to "similar-table" and to their own label.
func sameRole(declared, role string) bool {
	return declared == role || baseRole(role) == declared
}

// baseRole is a role without a group label (similar-table/x is similar-table).
func baseRole(role string) string {
	b, _, _ := strings.Cut(role, "/")
	return b
}

// unitNames are the names a declaration may use for an implementation:
// its unit, its path, its files, and a table's names.
func (im *impl) unitNames() []string {
	names := append([]string{im.unit, strings.TrimPrefix(im.unit, "file:"), strings.TrimPrefix(im.unit, "pkg:"),
		strings.TrimPrefix(im.unit, "table:")}, im.files()...)
	return append(names, im.aliases...)
}

// checkDecl is why a declaration on an implementation does not hold, or "".
func checkDecl(d *declAt, im *impl, others []*impl, reg Concepts, roles map[string]bool, kn known) string {
	owner, confirmed := reg.Confirmed(im.role)
	kind, target, _ := strings.Cut(d.How, "=")
	switch {
	case kind == "new":
		if confirmed {
			return fmt.Sprintf("%s already has an owner (%s): extend it (`extends=%s`) or replace an implementation; a new role is a person's decision in %s",
				im.role, owner.Owner, owner.Owner, ConceptsPath)
		}
		if roles[d.Role] || roles[baseRole(d.Role)] {
			return fmt.Sprintf("%q is an existing role, not a new one: declare `%s replaces=<implementation>` or confirm an owner in %s",
				d.Role, im.role, ConceptsPath)
		}
		return ""
	case !sameRole(d.Role, im.role):
		return fmt.Sprintf("this is a %s implementation, not %q (roles: %s)", im.role, d.Role, strings.Join(sortedKeys(roles), ", "))
	case target == "":
		return "`" + kind + "=` names nothing"
	case kind == "extends":
		if !confirmed {
			return fmt.Sprintf("%s has no confirmed owner to extend: confirm one in %s", im.role, ConceptsPath)
		}
		if strings.TrimSuffix(target, "/") != strings.TrimSuffix(owner.Owner, "/") {
			return fmt.Sprintf("the owner of %s is %s, not %s", im.role, owner.Owner, target)
		}
		return ""
	}
	var names []string
	for _, o := range others {
		if o == im {
			continue
		}
		if containsStr(o.unitNames(), target) {
			return ""
		}
		names = append(names, strings.TrimPrefix(o.unit, "file:"))
	}
	if kn.units[baseRole(im.role)+"\x00"+target] || kn.units[baseRole(im.role)+"\x00table:"+target] || kn.tables[target] {
		return "" // removed in this change
	}
	sort.Strings(names)
	return fmt.Sprintf("replaces=%s names no %s implementation (implementations: %s)", target, im.role, strings.Join(names, ", "))
}

func badDecl(d *declAt, msg string) Item {
	return Item{Kind: KindDeclaration, Key: string(KindDeclaration) + "\x00" + d.file + "\x00" + digest(d.Role, d.How, msg),
		File: d.file, Line: d.Line, Lines: 1, Text: "autopus:capability " + d.Role + " " + d.How + ": " + msg}
}

// roleTables are the tables that implement a role.
func roleTables(byRole map[string][]*impl) map[string]bool {
	out := map[string]bool{}
	for _, ims := range byRole {
		for _, im := range ims {
			if strings.HasPrefix(im.unit, "table:") {
				out[strings.TrimPrefix(im.unit, "table:")] = true
			}
		}
	}
	return out
}

// prevOp is the line of the last table statement before line in a file: a
// declaration comes after it, so one comment covers one table.
func prevOp(ops []tableOp, line int) int {
	end := 0
	for _, op := range ops {
		if op.Line < line {
			end = max(end, op.Line, op.End)
		}
	}
	return end
}

// maxDeclFileBytes bounds the file HasDeclaration reads.
const maxDeclFileBytes = 2 << 20

// HasDeclaration reports whether file (relative to root) carries an
// `autopus:capability` declaration in a comment: what lifts a capability
// or table block.
func HasDeclaration(root, file string) bool {
	data, err := harnessfb.ReadFile(root, file)
	if err != nil || len(data) > maxDeclFileBytes {
		return false
	}
	return len(decls(file, strings.Split(string(data), "\n"))) > 0
}
