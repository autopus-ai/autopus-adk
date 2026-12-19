package debt

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"strings"
)

var (
	quoted  = regexp.MustCompile(`"([A-Za-z][A-Za-z0-9_.:/-]{1,39})"|'([A-Za-z][A-Za-z0-9_.:/-]{1,39})'`)
	tsType  = regexp.MustCompile(`^\s*(?:export\s+)?(?:interface\s+([A-Z]\w*)|type\s+([A-Z]\w*)\s*=)\s*[^{]*\{`)
	tsField = regexp.MustCompile(`^\s*(?:readonly\s+)?([a-zA-Z_]\w*)\??\s*:`)
	// unionType is a TypeScript union of string literal types.
	unionType = regexp.MustCompile(`^\s*(?:export\s+)?type\s+\w+\s*=\s*((?:['"][^'"]+['"]\s*\|\s*)+['"][^'"]+['"])`)
	// enumDecl ends the text before an enum's brace.
	enumDecl = regexp.MustCompile(`\benum\s+\w+$`)
	// mapOpen ends the text before a Go map literal's brace.
	mapOpen = regexp.MustCompile(`map\[[^\]]+\][^=:"]*$`)
)

// lists are the groups of three or more distinct string values in a file:
// an array, a set, a tuple, a map's keys, a const or enum block, or a union
// of string literal types. A call's arguments are not a list (a paren right
// after a name), nor a block of statements (a brace whose valued lines do
// not end in commas, or that assigns, unless it is a const, var or enum
// block); a map's values are not its members. Shell files have no lists
// this way: their brackets are tests.
func lists(file string, lines []string) []shape { return listsMin(file, lines, 3) }

// listsMin is lists with the fewest distinct values a group needs.
func listsMin(file string, lines []string, least int) []shape {
	goFile := path.Ext(file) == ".go"
	switch path.Ext(file) {
	case ".sh", ".bash", ".zsh":
		return nil
	}
	type open struct {
		line       int
		skip       bool // call arguments: values belong to no list
		decl       bool // const, var or enum block: assignments are its members
		vals       map[string]bool
		valLines   map[int]bool
		commaLines int
		assigns    bool
		record     bool          // a map of any value: a record
		kinds      map[byte]bool // the kinds of value its keys carry
		mapType    bool          // opened right after a map type: map[K]V{
	}
	var stack []*open
	touch := func(o *open) {
		if o.vals == nil {
			o.vals, o.valLines, o.kinds = map[string]bool{}, map[int]bool{}, map[byte]bool{}
		}
	}
	var out []shape
	for i, l := range lines {
		trimmed := strings.TrimSpace(l)
		if m := unionType.FindStringSubmatch(l); m != nil {
			vals := map[string]bool{}
			for _, q := range quoted.FindAllStringSubmatch(m[1], -1) {
				vals[q[1]+q[2]] = true
			}
			if len(vals) >= least {
				out = append(out, shape{Line: i + 1, End: i + 1, Members: sortedKeys(vals)})
			}
			continue
		}
		if n := len(stack); n > 0 && !stack[n-1].skip && !stack[n-1].decl {
			if strings.Contains(l, ":=") || strings.Contains(l, " = ") || strings.HasPrefix(trimmed, "return ") {
				stack[n-1].assigns = true
			}
		}
		inStr := byte(0)
		for j := 0; j < len(l); j++ {
			c := l[j]
			switch {
			case inStr != 0:
				if c == '\\' {
					j++
				} else if c == inStr {
					inStr = 0
				}
			case c == '"' || c == '\'' || c == '`':
				inStr = c
				n := len(stack)
				if n == 0 || stack[n-1].skip {
					continue
				}
				// Only a value starting here, read from a bounded window: a
				// search of the rest of the line per quote is quadratic.
				m := quoted.FindStringSubmatch(l[j:min(len(l), j+44)])
				if m == nil || !strings.HasPrefix(l[j:], m[0]) {
					continue
				}
				if strings.HasSuffix(strings.TrimRight(l[:j], " \t"), ":") && !stack[n-1].decl {
					continue // a map's or struct's value, not a member
				}
				if rest := strings.TrimLeft(l[j+len(m[0]):], " \t"); strings.HasPrefix(rest, ":") && !stack[n-1].decl {
					touch(stack[n-1])
					stack[n-1].kinds[valueKind(strings.TrimLeft(rest[1:], " \t"))] = true
				}
				touch(stack[n-1])
				stack[n-1].vals[m[1]+m[2]] = true
				if !stack[n-1].valLines[i] && (strings.HasSuffix(trimmed, ",") || strings.HasSuffix(trimmed, ",}") ||
					strings.HasSuffix(trimmed, "]") || strings.HasSuffix(trimmed, ")")) {
					stack[n-1].commaLines++
				}
				stack[n-1].valLines[i] = true
			case c == '[' || c == '{' || c == '(':
				prev := strings.TrimRight(l[:j], " \t")
				enumTail := prev[max(0, len(prev)-64):]
				fr := &open{line: i + 1, // its maps are made at its first value: most brackets hold none
					record:  c == '{' && (strings.HasSuffix(prev, "]any") || strings.HasSuffix(prev, "]interface{}")),
					mapType: goFile && c == '{' && mapOpen.MatchString(prev[max(0, len(prev)-80):])}
				switch {
				case c == '(' && (strings.HasSuffix(prev, "const") || strings.HasSuffix(prev, "var")):
					fr.decl = true
				case c == '{' && strings.Contains(enumTail, "enum") && enumDecl.MatchString(enumTail): // a short tail: a long line stays linear
					fr.decl = true
				case c == '(' && !tupleOpen(prev):
					fr.skip = true
				}
				stack = append(stack, fr)
			case (c == ']' || c == '}' || c == ')') && len(stack) > 0:
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				oneLine := top.line == i+1
				listy := top.decl || oneLine || (!top.assigns && 2*top.commaLines >= len(top.valLines))
				// A table (every key's value of one kind: names, strings,
				// composites) lists its keys; a record mixes kinds (a JSON
				// schema: a string, a map, a list).
				// In Go, keyed values in a brace not opened by a map type
				// (fiber.Map, gin.H, a struct or an elided element) are a
				// record whatever their kinds.
				if goFile && len(top.kinds) > 0 && !top.mapType {
					top.record = true
				}
				if !top.skip && !top.record && len(top.kinds) <= 1 && listy && len(top.vals) >= least && i+1-top.line < 200 {
					out = append(out, shape{Line: top.line, End: i + 1, Members: sortedKeys(top.vals)})
				}
			}
		}
	}
	for _, e := range langEnums(file, lines) {
		if len(e.Members) >= least {
			out = append(out, e)
		}
	}
	return out
}

