package debt

import (
	"regexp"
	"strings"
)

var (
	rustTestMod     = regexp.MustCompile(`#\[\s*cfg\s*\(\s*test\s*\)\s*\]\s*(?:#\[[^\]]*\]\s*)*(?:pub(?:\([^)]*\))?\s+)?mod\s+(\w+)\s*([;{])`)
	rustItem        = regexp.MustCompile(`(?:^|[^'\w])(?:(?:const\s+)?(?:unsafe\s+)?(fn)|(const|static))\s+(?:mut\s+)?([A-Za-z_]\w*)`)
	rustMappingBody = regexp.MustCompile(`\bmatch\b`)
	rustState       = regexp.MustCompile(`\b(?:Mutex|RwLock|RefCell|Cell)\s*<`)
	rustTestAttr    = regexp.MustCompile(`#\[(?:[\w:]+::)?test\b[^\]]*\]`)
	rustFn          = regexp.MustCompile(`\bfn\s+([A-Za-z_]\w*)`)
	rustAssert      = regexp.MustCompile(`\b(?:assert|assert_eq|assert_ne|debug_assert\w*|prop_assert\w*)!\s*\(`)
	rustLet         = regexp.MustCompile(`\blet\s+(?:mut\s+)?`)
	rustFor         = regexp.MustCompile(`\bfor\s+`)
)

var rustKeywords = map[string]bool{"let": true, "mut": true, "fn": true, "for": true, "in": true, "if": true, "else": true,
	"match": true, "return": true, "true": true, "false": true, "as": true, "ref": true, "move": true, "self": true,
	"Self": true, "super": true, "crate": true, "Some": true, "None": true, "Ok": true, "Err": true, "vec": true,
	"assert": true, "assert_eq": true, "assert_ne": true, "format": true, "while": true, "loop": true, "break": true,
	"continue": true, "where": true, "impl": true, "dyn": true, "async": true, "await": true, "unsafe": true}

// Record test functions even when #[cfg(test)] lives in the parent file.
// The module join selects just the inline and linked tests.
func circularRust(lines []string) *circFacts {
	t := newCircText(lines, "rs")
	out := &circFacts{Defs: map[string]circDef{}}
	depth := braceDepths(t.s)
	var mods [][2]int
	var raw string
	for _, m := range rustTestMod.FindAllStringSubmatchIndex(t.s, -1) {
		if depth[m[0]] != 0 {
			continue
		}
		if t.s[m[4]] == '{' {
			if end := t.match(m[4]); end > 0 {
				mods = append(mods, [2]int{m[0], end})
			}
		} else {
			if raw == "" {
				raw = strings.Join(lines, "\n")
			}
			mod := rustModule{Name: t.s[m[2]:m[3]]}
			if at := rustPath.FindStringIndex(t.s[m[0]:m[1]]); at != nil {
				v := strings.TrimSpace(raw[m[0]+at[1] : m[1]])
				if len(v) == 0 || v[0] != '"' {
					continue
				}
				mod.Path, _, _ = strings.Cut(v[1:], "\"")
			}
			out.RustTestMods = append(out.RustTestMods, mod)
		}
	}
	for _, m := range rustItem.FindAllStringSubmatchIndex(t.s, -1) {
		if depth[m[6]] != 0 {
			continue
		}
		name := t.s[m[6]:m[7]]
		if m[2] < 0 {
			out.Defs[name] = circDef{Coll: rustCollection(t, m[1])}
			continue
		}
		open := t.next(m[1], "{;")
		if open < 0 || t.s[open] != '{' {
			continue
		}
		if end := t.match(open); end > 0 {
			idents, _ := t.spanNames(open, end, rustKeywords)
			ret := t.s[m[1]:open]
			if arrow := strings.Index(ret, "->"); arrow >= 0 {
				ret = ret[arrow:]
			} else {
				ret = ""
			}
			table := emptyParams(t, m[1], open) && (strings.Contains(ret, "[") || rustCollType.MatchString(ret))
			mapping := rustMappingBody.MatchString(t.s[open:end]) && strings.Contains(t.s[open:end], "=>")
			out.Defs[name] = circDef{Func: true, NoArgs: table, RustMapping: mapping, Refs: idents}
		}
	}
	// Rust references are resolved within this product file. Keep only
	// names that can be a mapping or collection in the index.
	for name, d := range out.Defs {
		if !d.Func {
			continue
		}
		refs := map[string]bool{}
		for _, id := range d.Refs {
			if out.Defs[id].source() {
				refs[id] = true
			}
		}
		d.Refs = sortedKeys(refs)
		out.Defs[name] = d
	}
	for _, a := range rustTestAttr.FindAllStringIndex(t.s, -1) {
		if test, ok := rustTest(t, a[1]); ok {
			for _, mod := range mods {
				if mod[0] <= a[0] && a[0] < mod[1] {
					test.RustInline = true
					break
				}
			}
			out.Tests = append(out.Tests, test)
		}
	}
	out.RustHelpers = rustFixtureHelpers(t, out.Tests)
	return out
}

