package debt

import (
	"path"
	"regexp"
	"strings"
)

var (
	goFuncDecl = regexp.MustCompile(`^func\s+([A-Za-z_]\w*)\s*[\[(]`)
	goTypeDecl = regexp.MustCompile(`^type\s+([A-Za-z_]\w*)\s`)
	jsDecl     = regexp.MustCompile(`^export\s+(?:default\s+)?(?:async\s+)?(?:function\*?|const|let|class|abstract\s+class)\s+([A-Za-z_$][\w$]*)`)
)

// entryNames are functions a runtime or framework calls by name: the
// process entry points and the Next.js route and page exports.
var entryNames = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields("main init handler middleware metadata generateMetadata generateStaticParams " +
		"revalidate dynamic runtime config default viewport " + strings.Join(routeVerbs, " ")) {
		m[n] = true
	}
	return m
}()

// routeVerbs are the HTTP verbs a Next.js route file exports as handlers.
var routeVerbs = strings.Fields("GET POST PUT PATCH DELETE HEAD OPTIONS")

// frameworkFile is a file a framework loads by its path (a Next.js page,
// layout or route; a config file): its exports are not called by code.
func frameworkFile(f string) bool {
	base := strings.TrimSuffix(path.Base(f), path.Ext(f))
	switch base {
	case "page", "layout", "route", "loading", "error", "not-found", "template", "default", "middleware", "instrumentation", "global-error":
		return true
	}
	return strings.Contains(base, ".config") || strings.HasPrefix(f, "pages/") || strings.Contains(f, "/pages/")
}

// uncalledCode are the top-level functions and types of product code that
// no other non-test code names: compared by name across the whole tree,
// so a name another package also uses counts as called (conservative;
// methods are left out, since an interface may call them).
func uncalledCode(files []srcFile) []Item {
	type decl struct {
		file, name string
		line       int
		js         bool
		// support marks a declaration in a test-support file: it counts as a
		// declaration (so a mock mirroring a product name does not make the
		// product one look called) but is never reported itself.
		support bool
	}
	var decls []decl
	count := map[string]int{}
	for _, f := range files {
		goFile, js := path.Ext(f.path) == ".go", isJS(f.path)
		if !goFile && !js {
			continue
		}
		if f.product && !(js && frameworkFile(f.path)) {
			support := testSupport(f.path)
			for i, l := range f.lines {
				var m []string
				switch {
				case goFile:
					if m = goFuncDecl.FindStringSubmatch(l); m == nil {
						m = goTypeDecl.FindStringSubmatch(l)
					}
				case js:
					m = jsDecl.FindStringSubmatch(l)
				}
				exported := i > 0 && (strings.HasPrefix(f.lines[i-1], "//export ") || strings.HasPrefix(f.lines[i-1], "//go:"))
				if m != nil && !entryNames[m[1]] && !testName(m[1]) && !exported {
					decls = append(decls, decl{f.path, m[1], i + 1, js, support})
				}
			}
		}
		if f.test {
			continue
		}
		st := scanState{tmpl: js}
		for _, l := range f.lines {
			identifiers(l, &st, func(id string) { count[id]++ })
		}
	}
	declared := map[string]int{}
	for _, d := range decls {
		declared[d.name]++
	}
	var out []Item
	for _, d := range decls {
		if d.support || count[d.name] > declared[d.name] {
			continue
		}
		out = append(out, orphanItem(OrphanCode, d.file, d.line, d.name, d.name+": no product code refers to it"))
	}
	return out
}

// testSupport is a non-test file only tests use: a test-helper package
// (testutil, a Go xxxtest package), end-to-end helpers, fixtures and mocks,
// as a directory (fixtures, __fixtures__, __mocks__) or as a file named for
// one (card.fixture.tsx, size.fixtures.mjs, runtime-fixture.mjs).
func testSupport(f string) bool {
	if fixtureFile(path.Base(f)) {
		return true
	}
	for _, seg := range strings.Split(path.Dir(f), "/") {
		switch {
		case seg == "e2e" || seg == "testutil" || seg == "testutils" || seg == "testing" || seg == "testdata" ||
			seg == "fixtures" || seg == "__fixtures__" || seg == "__mocks__",
			strings.HasSuffix(seg, "test") || strings.HasSuffix(seg, "tests") || strings.HasPrefix(seg, "e2e-"):
			return true
		}
	}
	return false
}