// tupleOpen reports a paren that starts a value (a tuple) rather than a
// call: it follows an operator, a separator or a keyword, not a name.
func tupleOpen(prev string) bool {
	if prev == "" {
		return true
	}
	for _, s := range []string{"=", ",", "(", "[", "{", ":", " in", "return"} {
		if strings.HasSuffix(prev, s) {
			return true
		}
	}
	return false
}

// types are a file's named record types and their field names: Go structs
// by syntax tree, TypeScript interfaces and object types by pattern.
func types(file string, src []byte, lines []string) []shape {
	switch path.Ext(file) {
	case ".go":
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
		if err != nil {
			return nil
		}
		return goTypes(fset, f)
	case ".ts", ".tsx":
		var out []shape
		for i := 0; i < len(lines); i++ {
			m := tsType.FindStringSubmatch(lines[i])
			if m == nil {
				continue
			}
			names := map[string]bool{}
			end := i
			head := lines[i][strings.Index(lines[i], "{")+1:]
			if c := strings.LastIndex(head, "}"); c >= 0 { // a one-line type
				for _, part := range strings.FieldsFunc(head[:c], func(r rune) bool { return r == ';' || r == ',' }) {
					if f := tsField.FindStringSubmatch(part); f != nil {
						names[strings.ToLower(f[1])] = true
					}
				}
			} else {
				depth := 1
				for j := i + 1; j < len(lines) && j < i+200 && depth > 0; j++ {
					if depth == 1 {
						if f := tsField.FindStringSubmatch(lines[j]); f != nil {
							names[strings.ToLower(f[1])] = true
						}
					}
					depth += strings.Count(lines[j], "{") - strings.Count(lines[j], "}")
					end = j
				}
			}
			out = append(out, shape{Name: m[1] + m[2], Line: i + 1, End: end + 1, Members: sortedKeys(names),
				Exported: strings.HasPrefix(strings.TrimSpace(lines[i]), "export")})
		}
		linkGeneratedTS(file, lines, out)
		return out
	}
	return langTypes(file, lines)
}

// valueKind is the kind of a map value by its first character: a string, a
// composite literal or call, or a name or number.
func valueKind(v string) byte {
	switch {
	case v == "":
		return 'n'
	case v[0] == '"' || v[0] == '\'' || v[0] == '`':
		return 's'
	case v[0] == '{' || v[0] == '[' || v[0] == '(' || strings.Contains(strings.SplitN(v[:min(len(v), 64)], ",", 2)[0], "{"):
		return 'c'
	}
	return 'n'
}

func goTypes(fset *token.FileSet, f *ast.File) []shape {
	var out []shape
	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		var fields *ast.FieldList
		switch t := ts.Type.(type) {
		case *ast.StructType:
			fields = t.Fields
		case *ast.InterfaceType:
			fields = t.Methods
		}
		if fields == nil {
			return true
		}
		names := map[string]bool{}
		for _, fld := range fields.List {
			for _, nm := range fld.Names {
				names[strings.ToLower(nm.Name)] = true
			}
		}
		out = append(out, shape{Name: ts.Name.Name, Line: fset.Position(ts.Pos()).Line, End: fset.Position(ts.End()).Line, Members: sortedKeys(names)})
		return true
	})
	return out
}