// rustTest reads the test function that follows an attribute.
func rustTest(t circText, from int) (circTest, bool) {
	m := rustFn.FindStringSubmatchIndex(t.s[from:])
	if m == nil {
		return circTest{}, false
	}
	open := t.next(from+m[1], "{;")
	if open < 0 || t.s[open] != '{' {
		return circTest{}, false
	}
	end := t.match(open)
	if end < 0 {
		return circTest{}, false
	}
	test := circTest{Name: t.s[from+m[2] : from+m[3]], Line: t.line(from + m[0]), End: t.line(end - 1)}
	taint := rustTaint(t, open, end)
	for _, a := range rustAssert.FindAllStringIndex(t.s[open:end], -1) {
		close := t.match(open + a[1] - 1)
		if close < 0 {
			continue
		}
		idents, calls := t.spanNames(open+a[1], close, rustKeywords)
		test.Asserts = append(test.Asserts, circAssert{Line: t.line(open + a[0]), Calls: calls, Idents: expandIdents(idents, taint)})
	}
	return test, true
}

// rustTaint maps each let binding to the names of its initializer and each
// for-loop pattern to the names of the collection it walks.
func rustTaint(t circText, open, end int) map[string][]string {
	taint := map[string][]string{}
	bind := func(patFrom, patTo, exprFrom, exprTo int) {
		pat, _ := t.spanNames(patFrom, patTo, rustKeywords)
		from, _ := t.spanNames(exprFrom, exprTo, rustKeywords)
		for _, p := range pat {
			taint[p] = append(taint[p], from...)
		}
	}
	body := t.s[open:end]
	for _, m := range rustLet.FindAllStringIndex(body, -1) {
		eq := t.next(open+m[1], "=;")
		if eq < 0 || t.s[eq] != '=' || strings.HasPrefix(t.s[eq:], "==") {
			continue
		}
		patEnd := eq
		if c := strings.IndexByte(t.s[open+m[1]:eq], ':'); c >= 0 && !strings.Contains(t.s[open+m[1]:eq], "::") {
			patEnd = open + m[1] + c // drop the type annotation
		}
		if semi := t.next(eq+1, ";"); semi > 0 {
			bind(open+m[1], patEnd, eq+1, semi)
		}
	}
	for _, m := range rustFor.FindAllStringIndex(body, -1) {
		in := strings.Index(t.s[open+m[1]:end], " in ")
		if in < 0 {
			continue
		}
		in += open + m[1]
		if brace := t.next(in+4, "{"); brace > 0 {
			bind(open+m[1], in, in+4, brace)
		}
	}
	return taint
}

// emptyParams reports a declaration whose first parameter list, between
// from and to, is empty.
func emptyParams(t circText, from, to int) bool {
	p := strings.IndexByte(t.s[from:to], '(')
	if p < 0 {
		return false
	}
	end := t.match(from + p)
	return end > 0 && strings.TrimSpace(t.s[from+p+1:end-1]) == ""
}

// rustCollection reports a const or static whose type or value is a slice,
// array, vector, map or set.
func rustCollection(t circText, from int) bool {
	end := t.next(from, ";")
	if end < 0 {
		return false
	}
	decl := t.s[from:end]
	typ, value, _ := strings.Cut(decl, "=")
	if rustState.MatchString(typ) {
		return false
	}
	value = strings.TrimSpace(value)
	return strings.Contains(typ, "[") || rustCollType.MatchString(typ) ||
		strings.HasPrefix(value, "[") || strings.HasPrefix(value, "&[") || strings.HasPrefix(value, "vec!")
}

var rustCollType = regexp.MustCompile(`\b(?:Vec|HashMap|BTreeMap|HashSet|BTreeSet|IndexMap|IndexSet|Map|Set)\b|phf::`)

// braceDepths is the {} nesting depth at each offset.
func braceDepths(s string) []int {
	d := make([]int, len(s)+1)
	depth := 0
	for i := 0; i < len(s); i++ {
		d[i] = depth
		switch s[i] {
		case '{':
			depth++
		case '}':
			if depth > 0 {
				depth--
			}
		}
	}
	d[len(s)] = depth
	return d
}
