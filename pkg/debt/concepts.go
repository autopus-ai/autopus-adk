package debt

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// ConceptsPath is the role registry: for each role the project's one owner
// implementation. A role a person has not confirmed (draft: true) is
// listed but not enforced.
const ConceptsPath = ".autopus/concepts.yaml"

// ErrConcepts is a registry that cannot be used: a role with no owner or
// more than one.
var ErrConcepts = errors.New("role registry " + ConceptsPath)

// Concepts is the role registry.
type Concepts struct {
	Roles []Concept `yaml:"roles"`
	// Callers are more directories (another repository's checkout, relative
	// to the project root) whose code calls this project's routes.
	Callers []string `yaml:"callers,omitempty"`
}

// Concept is one role and its owner.
type Concept struct {
	Name string `yaml:"name"`
	// Owner is a path (a file or a directory, everything under it is the
	// owner) or a unit such as table:<name>.
	Owner      string       `yaml:"owner"`
	Draft      bool         `yaml:"draft,omitempty"`
	Candidates []string     `yaml:"candidates,omitempty"` // other implementations the draft found
	Match      ConceptMatch `yaml:"match,omitempty"`
	Replaces   []string     `yaml:"replaces,omitempty"`
	Extends    string       `yaml:"extends,omitempty"`
	Note       string       `yaml:"note,omitempty"`
	// Not lists implementations the heuristics match that a person says
	// are not this role, each with a reason.
	Not []NotMember `yaml:"not,omitempty"`
}

// ConceptMatch recognises a project's own role: an import path or package
// prefix, a regular expression over code lines, or one over table names.
type ConceptMatch struct {
	ContextKeys []string `yaml:"context_keys,omitempty"`
	Writers     []string `yaml:"writers,omitempty"`
	// States are Go constants only the owner may set or compare with, and
	// Columns the table.column names only the owner's SQL may update.
	States  []string `yaml:"states,omitempty"`
	Columns []string `yaml:"columns,omitempty"`
	Imports []string `yaml:"imports,omitempty"`
	Calls   []string `yaml:"calls,omitempty"`
	Tables  []string `yaml:"tables,omitempty"`
}

// conceptsFile is the file's shape with owner as written: a list of two
// owners must be refused, not silently read as one.
type conceptsFile struct {
	Roles []struct {
		Name       string       `yaml:"name"`
		Owner      yaml.Node    `yaml:"owner"`
		Draft      bool         `yaml:"draft"`
		Candidates []string     `yaml:"candidates"`
		Match      ConceptMatch `yaml:"match"`
		Replaces   []string     `yaml:"replaces"`
		Extends    string       `yaml:"extends"`
		Note       string       `yaml:"note"`
		Not        yaml.Node    `yaml:"not"`
	} `yaml:"roles"`
	Callers []string `yaml:"callers,omitempty"`
}

// LoadConcepts reads root's registry; a project without one has an empty
// registry. A role named twice with different owners, or with a list of
// owners, is ErrConcepts.
func LoadConcepts(root string) (Concepts, error) {
	var c Concepts
	data, err := harnessfb.ReadFile(root, ConceptsPath) // inside root: a link out of it is refused
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	return ParseConcepts(data)
}

// ParseConcepts reads and validates a registry's text.
func ParseConcepts(data []byte) (Concepts, error) {
	var raw conceptsFile
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Concepts{}, fmt.Errorf("%w: %v", ErrConcepts, err)
	}
	c := Concepts{Callers: raw.Callers}
	owners := map[string][]string{}
	var order []string
	for _, r := range raw.Roles {
		k := Concept{Name: r.Name, Draft: r.Draft, Candidates: r.Candidates, Match: r.Match, Replaces: r.Replaces, Extends: r.Extends, Note: r.Note}
		not, err := parseNot(r.Name, r.Not)
		if err != nil {
			return Concepts{}, err
		}
		k.Not = not
		if err := validateWriters(k); err != nil {
			return Concepts{}, err
		}
		var list []string
		switch r.Owner.Kind {
		case yaml.ScalarNode:
			if v := strings.TrimSpace(r.Owner.Value); v != "" {
				list = []string{v}
			}
		case yaml.SequenceNode:
			for _, n := range r.Owner.Content {
				list = append(list, n.Value)
			}
		}
		if k.Name == "" {
			return Concepts{}, fmt.Errorf("%w: a role without a name", ErrConcepts)
		}
		if _, seen := owners[k.Name]; !seen {
			order = append(order, k.Name)
		}
		for _, o := range list {
			if !containsStr(owners[k.Name], o) {
				owners[k.Name] = append(owners[k.Name], o)
			}
		}
		if len(list) > 0 {
			k.Owner = list[0]
		}
		if i := c.index(k.Name); i >= 0 {
			if c.Roles[i].Owner == "" {
				c.Roles[i].Owner = k.Owner
			}
			c.Roles[i].Not = append(c.Roles[i].Not, k.Not...)
			continue
		}
		c.Roles = append(c.Roles, k)
	}
	var bad []string
	for _, name := range order {
		r := c.Roles[c.index(name)]
		switch n := len(owners[name]); {
		case n > 1:
			bad = append(bad, fmt.Sprintf("role %q has %d owners (%s); a role has exactly one owner", name, n, strings.Join(owners[name], ", ")))
		case n == 0 && !r.Draft && len(r.Not) == 0:
			bad = append(bad, fmt.Sprintf("role %q has no owner; name one, or mark it draft: true", name))
		}
	}
	if len(bad) > 0 {
		return Concepts{}, fmt.Errorf("%w: %s", ErrConcepts, strings.Join(bad, "; "))
	}
	return c, nil
}

