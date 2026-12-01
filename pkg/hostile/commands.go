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
	parents := g.parents()
	rootDir, rootKids := "", 0
	byName := map[string]*Command{}
	for _, key := range slices.Sorted(maps.Keys(g.funcs)) {
		f := g.funcs[key]
		if f.use == "" {
			continue
		}
		paths := commandPaths(g, parents, key, 0)
		if slices.ContainsFunc(paths, func(p []string) bool { return len(p) == 0 }) {
			if len(f.children) > rootKids {
				rootDir, rootKids = f.dir, len(f.children) // the root that adds the most commands
			}
			continue // a root itself: its --help is not a changed command
		}
		d := -1
		if len(paths) > 0 {
			d = g.reach(key, touched)
		}
		for _, p := range paths {
			if d < 0 {
				break
			}
			c := &Command{Path: p, Runs: [][]string{{"--help"}}, Why: fmt.Sprintf("changed code %d call(s) away", d), distance: d}
			for _, flag := range safeFlags {
				if slices.Contains(f.flags, flag) {
					c.Runs = append(c.Runs, []string{"--" + flag})
				}
			}
			byName[c.Name()] = c
		}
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

// commandPaths are the Use chains from each root command down to key,
// without the root's own name (the binary): a constructor two parents add
// is two commands. A root yields one empty path; a constructor no root
// reaches through AddCommand within a sane depth yields none.
func commandPaths(g *graph, parents map[string][]string, key string, depth int) [][]string {
	if depth > 8 {
		return nil
	}
	ps := parents[key]
	if len(ps) == 0 {
		return [][]string{{}}
	}
	slices.Sort(ps)
	var out [][]string
	for _, p := range slices.Compact(ps) {
		if g.funcs[p] == nil || g.funcs[p].use == "" {
			continue
		}
		for _, up := range commandPaths(g, parents, p, depth+1) {
			out = append(out, append(slices.Clone(up), g.funcs[key].use))
		}
	}
	return out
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

// CommandPaths lists every command path the cobra CLI in the module under
// root builds, as the scenario set finds them; a CLI's own test can compare
// it with its real command tree.
func CommandPaths(root string) []string { return commandList(load(root)) }

func commandList(g *graph) []string {
	parents := g.parents()
	var out []string
	for key, f := range g.funcs {
		if f.use == "" {
			continue
		}
		for _, p := range commandPaths(g, parents, key, 0) {
			if name := strings.Join(p, " "); name != "" && !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	slices.Sort(out)
	return out
}

// parents maps each constructor to the commands that add it.
func (g *graph) parents() map[string][]string {
	parents := map[string][]string{}
	for key, f := range g.funcs {
		for _, c := range f.children {
			parents[c] = append(parents[c], key)
		}
	}
	return parents
}
