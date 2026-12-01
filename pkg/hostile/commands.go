package hostile

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Declared is a command the project lists for the scenarios.
type Declared struct {
	Name  string
	Args  []string
	Paths []string
}

// Command is one touched command and the argument lists it runs with.
type Command struct {
	Path []string   `json:"path"` // below the binary, e.g. ["verify", "stop"]
	Runs [][]string `json:"runs"`
	// Why says what made it touched.
	Why      string `json:"why"`
	distance int
}

// Name is the command path as typed.
func (c Command) Name() string { return strings.Join(c.Path, " ") }

// safeFlags are read-only flags a command declaring them is also run with.
var safeFlags = []string{"dry-run", "no-record"}

// touchedCommands finds the cobra commands whose construction or any
// function they reach has a changed line, plus the declared commands whose
// paths match a changed file. It also returns the dir of the package that
// builds the root command.
func touchedCommands(g *graph, added verifygate.Added, changed []string, declared []Declared) ([]Command, string) {
	touched := g.touchedFuncs(added)
	parents := map[string][]string{}
	rootDir, rootKids := "", 0
	for key, f := range g.funcs {
		for _, c := range f.children {
			parents[c] = append(parents[c], key)
		}
	}
	byName := map[string]*Command{}
	for _, key := range slices.Sorted(maps.Keys(g.funcs)) {
		f := g.funcs[key]
		if f.use == "" {
			continue
		}
		p, ok := commandPath(g, parents, key, 0)
		if !ok {
			continue
		}
		if len(p) == 0 {
			if len(f.children) > rootKids {
				rootDir, rootKids = f.dir, len(f.children) // the root that adds the most commands
			}
			continue // a root itself: its --help is not a changed command
		}
		d := g.reach(key, touched)
		if d < 0 {
			continue
		}
		c := &Command{Path: p, Runs: [][]string{{"--help"}}, Why: fmt.Sprintf("changed code %d call(s) away", d), distance: d}
		for _, flag := range safeFlags {
			if slices.Contains(f.flags, flag) {
				c.Runs = append(c.Runs, []string{"--" + flag})
			}
		}
		byName[c.Name()] = c
	}
	for _, d := range declared {
		c := byName[d.Name]
		if c == nil && matchAny(d.Paths, changed) {
			c = &Command{Path: strings.Fields(d.Name), Runs: [][]string{{"--help"}}, Why: "declared paths match a changed file"}
			byName[d.Name] = c
		}
		if c != nil && len(d.Args) > 0 {
			c.Runs = [][]string{d.Args}
		}
	}
	var out []Command
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		out = append(out, *byName[name])
	}
	// Nearest first, so a cap keeps the commands the change edited directly.
	slices.SortStableFunc(out, func(a, b Command) int { return a.distance - b.distance })
	return out, rootDir
}

// commandPath is the Use chain from the root command down to key, without
// the root's own name (the binary). ok is false for a constructor no root
// reaches through AddCommand within a sane depth.
func commandPath(g *graph, parents map[string][]string, key string, depth int) ([]string, bool) {
	if depth > 8 {
		return nil, false
	}
	ps := parents[key]
	if len(ps) == 0 {
		return []string{}, true // a root
	}
	slices.Sort(ps)
	for _, p := range ps {
		if g.funcs[p] == nil || g.funcs[p].use == "" {
			continue
		}
		if up, ok := commandPath(g, parents, p, depth+1); ok {
			return append(up, g.funcs[key].use), true
		}
	}
	return nil, false
}

// matchAny reports whether a changed file matches one of the globs; a
// glob ending in /** matches everything below its directory.
func matchAny(globs, files []string) bool {
	for _, gl := range globs {
		for _, f := range files {
			if dir, ok := strings.CutSuffix(gl, "/**"); ok && strings.HasPrefix(f, dir+"/") {
				return true
			}
			if ok, _ := path.Match(gl, f); ok {
				return true
			}
		}
	}
	return false
}
