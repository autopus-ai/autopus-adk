package debt

import (
	"path"
	"regexp"
	"strings"
)

var (
	tsNamedImport = regexp.MustCompile(`(?s)import\s+(?:type\s+)?(?:\w+\s*,\s*)?\{([^}]*)\}\s*from\s*['"](\.{1,2}/[^'"]+)['"]`)
	circTSFunc    = regexp.MustCompile(`(?m)^(?:export\s+)?(?:default\s+)?(?:async\s+)?function\s*\*?\s*([A-Za-z_$][\w$]*)\s*[(<]`)
	tsConstDecl   = regexp.MustCompile(`(?m)^(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*(?::[^=]+)?=\s*`)
	tsArrowStart  = regexp.MustCompile(`^(?:async\s+)?(?:function\b|\([^)]*\)\s*(?::[^=]+)?=>|[A-Za-z_$][\w$]*\s*=>)`)
	tsTestCall    = regexp.MustCompile(`\b(?:it|test)\b(\.each)?\s*\(`)
	tsAssert      = regexp.MustCompile(`\b(?:expect|assert(?:\.\w+)?)\s*\(`)
	tsLocal       = regexp.MustCompile(`\b(?:const|let|var)\s+`)
	tsForOf       = regexp.MustCompile(`\bfor\s*\(\s*(?:const|let|var)\s+`)
	tsIterate     = regexp.MustCompile(`\.(?:forEach|map|every|some|filter)\s*\(\s*(?:\(([^)]*)\)|([A-Za-z_$][\w$]*))\s*=>`)
)

// tsCollection is the start of an array, object, Map or Set value.
var (
	tsCollection = regexp.MustCompile(`^(?:Object\.freeze\(\s*)?(?:\[|new\s+(?:Map|Set)\b)`)
	tsObject     = regexp.MustCompile(`^(?:Object\.freeze\(\s*)?\{`)
	tsConstName  = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
)

// tsNoArgArrow is an arrow or function expression without parameters.
var tsNoArgArrow = regexp.MustCompile(`^(?:async\s+)?(?:function\s*\*?\s*\w*\s*)?\(\s*\)`)

// tsReturnsCollection reports a function whose return type is an array,
// map or set, or whose body returns an array literal. One that returns an
// object builds a state or a fixture, not a table.
func tsReturnsCollection(signature, body string) bool {
	if tsCollReturnType.MatchString(signature) {
		return true
	}
	body = strings.TrimSpace(body)
	body = strings.TrimSpace(strings.TrimPrefix(body, "return"))
	return strings.HasPrefix(body, "[")
}

var tsCollReturnType = regexp.MustCompile(`:\s*(?:readonly\s+)?(?:[\w.<>, ]*\[\]|Array<|ReadonlyArray<|Map<|Set<|ReadonlyMap<|ReadonlySet<)`)

var tsKeywords = map[string]bool{"const": true, "let": true, "var": true, "function": true, "return": true, "true": true,
	"false": true, "null": true, "undefined": true, "new": true, "of": true, "in": true, "for": true, "if": true,
	"else": true, "await": true, "async": true, "typeof": true, "this": true, "expect": true, "assert": true, "as": true}

// circularTSModule reads a module's top-level functions (declared or
// assigned an arrow or function expression) and its other constants.
func circularTSModule(lines []string) *circFacts {
	t := newCircText(lines, "ts")
	out := &circFacts{Defs: map[string]circDef{}}
	for _, m := range circTSFunc.FindAllStringSubmatchIndex(t.s, -1) {
		if open := t.next(m[1]-1, "{"); open > 0 {
			if end := t.match(open); end > 0 {
				idents, _ := t.spanNames(open, end, tsKeywords)
				table := emptyParams(t, m[3], open) && tsReturnsCollection(t.s[m[3]:open], t.s[open+1:end])
				out.Defs[t.s[m[2]:m[3]]] = circDef{Func: true, NoArgs: table, Refs: idents}
			}
		}
	}
	for _, m := range tsConstDecl.FindAllStringSubmatchIndex(t.s, -1) {
		name := t.s[m[2]:m[3]]
		if !tsArrowStart.MatchString(t.s[m[1]:]) {
			value := t.s[m[1]:min(len(t.s), m[1]+40)]
			// An object is a table only under a constant's name (KINDS =
			// {...}); a lower-case object is a fixture or a state.
			coll := tsCollection.MatchString(value) || tsObject.MatchString(value) && tsConstName.MatchString(name)
			out.Defs[name] = circDef{Coll: coll}
			continue
		}
		end := t.next(m[1], ";\n")
		if brace := strings.Index(t.s[m[1]:max(end, m[1])], "{"); brace >= 0 {
			end = t.match(m[1] + brace)
		}
		if end > m[1] {
			idents, _ := t.spanNames(m[1], end, tsKeywords)
			head := tsNoArgArrow.FindString(t.s[m[1]:end])
			var table bool
			if head != "" {
				rest := t.s[m[1]+len(head) : end]
				sig, body, _ := strings.Cut(rest, "=>")
				table = tsReturnsCollection(sig, strings.TrimPrefix(strings.TrimSpace(body), "{"))
			}
			out.Defs[name] = circDef{Func: true, NoArgs: table, Refs: idents}
		}
	}
	return out
}

// Test fixture modules often duplicate product names and are not product inputs.
var tsSupportModule = regexp.MustCompile(`(?i)(?:^|[./_-])(?:test[-_]?(?:helpers?|support)|fixtures?)(?:[./_-]|$)`)

