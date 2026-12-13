package debt

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// KindCircular is a test whose assertion feeds the code under test, or
// compares it with, a value taken from the very constant or function that
// code reads. When that constant is wrong both sides move together and the
// test still passes (#483: a rejection-code mapping tested with inputs from
// its own list, a readiness judgment tested with a fixture built by the
// contract function it calls). It is reported, never blocking: the
// heuristic's false-positive rate is not measured yet.
const KindCircular Kind = "circular-test"

// circDef is a product definition: a function with the identifiers its body
// uses, or a constant or variable (Func false) that holds a collection (a
// list, map or set) or a single value. A single value (an enum constant, an
// error) is what a mapping returns, not a table it reads, so it is never a
// source.
type circDef struct {
	Func        bool
	RustMapping bool
	NoArgs      bool // a function without parameters that returns a collection: fixed data (a contract, a table)
	Coll        bool
	Refs        []string
}

// source reports a definition whose value a test can take its expectation
// from: a collection, a function returning fixed data, or a Rust mapping
// implemented with match. Including arbitrary helpers (path builders,
// hashes) would flag tests that simply reuse product machinery.
func (d circDef) source() bool { return d.Coll || d.Func && (d.NoArgs || d.RustMapping) }

// circAssert is one assertion of a test: the functions it calls and every
// identifier it uses, with the locals expanded to what they were made of.
type circAssert struct {
	Line   int
	Calls  []string
	Idents []string
}

type circTest struct {
	Name       string
	Line, End  int
	Asserts    []circAssert
	RustInline bool
}

// circFacts is what one file says: its product definitions (a Rust file
// holds its inline tests too), its tests, and for a TypeScript test the
// modules its names come from (local name -> "<module path>\x00<name>",
// the path joined but not yet resolved to a file).
type circFacts struct {
	Defs         map[string]circDef
	Tests        []circTest
	Imports      map[string]string
	RustTestMods []rustModule
	RustHelpers  []rustHelper
}

// circScope resolves a test's names to product definitions.
type circScope struct {
	defs    map[string]circDef // qualified "<scope>\x00<name>"
	resolve func(name string) (string, bool)
}

// circHit judges one assertion: a product function it calls, directly or
// through a local made from its result, whose body reads another product
// name the assertion also uses.
func (s circScope) circHit(a circAssert) (fn, src string, ok bool) {
	for _, c := range append(append([]string(nil), a.Calls...), a.Idents...) {
		q, found := s.resolve(c)
		d := s.defs[q]
		if !found || !d.Func {
			continue
		}
		refs := map[string]bool{}
		for _, r := range d.Refs {
			refs[r] = true
		}
		for _, id := range a.Idents {
			sq, found := s.resolve(id)
			if !found || sq == q || !refs[circName(sq)] {
				continue
			}
			if sd, isDef := s.defs[sq]; isDef && sd.source() && circScopeOf(sq) == circScopeOf(q) {
				return c, id, true
			}
		}
	}
	return "", "", false
}

func circName(q string) string    { _, n, _ := strings.Cut(q, "\x00"); return n }
func circScopeOf(q string) string { s, _, _ := strings.Cut(q, "\x00"); return s }

