package debt

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// RoleImpl is one implementation of a role as reported.
type RoleImpl struct {
	Unit     string `json:"unit"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Lines    int    `json:"lines"`
	What     string `json:"what"`
	Declared string `json:"declared,omitempty"`
	Owner    bool   `json:"owner,omitempty"`
}

// RoleReport is a role, its owner and its implementations, largest first.
type RoleReport struct {
	Role      string     `json:"role"`
	Owner     string     `json:"owner,omitempty"`
	Confirmed bool       `json:"confirmed"`
	Declared  bool       `json:"declared,omitempty"` // a role a code comment declared new
	Impls     []RoleImpl `json:"implementations,omitempty"`
}

// Roles reports every role the registry names or the tree implements.
func Roles(ctx context.Context, root string) ([]RoleReport, Concepts, error) {
	x, files, reg, err := openIndex(ctx, root, time.Time{})
	if err != nil {
		return nil, reg, err
	}
	defer x.save(root)
	return roleReports(gather(files, x.Files, x.custom), reg, files, x.Files), reg, nil
}

func roleReports(byRole map[string][]*impl, reg Concepts, files []string, entries map[string]*fileEntry) []RoleReport {
	reports := map[string]*RoleReport{}
	get := func(name string) *RoleReport {
		if reports[name] == nil {
			reports[name] = &RoleReport{Role: name}
		}
		return reports[name]
	}
	for _, r := range reg.Roles {
		rr := get(r.Name)
		rr.Owner, rr.Confirmed = r.Owner, !r.Draft && r.Owner != ""
	}
	for _, f := range files {
		for _, d := range entries[f].Decls {
			if d.How == "new" {
				rr := get(d.Role)
				if rr.Owner == "" {
					rr.Owner, rr.Declared = f, true
				}
			}
		}
	}
	for role, ims := range byRole {
		rr := get(role)
		for _, im := range ims {
			h := im.hits[0]
			rr.Impls = append(rr.Impls, RoleImpl{Unit: im.unit, File: h.file, Line: h.Line, Lines: im.lines, What: h.What,
				Declared: im.declared, Owner: rr.Confirmed && owns(rr.Owner, im.unit, im.files())})
		}
		sort.SliceStable(rr.Impls, func(a, b int) bool { return rr.Impls[a].Lines > rr.Impls[b].Lines })
	}
	out := make([]RoleReport, 0, len(reports))
	for _, r := range reports {
		out = append(out, *r)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Role < out[b].Role })
	return out
}

// Draft is the registry with every unconfirmed role that has two or more
// implementations proposed: the largest as owner, the rest as candidates,
// marked draft until a person confirms. Confirmed roles are kept as they
// are.
func Draft(reports []RoleReport, reg Concepts) Concepts {
	out := Concepts{Callers: reg.Callers}
	for _, r := range reg.Roles {
		if !r.Draft {
			out.Roles = append(out.Roles, r)
		}
	}
	for _, r := range reports {
		if _, ok := reg.Confirmed(r.Role); ok || r.Declared || len(r.Impls) < 2 {
			continue
		}
		c := Concept{Name: r.Role, Draft: true}
		if i := reg.index(r.Role); i >= 0 {
			c = reg.Roles[i]
			c.Draft, c.Candidates = true, nil
		}
		c.Owner = unitPath(r.Impls[0].Unit, r.Impls[0].File)
		for _, im := range r.Impls[1:] {
			c.Candidates = append(c.Candidates, unitPath(im.Unit, im.File))
		}
		out.Roles = append(out.Roles, c)
	}
	sort.SliceStable(out.Roles, func(a, b int) bool { return out.Roles[a].Name < out.Roles[b].Name })
	return out
}

const conceptsHeader = "# Role registry: one owner per role. `auto debt concepts --draft` proposes owners (draft: true);\n" +
	"# a person confirms a role by checking its owner and deleting `draft: true`. A new implementation of a\n" +
	"# confirmed role outside its owner fails `auto debt check` until a comment at it declares\n" +
	"# `autopus:capability <role> replaces=<path>|extends=<owner>|new`.\n"

// WriteConcepts writes the registry to root.
func WriteConcepts(root string, c Concepts) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	dst := filepath.Join(root, filepath.FromSlash(ConceptsPath))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, append([]byte(conceptsHeader), data...), 0o644)
}

// RuleText is the session rule that shows the confirmed owners before
// anything is built; empty when no role is confirmed.
func RuleText(reports []RoleReport) string {
	var lines []string
	for _, r := range reports {
		if !r.Confirmed && !r.Declared {
			continue
		}
		lines = append(lines, fmt.Sprintf("- %s: use `%s`", r.Role, r.Owner))
	}
	if len(lines) == 0 {
		return ""
	}
	return "# Capability owners\n\n" +
		"Before building any of these, find and extend its owner instead of writing a second implementation. A new one " +
		"outside the owner fails `auto debt check` (the Stop hook and CI) until a comment at it declares " +
		"`autopus:capability <role> replaces=<path>`, `extends=<owner>` or `new`. Roles live in " + ConceptsPath + ".\n\n" +
		strings.Join(lines, "\n") + "\n"
}
