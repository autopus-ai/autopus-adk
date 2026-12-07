package debt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// RoleImpl is one implementation of a role as reported.
type RoleImpl struct {
	Unit     string `json:"unit"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Lines    int    `json:"lines"`
	What     string `json:"what"`
	Code     bool   `json:"code,omitempty"` // code that does the work, not a table describing it
	Declared string `json:"declared,omitempty"`
	Invalid  string `json:"invalid_declaration,omitempty"`
	Owner    bool   `json:"owner,omitempty"`
}

// RoleReport is a role, its owner and its implementations, largest first.
type RoleReport struct {
	Role      string     `json:"role"`
	Owner     string     `json:"owner,omitempty"`
	Confirmed bool       `json:"confirmed"`
	Declared  bool       `json:"declared,omitempty"` // a role a code comment declared new, not yet confirmed
	Impls     []RoleImpl `json:"implementations,omitempty"`
	// Excluded are the registry's not-a-member entries, each with whether
	// it still matches an implementation.
	Excluded []NotMember `json:"excluded,omitempty"`
}

// Roles reports every role the registry names or the tree implements. A
// registry that cannot be used is its error.
func Roles(ctx context.Context, root string) ([]RoleReport, Concepts, error) {
	x, files, reg, regErr, err := openIndex(ctx, root, time.Time{})
	if err == nil {
		err = regErr
	}
	if err != nil {
		return nil, reg, err
	}
	defer x.save(root)
	byRole := gather(files, x.Files, x.custom)
	relabel(byRole, reg)
	excludeMembers(byRole, reg)
	capabilityItems(byRole, reg, knownFrom(nil), nil) // validates the declarations
	reports := roleReports(byRole, reg)
	live, _ := liveTables(files, x.Files)
	for _, t := range live {
		if d := tableDecl(x.Files, t); d != nil && d.How == "new" {
			reports = addDeclared(reports, d.Role, t.AtFile)
		}
	}
	sort.Slice(reports, func(a, b int) bool { return reports[a].Role < reports[b].Role })
	return reports, reg, nil
}

func addDeclared(reports []RoleReport, role, owner string) []RoleReport {
	for _, r := range reports {
		if r.Role == role {
			return reports
		}
	}
	return append(reports, RoleReport{Role: role, Owner: owner, Declared: true})
}

func roleReports(byRole map[string][]*impl, reg Concepts) []RoleReport {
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
		rr.Excluded = append(rr.Excluded, r.Not...)
	}
	for role, ims := range byRole {
		rr := get(role)
		for _, im := range ims {
			h := im.hits[0]
			ri := RoleImpl{Unit: im.unit, File: h.file, Line: h.Line, Lines: im.lines, What: h.What, Invalid: im.bad,
				Code: !strings.HasPrefix(im.unit, "table:"), Owner: rr.Confirmed && owns(rr.Owner, im.unit, append(im.files(), im.aliases...))}
			if im.decl != nil {
				ri.Declared = im.decl.Role + " " + im.decl.How
			}
			rr.Impls = append(rr.Impls, ri)
		}
		sort.SliceStable(rr.Impls, func(a, b int) bool { return rr.Impls[a].Lines > rr.Impls[b].Lines })
	}
	for _, ims := range byRole {
		for _, im := range ims {
			if im.decl != nil && im.decl.How == "new" {
				if rr := get(im.decl.Role); rr.Owner == "" {
					rr.Owner, rr.Declared = im.hits[0].file, true
				}
			}
		}
	}
	out := make([]RoleReport, 0, len(reports))
	for _, r := range reports {
		out = append(out, *r)
	}
	return out
}

// Draft is the registry with every unconfirmed role that has two or more
// implementations proposed, marked draft until a person confirms: as owner
// the largest implementation in code (the code that does the work), or,
// for a role that is only tables, the largest table; the rest as
// candidates. Confirmed roles are kept as they are.
func Draft(reports []RoleReport, reg Concepts) Concepts {
	out := Concepts{Callers: reg.Callers}
	for _, r := range reg.Roles {
		// A person's exclusions are kept whatever happens to the draft.
		if !r.Draft || len(r.Not) > 0 {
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
		impls := append([]RoleImpl(nil), r.Impls...)
		sort.SliceStable(impls, func(a, b int) bool { return impls[a].Code && !impls[b].Code })
		c.Owner = unitPath(impls[0].Unit, impls[0].File)
		for _, im := range impls[1:] {
			c.Candidates = append(c.Candidates, unitPath(im.Unit, im.File))
		}
		if i := out.index(c.Name); i >= 0 {
			out.Roles[i] = c // one entry per role, keeping its not: list
		} else {
			out.Roles = append(out.Roles, c)
		}
	}
	sort.SliceStable(out.Roles, func(a, b int) bool { return out.Roles[a].Name < out.Roles[b].Name })
	return out
}

// DraftPath is where a draft goes when the registry holds a person's work.
const DraftPath = ".autopus/concepts.draft.yaml"

const conceptsHeader = "# Role registry: one owner per role. `auto debt concepts --draft` proposes owners (draft: true);\n" +
	"# a person confirms a role by checking its owner and deleting `draft: true`. A new implementation of a\n" +
	"# confirmed role outside its owner fails `auto debt check` until a comment at it declares\n" +
	"# `autopus:capability <role> replaces=<implementation>|extends=<owner>|new`.\n"

// WriteDraft writes a draft registry and returns where: the registry itself
// when there is none yet or it holds only drafts and the generated header,
// otherwise DraftPath next to it, so a person's confirmed roles and
// comments are never rewritten. Both go through a check that refuses a
// symbolic link or anything but a regular file.
func WriteDraft(root string, c Concepts) (string, error) {
	data, err := yaml.Marshal(c)
	if err != nil {
		return "", err
	}
	dst := ConceptsPath
	old, err := harnessfb.ReadFile(root, ConceptsPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return "", err
	default:
		cur, perr := ParseConcepts(old)
		if perr != nil || personal(old, cur) {
			dst = DraftPath
		}
	}
	if fi, err := os.Lstat(filepath.Join(root, filepath.FromSlash(dst))); err == nil && !fi.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file; not writing through it", dst)
	}
	return dst, harnessfb.WriteFile(root, dst, append([]byte(conceptsHeader), data...))
}

// personal reports a registry with a confirmed role or a comment of its own.
func personal(data []byte, c Concepts) bool {
	for _, r := range c.Roles {
		if !r.Draft || len(r.Not) > 0 {
			return true
		}
	}
	body := strings.TrimPrefix(string(data), conceptsHeader)
	for _, l := range strings.Split(body, "\n") {
		if strings.Contains(l, "#") {
			return true
		}
	}
	return false
}

// RuleText is the session rule that shows the confirmed owners before
// anything is built; empty when no role is confirmed. A role a comment
// declared new is not shown until a person confirms it in the registry.
func RuleText(reports []RoleReport) string {
	var lines []string
	for _, r := range reports {
		if !r.Confirmed {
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
		"`autopus:capability <role> replaces=<implementation>` or `extends=<owner>`. Roles live in " + ConceptsPath + ".\n\n" +
		strings.Join(lines, "\n") + "\n"
}

// WriteConcepts writes the registry to root as given, through the same
// checks as WriteDraft.
func WriteConcepts(root string, c Concepts) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return harnessfb.WriteFile(root, ConceptsPath, append([]byte(conceptsHeader), data...))
}
