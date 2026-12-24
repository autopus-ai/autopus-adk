package testgate

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	makeAssign  = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*(\?|:|::)?=\s*(.*)$`)
	makeRule    = regexp.MustCompile(`^([A-Za-z0-9_./ -]+):([^=].*)?$`)
	makeInclude = regexp.MustCompile(`(?m)^[ ]*(-|s)?include\s`)
	makeRef     = regexp.MustCompile(`\$[({]([A-Za-z_][A-Za-z0-9_]*)[)}]`)
)

// makeRun follows the recipes of the targets named, and their direct
// prerequisites, as far as plain variables resolve them.
func (w *walker) makeRun(args []string) {
	dir, file, given := w.dir, "", map[string]string{}
	var targets []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-n" || a == "--dry-run" || a == "--just-print":
			return
		case strings.HasPrefix(a, "-"):
			name, value, used := option(a, at(args, i+1), makeValued)
			if len(a) > 2 && a[1] != '-' && slices.Contains([]string{"-C", "-f", "-n"}, a[:2]) {
				name, value = a[:2], a[2:] // -Cdir, and -n in a cluster
			}
			if used {
				i++
			}
			switch name {
			case "-n":
				return
			case "-C", "--directory":
				dir = (&walker{env: w.env, dir: dir, ci: w.ci}).path(value)
			case "-f", "--file", "--makefile":
				file = value
			}
		case strings.Contains(a, "="):
			name, value, _ := strings.Cut(a, "=")
			value, ok := w.expand(value)
			if !ok {
				value = "$$" + unknownWord
			}
			given[strings.TrimRight(name, ":?+")] = value
		default:
			targets = append(targets, a)
		}
	}
	if dir == "" || len(targets) == 0 {
		return
	}
	text, ok := "", false
	names := []string{"GNUmakefile", "makefile", "Makefile"}
	if file != "" {
		names = []string{file}
	}
	for _, name := range names {
		if text, ok = readScript(filepath.Join(dir, name)); ok {
			break
		}
	}
	if !ok {
		return
	}
	recipes, needs := parseMakefile(text, given, w.lookup)
	seen := map[string]bool{}
	var follow func(string, int)
	follow = func(target string, depth int) {
		if seen[target] || depth > maxDepth {
			return
		}
		seen[target] = true
		for _, need := range needs[target] {
			follow(need, depth+1)
		}
		for _, line := range recipes[target] {
			// make runs every recipe line in a shell of its own.
			w.nested(func(in *walker) {
				in.dir = dir
				in.line(line)
			})
		}
	}
	for _, target := range targets {
		follow(target, 0)
	}
}

var makeValued = []string{"-C", "--directory", "-f", "--file", "--makefile", "-I", "--include-dir", "-o", "-W"}

// parseMakefile reads rules and plain variables. given are the command
// line's variables, which win over the file's; the environment only fills in
// what the file sets with ?= or not at all.
func parseMakefile(text string, given map[string]string, env func(string) (string, bool)) (recipes, needs map[string][]string) {
	recipes, needs = map[string][]string{}, map[string][]string{}
	vars, includes := map[string]string{"MAKE": "make"}, makeInclude.MatchString(text)
	var current []string
	resolve := func(s string) string {
		for range maxDepth {
			next := makeRef.ReplaceAllStringFunc(s, func(ref string) string {
				name := makeRef.FindStringSubmatch(ref)[1]
				if value, ok := given[name]; ok {
					return value
				}
				if value, ok := vars[name]; ok {
					return value
				}
				if value, ok := env(name); ok {
					return value
				}
				return ref
			})
			if next == s {
				break
			}
			s = next
		}
		// make reads an unset variable as empty, unless an included file may
		// set it. $$ is make's $.
		unset := ""
		if includes {
			unset = "${__MAKE_UNKNOWN}"
		}
		s = makeRef.ReplaceAllLiteralString(s, unset)
		return strings.ReplaceAll(s, "$$", "$")
	}
	text = strings.ReplaceAll(text, "\\\n", " ")
	for line := range strings.SplitSeq(text, "\n") {
		if recipe, ok := strings.CutPrefix(line, "\t"); ok {
			recipe = strings.TrimLeft(recipe, "@-+ ")
			for _, target := range current {
				recipes[target] = append(recipes[target], recipe)
			}
			continue
		}
		if m := makeAssign.FindStringSubmatch(line); m != nil {
			_, set := vars[m[1]]
			if _, inEnv := env(m[1]); m[2] != "?" || (!set && !inEnv) {
				vars[m[1]] = strings.TrimSpace(m[3])
			}
			continue
		}
		if m := makeRule.FindStringSubmatch(line); m != nil {
			current = strings.Fields(m[1])
			for _, target := range current {
				needs[target] = append(needs[target], strings.Fields(m[2])...)
			}
		} else if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			current = nil
		}
	}
	for _, lines := range recipes {
		for i := range lines {
			lines[i] = resolve(lines[i])
		}
	}
	return recipes, needs
}
