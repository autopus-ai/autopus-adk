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
	}
	var decls []decl
	count := map[string]int{}
	for _, f := range files {
		goFile, js := path.Ext(f.path) == ".go", isJS(f.path)
		if !goFile && !js {
			continue
		}
		if f.product && !(js && frameworkFile(f.path)) && !testSupport(f.path) {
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
					decls = append(decls, decl{f.path, m[1], i + 1, js})
				}
			}
		}
		if f.test {
			continue
		}
		in := false
		for _, l := range f.lines {
			identifiers(l, &in, func(id string) { count[id]++ })
		}
	}
	declared := map[string]int{}
	for _, d := range decls {
		declared[d.name]++
	}
	var out []Item
	for _, d := range decls {
		if count[d.name] > declared[d.name] {
			continue
		}
		out = append(out, orphanItem(OrphanCode, d.file, d.line, d.name, d.name+": no product code refers to it"))
	}
	return out
}

// testSupport is a non-test file only tests use: a test-helper package
// (testutil, a Go xxxtest package), end-to-end helpers, fixtures.
func testSupport(f string) bool {
	for _, seg := range strings.Split(path.Dir(f), "/") {
		switch {
		case seg == "e2e" || seg == "testutil" || seg == "testutils" || seg == "testing" || seg == "testdata" || seg == "fixtures",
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
	writeBefore = regexp.MustCompile(`(?i)\b(INSERT\s+INTO|UPDATE|DELETE\s+FROM|MERGE\s+INTO|COPY|TRUNCATE(\s+TABLE)?)\s+(ONLY\s+)?$`)
	readBefore  = regexp.MustCompile(`(?i)\b(FROM|JOIN|USING)\s+(ONLY\s+|LATERAL\s+)?$`)
)

// unusedTables are the tables the migrations leave that no other product
// code or SQL names: not read, not written. A table whose every mention is
// a write is never read; one only read is never written. A mention that is
// neither (an ORM model naming it, a name built at run time) makes the
// table used.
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
	type use struct{ read, write, other int }
	uses := map[string]*use{}
	for n := range live {
		if !partitionOf(n, live) {
			uses[n] = &use{}
		}
	}
	for _, f := range files {
		if !f.product || migrationFile(f.path) {
			continue
		}
		prev := ""
		for _, l := range f.lines {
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
				u := uses[lower[i:j]]
				if u == nil || (i > 0 && lower[i-1] == '.' && !strings.HasSuffix(lower[:i], "public.")) {
					i = j
					continue
				}
				before := strings.TrimRight(strings.TrimSuffix(strings.TrimRight(lower[:i], `"`), "public."), " \t\"`")
				if strings.TrimSpace(before) == "" {
					before = prev
				}
				switch {
				case writeBefore.MatchString(before + " "):
					u.write++
				case readBefore.MatchString(before + " "):
					u.read++
				default:
					u.other++
				}
				i = j
			}
			prev = lower
		}
	}
	var out []Item
	for n, u := range uses {
		t := live[n]
		switch {
		case u.read+u.write+u.other == 0:
			out = append(out, orphanItem(OrphanTable, t.File, t.Line, n, n+": nothing reads or writes it"))
		case u.other == 0 && u.read == 0:
			out = append(out, orphanItem(OrphanTable, t.File, t.Line, n, n+": written, never read"))
		case u.other == 0 && u.write == 0:
			out = append(out, orphanItem(OrphanTable, t.File, t.Line, n, n+": read, never written"))
		}
	}
	return out
}

func isWordByte(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' }