// circularItems joins the files' facts: a Go package's product files with
// its test files, Rust tests with their parent module, a TypeScript test with the
// modules it imports.
func circularItems(files []string, entries map[string]*fileEntry) []Item {
	known := map[string]bool{}
	rustParents := rustTestParents(files, entries)
	goDefs := map[string]map[string]circDef{}
	for _, f := range files {
		known[f] = true
		c := entries[f].Circ
		if c == nil || path.Ext(f) != ".go" || strings.HasSuffix(f, "_test.go") {
			continue
		}
		dir := path.Dir(f)
		if goDefs[dir] == nil {
			goDefs[dir] = map[string]circDef{}
		}
		for n, d := range c.Defs {
			goDefs[dir][dir+"\x00"+n] = d
		}
	}
	var out []Item
	for _, f := range files {
		c := entries[f].Circ
		if c == nil || len(c.Tests) == 0 && len(c.RustHelpers) == 0 {
			continue
		}
		var s circScope
		switch {
		case path.Ext(f) == ".go":
			dir := path.Dir(f)
			s = circScope{defs: goDefs[dir], resolve: func(n string) (string, bool) { return dir + "\x00" + n, true }}
		case path.Ext(f) == ".rs":
			out = append(out, rustItems(f, c, rustParents[f], entries)...)
			continue
		default:
			s = tsScope(c, known, entries)
		}
		out = append(out, circTestItems(f, c.Tests, s)...)
	}
	return out
}

func qualify(scope string, defs map[string]circDef) map[string]circDef {
	out := make(map[string]circDef, len(defs))
	for n, d := range defs {
		out[scope+"\x00"+n] = d
	}
	return out
}

// tsScope resolves a TypeScript test's imported names to the definitions of
// the module files they come from.
func tsScope(c *circFacts, known map[string]bool, entries map[string]*fileEntry) circScope {
	s := circScope{defs: map[string]circDef{}}
	local := map[string]string{}
	for name, from := range c.Imports {
		mod, orig, _ := strings.Cut(from, "\x00")
		file := resolveTSModule(mod, known)
		if file == "" || entries[file].Circ == nil {
			continue
		}
		local[name] = file + "\x00" + orig
		if d, ok := entries[file].Circ.Defs[orig]; ok {
			s.defs[local[name]] = d
		}
	}
	s.resolve = func(n string) (string, bool) { q, ok := local[n]; return q, ok }
	return s
}

// resolveTSModule finds the scanned file a relative import names.
func resolveTSModule(mod string, known map[string]bool) string {
	for _, ext := range []string{"", ".ts", ".tsx", ".mts", ".js", ".jsx", ".mjs", "/index.ts", "/index.tsx", "/index.js"} {
		if known[mod+ext] {
			return mod + ext
		}
	}
	return ""
}

func circTestItems(f string, tests []circTest, s circScope) []Item {
	var out []Item
	for _, t := range tests {
		for _, a := range t.Asserts {
			fn, src, ok := s.circHit(a)
			if !ok {
				continue
			}
			out = append(out, Item{Kind: KindCircular, Key: string(KindCircular) + "\x00" + f + "\x00" + t.Name,
				File: f, Line: a.Line, Lines: t.End - t.Line + 1, Ends: []int{t.End},
				Text: fmt.Sprintf("%s: checks %s with a value taken from %s, which %s itself reads, so the test may pass when %s is wrong; "+
					"write the expected value as an independent literal", t.Name, fn, src, fn, src)})
			break
		}
	}
	return out
}

// expandIdents replaces every local in ids with what it was made of (a
// loop variable with its collection), a few levels deep, and drops
// duplicates. A local is never itself a product name, even when it shadows
// one.
func expandIdents(ids []string, taint map[string][]string) []string {
	seen, out := map[string]bool{}, []string{}
	var walk func(n string, depth int)
	walk = func(n string, depth int) {
		if seen[n] || depth > 4 {
			return
		}
		seen[n] = true
		from, local := taint[n]
		if !local {
			out = append(out, n)
		}
		for _, m := range from {
			walk(m, depth+1)
		}
	}
	for _, id := range ids {
		walk(id, 0)
	}
	sort.Strings(out)
	return out
}

// circularProductFacts reads a product file's definitions (and a Rust
// file's inline tests).
func circularProductFacts(f string, data []byte, lines []string) *circFacts {
	switch {
	case path.Ext(f) == ".go":
		return circularGo(f, data)
	case path.Ext(f) == ".rs":
		return circularRust(lines)
	case writeLang(f) == "js":
		return circularTSModule(lines)
	}
	return nil
}