func (c Concepts) index(name string) int {
	for i, r := range c.Roles {
		if r.Name == name {
			return i
		}
	}
	return -1
}

// Confirmed is the role a person confirmed by its name, if any.
func (c Concepts) Confirmed(name string) (Concept, bool) {
	if i := c.index(name); i >= 0 && !c.Roles[i].Draft && c.Roles[i].Owner != "" {
		return c.Roles[i], true
	}
	return Concept{}, false
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// owns reports whether a confirmed owner covers an implementation: its
// unit, or a file at or under the owner path.
func owns(owner, unit string, files []string) bool {
	owner = strings.TrimSuffix(owner, "/")
	if owner == "" {
		return false
	}
	if unit == owner || strings.TrimPrefix(unit, "table:") == strings.TrimPrefix(owner, "table:") && strings.HasPrefix(unit, "table:") {
		return true
	}
	for _, f := range files {
		if f == owner || strings.HasPrefix(f, owner+"/") {
			return true
		}
	}
	return false
}

// customRole is a confirmed registry role with its own match patterns.
type customRole struct {
	Name    string
	writers []string
	states  []string
	columns []string
	imports []string
	calls   []*regexp.Regexp
	tables  []*regexp.Regexp
}

// customRoles compiles the confirmed roles' patterns; a pattern that does
// not compile is an ErrConcepts.
func (c Concepts) customRoles() ([]customRole, error) {
	var out []customRole
	for _, r := range c.Roles {
		if r.Draft || len(r.Match.States)+len(r.Match.Columns)+len(r.Match.Imports)+len(r.Match.Writers)+len(r.Match.Calls)+len(r.Match.Tables) == 0 {
			continue
		}
		cr := customRole{Name: r.Name, writers: r.Match.Writers, states: r.Match.States, columns: r.Match.Columns, imports: r.Match.Imports}
		for _, set := range []struct {
			src []string
			dst *[]*regexp.Regexp
		}{{r.Match.Calls, &cr.calls}, {r.Match.Tables, &cr.tables}} {
			for _, p := range set.src {
				re, err := regexp.Compile(p)
				if err != nil {
					return nil, fmt.Errorf("%w: role %q: %v", ErrConcepts, r.Name, err)
				}
				*set.dst = append(*set.dst, re)
			}
		}
		out = append(out, cr)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out, nil
}

func (c customRole) matchImport(imp string) bool {
	return imp != "" && (hasPrefixAny(imp, c.imports) || jsPkg(imp, c.imports))
}

func (c customRole) matchLine(l string) bool {
	for _, re := range c.calls {
		if re.MatchString(l) {
			return true
		}
	}
	return false
}

func (c customRole) matchTable(name string) bool {
	for _, re := range c.tables {
		if re.MatchString(name) {
			return true
		}
	}
	return false
}

// rolesDigest names the custom patterns an index was built with.
func rolesDigest(roles []customRole) string {
	var parts []string
	for _, r := range roles {
		parts = append(parts, r.Name, strings.Join(r.imports, ","), strings.Join(r.writers, ","),
			strings.Join(r.states, ","), strings.Join(r.columns, ","))
		for _, re := range append(append([]*regexp.Regexp(nil), r.calls...), r.tables...) {
			parts = append(parts, re.String())
		}
	}
	return digest(parts...)
}

// unitPath is a display path for a unit's owner suggestion.
func unitPath(unit, file string) string {
	switch {
	case strings.HasPrefix(unit, "table:"):
		return unit
	case strings.HasPrefix(unit, "pkg:"):
		return strings.TrimPrefix(unit, "pkg:")
	}
	return file
}
