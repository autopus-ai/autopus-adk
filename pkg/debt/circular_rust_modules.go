package debt

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
)

type rustModule struct{ Name, Path string }

var rustPath = regexp.MustCompile(`#\[\s*path\s*=`)

// Resolve only against files already scanned. Changing a module declaration
// changes the join without requiring a rescan of the test file.
func rustTestParents(files []string, entries map[string]*fileEntry) map[string]string {
	parents := map[string]string{}
	for _, file := range files {
		c := entries[file].Circ
		if c == nil {
			continue
		}
		for _, m := range c.RustTestMods {
			dir := path.Dir(file)
			if m.Path != "" {
				if !path.IsAbs(m.Path) {
					parents[path.Join(dir, m.Path)] = file
				}
				continue
			}
			switch path.Base(file) {
			case "lib.rs", "main.rs", "mod.rs":
			default:
				dir = strings.TrimSuffix(file, ".rs")
			}
			for _, suffix := range []string{".rs", "/mod.rs"} {
				child := path.Join(dir, m.Name+suffix)
				if entries[child] != nil {
					parents[child] = file
					break
				}
			}
		}
	}
	return parents
}

func rustItems(file string, c *circFacts, parent string, entries map[string]*fileEntry) []Item {
	tests := c.Tests
	var out []Item
	if parent == "" {
		parent = file
		tests = nil
		for _, test := range c.Tests {
			if test.RustInline {
				tests = append(tests, test)
			}
		}
	} else {
		out = rustFixtureItems(file, parent, c.RustHelpers, entries)
	}
	if len(tests) == 0 {
		return out
	}
	s := circScope{defs: qualify(parent, entries[parent].Circ.Defs), resolve: func(n string) (string, bool) { return parent + "\x00" + n, true }}
	return append(out, circTestItems(file, tests, s)...)
}

// A fixture builder in a split test module may stamp a contract into an
// observation before it ever reaches an assertion. Keep only direct imports
// from the parent module's siblings and calls initializing a local.
type rustHelper struct {
	Name, Module, Source string
	Line                 int
}

var (
	rustSiblingImport = regexp.MustCompile(`\buse\s+super::super::(\w+)::(\w+)\s*;`)
	rustFixtureCall   = regexp.MustCompile(`\blet\s+(?:\([^;=]*\)|\w+)\s*=\s*(\w+)\s*\(`)
)

func rustFixtureHelpers(t circText, tests []circTest) []rustHelper {
	if len(tests) == 0 {
		return nil
	}
	imports := map[string]string{}
	for _, m := range rustSiblingImport.FindAllStringSubmatch(t.s, -1) {
		imports[m[2]] = m[1]
	}
	if len(imports) == 0 {
		return nil
	}
	var helpers []rustHelper
	funcs := rustFn.FindAllStringSubmatchIndex(t.s, -1)
	for _, m := range rustFixtureCall.FindAllStringSubmatchIndex(t.s, -1) {
		name := t.s[m[2]:m[3]]
		module := imports[name]
		if module == "" {
			continue
		}
		i := sort.Search(len(funcs), func(i int) bool { return funcs[i][0] > m[0] })
		if i == 0 {
			continue
		}
		fn := funcs[i-1]
		helper := t.s[fn[2]:fn[3]]
		if slices.ContainsFunc(tests, func(test circTest) bool { return test.Name == helper }) {
			continue
		}
		helpers = append(helpers, rustHelper{Name: helper, Module: module, Source: name, Line: t.line(m[0])})
	}
	return helpers
}

// A match-based mapping used by both the fixture and a product judgment
// warrants review. The heuristic cannot prove that the latter receives it.
func rustFixtureItems(file, parent string, helpers []rustHelper, entries map[string]*fileEntry) []Item {
	var out []Item
	for _, h := range helpers {
		sibling := path.Join(path.Dir(parent), h.Module+".rs")
		entry := entries[sibling]
		if entry == nil || entry.Circ == nil || !entry.Circ.Defs[h.Source].RustMapping {
			continue
		}
		consumer := ""
		for n, d := range entry.Circ.Defs {
			if n != h.Source && d.Func && slices.Contains(d.Refs, h.Source) && (consumer == "" || consumer > n) {
				consumer = n
			}
		}
		if consumer == "" {
			continue
		}
		out = append(out, Item{Kind: KindCircular, Key: string(KindCircular) + "\x00" + file + "\x00" + h.Name + "." + h.Source,
			File: file, Line: h.Line, Lines: 1, Ends: []int{h.Line},
			Text: fmt.Sprintf("fixture %s calls %s, a mapping also used by %s in %s. Check that the test independently pins that mapping", h.Name, h.Source, consumer, sibling)})
	}
	return out
}
