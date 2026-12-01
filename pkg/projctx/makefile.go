package projctx

import (
	"maps"
	"path"
	"regexp"
	"slices"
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
			val := strings.TrimSpace(a[2])
			if old, ok := m.vars[a[1]]; ok && strings.Contains(line, "+=") {
				val = strings.TrimSpace(old + " " + val)
			}
			m.vars[a[1]] = val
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

// targetOf is the target whose recipe holds line, with its prerequisites
// and recipe.
func (m *Makefile) targetOf(line int) (string, makeTarget, bool) {
	for _, name := range slices.Sorted(maps.Keys(m.targets)) {
		for _, l := range m.targets[name].recipe {
			if l.line == line {
				return name, m.targets[name], true
			}
		}
	}
	return "", makeTarget{}, false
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

// makeCall is one make invocation on a shell line: the directory it runs
// in (-C, relative to the caller's) and its targets. A call that names
// another makefile (-f) is not followed.
type makeCall struct {
	dir     string
	targets []string
}

// makeValueFlags take the next word as their value when given alone.
var makeValueFlags = map[string]bool{"-C": true, "-f": true, "-I": true, "-o": true, "-W": true,
	"--directory": true, "--file": true, "--makefile": true, "--include-dir": true}

// makeCalls finds the make invocations on a shell line.
func makeCalls(text string) []makeCall {
	text = strings.NewReplacer("$(MAKE)", "make", "${MAKE}", "make").Replace(text)
	words := shellWords(text)
	var out []makeCall
	for i := 0; i < len(words); i++ {
		if words[i] != "make" && words[i] != "gmake" {
			continue
		}
		c, other := makeCall{dir: "."}, false
		for i++; i < len(words) && !isOperator(words[i]); i++ {
			w := words[i]
			switch {
			case makeValueFlags[w] && i+1 < len(words):
				i++
				other = other || w == "-f" || w == "--file" || w == "--makefile"
				if w == "-C" || w == "--directory" {
					c.dir = path.Join(c.dir, words[i])
				}
			case strings.HasPrefix(w, "-C") && len(w) > 2:
				c.dir = path.Join(c.dir, w[2:])
			case strings.HasPrefix(w, "--directory="):
				c.dir = path.Join(c.dir, strings.TrimPrefix(w, "--directory="))
			case strings.HasPrefix(w, "-f"), strings.HasPrefix(w, "--file="), strings.HasPrefix(w, "--makefile="):
				other = true
			case strings.HasPrefix(w, "-"), strings.Contains(w, "="):
			default:
				c.targets = append(c.targets, w)
			}
		}
		if !other {
			out = append(out, c)
		}
	}
	return out
}

// makeTargets are the targets a recipe line runs in the same Makefile.
func makeTargets(text string) []string {
	var out []string
	for _, c := range makeCalls(text) {
		if c.dir == "." {
			out = append(out, c.targets...)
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
	Gating   bool
}

// Evidence renders where the command is, and the workflow line that runs it.
func (c Command) Evidence() string {
	if c.Via == nil {
		return c.Loc.String()
	}
	return c.Loc.String() + " (run by " + c.Via.String() + ")"
}