func testName(n string) bool {
	for _, p := range []string{"Test", "Benchmark", "Example", "Fuzz"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

// migrationFile is a file that defines the schema: its own INSERTs and
// SELECTs are seeds and backfills, not the product using a table.
func migrationFile(f string) bool {
	for _, seg := range strings.Split(path.Dir(f), "/") {
		if strings.Contains(seg, "migration") || seg == "migrate" || seg == "schema" {
			return true
		}
	}
	return false
}

var (
	writeBefore = regexp.MustCompile(`(?i)\b(INSERT\s+INTO|UPDATE|MERGE\s+INTO|COPY)\s+(ONLY\s+)?$`)
)

// unusedTables are the tables the migrations leave that nothing uses: no
// product code or SQL outside the migrations names them (a read, a write,
// an ORM call, a name built at run time all count), no Go or TypeScript
// type maps to them by name (ApprovalRequest is approval_requests), and no
// migration seeds them. A mention in a comment is not a use.
func unusedTables(files []srcFile) []Item {
	entries := map[string]*fileEntry{}
	var paths []string
	for _, f := range files {
		if !f.product {
			continue
		}
		ops, enums := sqlOps(strings.Join(f.lines, "\n"))
		if len(ops) > 0 || len(enums) > 0 {
			entries[f.path] = &fileEntry{Tables: ops, Enums: enums}
			paths = append(paths, f.path)
		}
	}
	live, _ := liveTables(paths, entries)
	used := map[string]bool{}
	byName := map[string]string{} // any name a table had, to its current name
	for n, t := range live {
		if !partitionOf(n, live) {
			byName[n], byName[t.Origin] = n, n
		}
	}
	for _, f := range files {
		if !f.product {
			continue
		}
		migration := migrationFile(f.path)
		opens := openers(f.path)
		prev := ""
		for _, raw := range f.lines {
			l := codePart(raw, opens)
			if !migration {
				if m := typeDecl.FindStringSubmatch(l); m != nil {
					if n, ok := byName[typeTable(m[1])]; ok {
						used[n] = true
					}
				}
			}
			lower := strings.ToLower(l)
			for i := 0; i < len(lower); {
				j := i
				for j < len(lower) && isWordByte(lower[j]) {
					j++
				}
				if j == i {
					i++
					continue
				}
				n, ok := byName[lower[i:j]]
				if ok && !migration {
					used[n] = true
				} else if ok {
					before := strings.TrimRight(strings.TrimSuffix(strings.TrimRight(lower[:i], "\"` \t"), "public."), " \t")
					if strings.TrimSpace(before) == "" {
						before = prev
					}
					used[n] = used[n] || writeBefore.MatchString(before+" ") // a seed
				}
				i = j
			}
			if strings.TrimSpace(lower) != "" {
				prev = lower
			}
		}
	}
	var out []Item
	for n := range byName {
		if n != byName[n] || used[n] {
			continue
		}
		t := live[n]
		out = append(out, orphanItem(OrphanTable, t.AtFile, t.AtLine, n, n+": nothing reads or writes it"))
	}
	return out
}

// typeDecl is a Go or TypeScript record type's declaration.
var typeDecl = regexp.MustCompile(`^\s*(?:export\s+)?(?:type|interface|class)\s+([A-Z]\w*)\b`)

// codePart is a line without its trailing comment.
func codePart(line string, opens []string) string {
	t := strings.TrimSpace(line)
	for _, op := range opens {
		if op == "*" {
			if t == "*" || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "*/") {
				return "" // a block comment's continuation
			}
			continue
		}
		if strings.HasPrefix(t, op) {
			return ""
		}
		for from := 0; ; {
			k := strings.Index(line[from:], op)
			if k < 0 {
				break
			}
			k += from
			if !inString(line[:k]) && !(op == "//" && k > 0 && line[k-1] == ':') {
				line = line[:k]
				break
			}
			from = k + len(op)
		}
	}
	return line
}

func isWordByte(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' }

// fixtureFile is a file named for test support: a dotted part of its name
// (extension aside, _ read as -) is, or ends in -word for, fixture(s),
// test-helper(s) or test-support: card.fixture.tsx, runtime-fixture.mjs,
// x.test-helpers.mjs, setup-test-support.mjs, db_test_helpers.go. A name
// that merely contains the letters (fixtureless.ts) is product code.
func fixtureFile(base string) bool {
	parts := strings.Split(strings.ReplaceAll(strings.ToLower(base), "_", "-"), ".")
	if len(parts) > 1 {
		parts = parts[:len(parts)-1]
	}
	for _, p := range parts {
		for _, w := range fixtureWords {
			if p == w || strings.HasSuffix(p, "-"+w) {
				return true
			}
		}
	}
	return false
}

var fixtureWords = []string{"fixture", "fixtures", "test-helper", "test-helpers", "test-support"}