// circularTSTest reads a test file: the names it imports from relative
// modules, and its it/test cases with their expect and assert calls.
func circularTSTest(file string, raw string, lines []string) *circFacts {
	out := &circFacts{Imports: map[string]string{}}
	for _, m := range tsNamedImport.FindAllStringSubmatch(raw, -1) {
		mod := path.Join(path.Dir(file), m[2])
		if tsSupportModule.MatchString(mod) {
			continue
		}
		for _, spec := range strings.Split(m[1], ",") {
			f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(spec), "type "))
			switch {
			case len(f) == 1:
				out.Imports[f[0]] = mod + "\x00" + f[0]
			case len(f) == 3 && f[1] == "as":
				out.Imports[f[2]] = mod + "\x00" + f[0]
			}
		}
	}
	if len(out.Imports) == 0 {
		return nil
	}
	t := newCircText(lines, "ts")
	for _, m := range tsTestCall.FindAllStringSubmatchIndex(t.s, -1) {
		if test, ok := tsTest(t, lines, m); ok {
			out.Tests = append(out.Tests, test)
		}
	}
	return out
}

// tsTest reads one it/test call; it.each(table) binds its callback's
// parameters to the table.
func tsTest(t circText, raw []string, m []int) (circTest, bool) {
	taint := map[string][]string{}
	open := m[1] - 1
	var table []string
	if m[2] >= 0 {
		end := t.match(m[1] - 1)
		if end < 0 {
			return circTest{}, false
		}
		table, _ = t.spanNames(m[1], end-1, tsKeywords)
		open = end
		for open < len(t.s) && strings.ContainsRune(" \t\r\n", rune(t.s[open])) {
			open++
		}
	}
	if open >= len(t.s) || t.s[open] != '(' {
		return circTest{}, false
	}
	end := t.match(open)
	if end < 0 {
		return circTest{}, false
	}
	// The title is a string, blanked in t: read it from the raw line.
	li := t.line(open) - 1
	name := ""
	if col := open - t.lines[li]; col < len(raw[li]) {
		name = tsTitle(raw[li][col+1:])
	}
	if name == "" {
		return circTest{}, false
	}
	if table != nil {
		if arrow := strings.Index(t.s[open:end], "=>"); arrow > 0 {
			params, _ := t.spanNames(open, open+arrow, tsKeywords)
			for _, p := range params {
				taint[p] = table
			}
		}
	}
	tsTaint(t, open, end, taint)
	test := circTest{Name: name, Line: t.line(m[0]), End: t.line(end - 1)}
	for _, a := range tsAssert.FindAllStringIndex(t.s[open:end], -1) {
		stop := t.next(open+a[1]-1, ";\n")
		if stop < 0 || stop > end {
			stop = end - 1
		}
		idents, calls := t.spanNames(open+a[1], stop, tsKeywords)
		test.Asserts = append(test.Asserts, circAssert{Line: t.line(open + a[0]), Calls: calls, Idents: expandIdents(idents, taint)})
	}
	return test, len(test.Asserts) > 0
}

// tsTitle is the string a test call starts with.
func tsTitle(args string) string {
	args = strings.TrimSpace(args)
	if args == "" || !strings.ContainsRune("\"'`", rune(args[0])) {
		return ""
	}
	if end := strings.IndexByte(args[1:], args[0]); end >= 0 {
		return args[1 : end+1]
	}
	return ""
}

// tsTaint binds locals to their initializers, for-of variables and
// forEach/map callback parameters to the collection they walk.
func tsTaint(t circText, open, end int, taint map[string][]string) {
	body := t.s[open:end]
	bind := func(names []string, from int, to int) {
		src, _ := t.spanNames(from, to, tsKeywords)
		for _, n := range names {
			taint[n] = append(taint[n], src...)
		}
	}
	for _, m := range tsForOf.FindAllStringIndex(body, -1) {
		of := strings.Index(t.s[open+m[1]:end], " of ")
		close := t.next(open+m[1], ")")
		if of < 0 || close < 0 || open+m[1]+of > close {
			continue
		}
		names, _ := t.spanNames(open+m[1], open+m[1]+of, tsKeywords)
		bind(names, open+m[1]+of+4, close)
	}
	for _, m := range tsLocal.FindAllStringIndex(body, -1) {
		eq := t.next(open+m[1], "=;\n")
		if eq < 0 || t.s[eq] != '=' || strings.HasPrefix(t.s[eq:], "==") || strings.HasPrefix(t.s[eq:], "=>") {
			continue
		}
		names, _ := t.spanNames(open+m[1], eq, tsKeywords)
		if stop := t.next(eq+1, ";\n"); stop > 0 {
			bind(names, eq+1, stop)
		}
	}
	for _, m := range tsIterate.FindAllStringSubmatchIndex(body, -1) {
		recv := open + m[0] // the collection is the expression before .forEach
		from := recv
		for from > open && (isIdentByte(t.s[from-1], false) || t.s[from-1] == '.') {
			from--
		}
		var names []string
		for _, g := range [][2]int{{m[2], m[3]}, {m[4], m[5]}} {
			if g[0] >= 0 {
				ns, _ := t.spanNames(open+g[0], open+g[1], tsKeywords)
				names = append(names, ns...)
			}
		}
		bind(names, from, recv)
	}
}
