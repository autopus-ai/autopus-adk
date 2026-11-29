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
)

// lists are the bracketed groups of three or more distinct string values in
// a file, read by bracket depth: an array, a set or the keys of a map.
// Values inside parentheses (call arguments, imports) belong to no list,
// and a brace block of statements is not a list: a group counts when it is
// on one line, or its lines with values end in a comma and it assigns
// nothing.
func lists(lines []string) []shape {
	type open struct {
		line       int
		paren      bool
		vals       map[string]bool
		valLines   map[int]bool
		commaLines int
		assigns    bool
	}
	var stack []open
	var out []shape
	for i, l := range lines {
		trimmed := strings.TrimSpace(l)
		if n := len(stack); n > 0 && !stack[n-1].paren {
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
				if n := len(stack); n > 0 && !stack[n-1].paren {
					if m := quoted.FindStringSubmatch(l[j:]); m != nil && strings.HasPrefix(l[j:], m[0]) {
						stack[n-1].vals[m[1]+m[2]] = true
						if !stack[n-1].valLines[i] && (strings.HasSuffix(trimmed, ",") || strings.HasSuffix(trimmed, ",}") || strings.HasSuffix(trimmed, "]")) {
							stack[n-1].commaLines++
						}
						stack[n-1].valLines[i] = true
					}
				}
			case c == '[' || c == '{' || c == '(':
				stack = append(stack, open{line: i + 1, paren: c == '(', vals: map[string]bool{}, valLines: map[int]bool{}})
			case (c == ']' || c == '}' || c == ')') && len(stack) > 0:
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				oneLine := top.line == i+1
				listy := oneLine || (!top.assigns && 2*top.commaLines >= len(top.valLines))
				if !top.paren && listy && len(top.vals) >= 3 && i+1-top.line < 200 {
					out = append(out, shape{Line: top.line, End: i + 1, Members: sortedKeys(top.vals)})
				}
			}
		}
	}
	return out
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
		var out []shape
		ast.Inspect(f, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok || st.Fields == nil {
				return true
			}
			names := map[string]bool{}
			for _, fld := range st.Fields.List {
				for _, nm := range fld.Names {
					names[strings.ToLower(nm.Name)] = true
				}
			}
			out = append(out, shape{Name: ts.Name.Name, Line: fset.Position(ts.Pos()).Line, End: fset.Position(ts.End()).Line, Members: sortedKeys(names)})
			return true
		})
		return out
	case ".ts", ".tsx":
		var out []shape
		for i := 0; i < len(lines); i++ {
			m := tsType.FindStringSubmatch(lines[i])
			if m == nil {
				continue
			}
			names := map[string]bool{}
			end := i
			for j := i + 1; j < len(lines) && j < i+200; j++ {
				if strings.HasPrefix(strings.TrimSpace(lines[j]), "}") {
					end = j
					break
				}
				if f := tsField.FindStringSubmatch(lines[j]); f != nil {
					names[strings.ToLower(f[1])] = true
				}
			}
			out = append(out, shape{Name: m[1] + m[2], Line: i + 1, End: end + 1, Members: sortedKeys(names)})
		}
		return out
	}
	return nil
}
