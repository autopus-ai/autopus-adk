package projctx

import (
	"regexp"
	"strings"
)

// Makefile is the part of a root Makefile scan reads: each target's
// prerequisites and recipe lines, and simple variable assignments.
type Makefile struct {
	File    string
	targets map[string]makeTarget
	vars    map[string]string
}

type makeTarget struct {
	prereqs []string
	recipe  []numberedLine
}

var (
	makeRule   = regexp.MustCompile(`^([A-Za-z0-9_.%/\- ]+?)\s*::?\s*([^=].*)?$`)
	makeAssign = regexp.MustCompile(`^(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*(?:[:?+]?=)\s*(.*)$`)
	makeVarRef = regexp.MustCompile(`\$[({]([A-Za-z_][A-Za-z0-9_]*)[)}]`)
	makeCall   = regexp.MustCompile(`(?:^|[;&|]\s*|\s)(?:make|\$\(MAKE\)|\$\{MAKE\})((?:\s+-[A-Za-z]+(?:\s+\S+)?)*)((?:\s+[A-Za-z0-9_.\-/]+)+)`)
)

// parseMakefile reads Makefile text; recipe lines keep their line numbers.
func parseMakefile(file, text string) *Makefile {
	m := &Makefile{File: file, targets: map[string]makeTarget{}, vars: map[string]string{}}
	var current []string
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		raw, num := lines[i], i+1
		for strings.HasSuffix(raw, "\\") && i+1 < len(lines) {
			i++
			raw = strings.TrimSuffix(raw, "\\") + " " + strings.TrimSpace(lines[i])
		}
		if strings.HasPrefix(raw, "\t") {
			text := strings.TrimLeft(strings.TrimSpace(raw), "@-+")
			for _, t := range current {
				tg := m.targets[t]
				tg.recipe = append(tg.recipe, numberedLine{num, strings.TrimSpace(text)})
				m.targets[t] = tg
			}
			continue
		}
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if a := makeAssign.FindStringSubmatch(line); a != nil && isAssign(line) {
			m.vars[a[1]] = strings.TrimSpace(a[2])
			current = nil
			continue
		}
		if r := makeRule.FindStringSubmatch(line); r != nil {
			current = strings.Fields(r[1])
			prereqs := strings.Fields(strings.SplitN(r[2], ";", 2)[0])
			for _, t := range current {
				tg := m.targets[t]
				tg.prereqs = append(tg.prereqs, prereqs...)
				m.targets[t] = tg
			}
			continue
		}
		current = nil
	}
	return m
}

// isAssign tells a variable assignment (A = b, A := b) from a rule whose
// prerequisites happen to contain "=" (a target-specific variable).
func isAssign(line string) bool {
	eq := strings.Index(line, "=")
	colon := strings.Index(line, ":")
	return eq > 0 && (colon < 0 || colon > eq || strings.Trim(line[colon:eq], ":") == "")
}

// expand substitutes $(VAR) references a few levels deep.
func (m *Makefile) expand(s string) string {
	for range 4 {
		next := makeVarRef.ReplaceAllStringFunc(s, func(ref string) string {
			name := makeVarRef.FindStringSubmatch(ref)[1]
			if v, ok := m.vars[name]; ok {
				return v
			}
			return ref
		})
		if next == s {
			break
		}
		s = next
	}
	return s
}

// targetLines are the recipe lines a target runs, its prerequisites' and
// the targets its recipe calls with make included, in order.
func (m *Makefile) targetLines(target string, seen map[string]bool) []numberedLine {
	if m == nil || seen[target] || len(seen) > 64 {
		return nil
	}
	seen[target] = true
	tg, ok := m.targets[target]
	if !ok {
		return nil
	}
	var out []numberedLine
	for _, p := range tg.prereqs {
		out = append(out, m.targetLines(p, seen)...)
	}
	for _, l := range tg.recipe {
		text := m.expand(l.text)
		out = append(out, numberedLine{l.line, text})
		for _, called := range makeTargets(text) {
			out = append(out, m.targetLines(called, seen)...)
		}
	}
	return out
}

// makeTargets names the root Makefile targets a shell line runs with make;
// a call into another directory (-C, -f) is not the root Makefile's.
func makeTargets(text string) []string {
	var out []string
	for _, c := range makeCall.FindAllStringSubmatch(text, -1) {
		if strings.Contains(c[1], "-C") || strings.Contains(c[1], "-f") {
			continue
		}
		for _, t := range strings.Fields(c[2]) {
			if !strings.Contains(t, "=") {
				out = append(out, t)
			}
		}
	}
	return out
}

// Command is one shell line CI runs: a workflow line, or a Makefile recipe
// line that a workflow line reaches through make (Via names that line).
type Command struct {
	Loc      Loc
	Via      *Loc
	Job      string
	Text     string
	Optional bool
}

// Evidence renders where the command is, and the workflow line that runs it.
func (c Command) Evidence() string {
	if c.Via == nil {
		return c.Loc.String()
	}
	return c.Loc.String() + " (run by " + c.Via.String() + ")"
}

// calls are the recipe lines a shell line reaches through make.
func (m *Makefile) calls(text string) (string, []numberedLine) {
	if m == nil {
		return "", nil
	}
	var out []numberedLine
	seen := map[string]bool{}
	for _, target := range makeTargets(text) {
		out = append(out, m.targetLines(target, seen)...)
	}
	return m.File, out
}
