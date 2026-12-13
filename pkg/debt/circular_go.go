package debt

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// circularGo reads a Go file: a product file's functions (with the names
// their bodies use) and package-level constants and variables, or a test
// file's tests and their assertions.
func circularGo(file string, src []byte) *circFacts {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	return circularGoFile(file, fset, f)
}

func circularGoFile(file string, fset *token.FileSet, f *ast.File) *circFacts {
	out := &circFacts{}
	imports := goImportNames(f)
	if !strings.HasSuffix(file, "_test.go") {
		out.Defs = map[string]circDef{}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Body != nil {
					table := d.Type.Params.NumFields() == 0 && d.Type.Results.NumFields() == 1 &&
						goCollection(d.Type.Results.List[0].Type, nil)
					out.Defs[d.Name.Name] = circDef{Func: true, NoArgs: table, Refs: goNames(d.Body, imports)}
				}
			case *ast.GenDecl:
				if d.Tok != token.CONST && d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					for i, n := range vs.Names {
						if n.Name == "_" {
							continue
						}
						var value ast.Expr
						if i < len(vs.Values) {
							value = vs.Values[i]
						}
						out.Defs[n.Name] = circDef{Coll: goCollection(vs.Type, value)}
					}
				}
			}
		}
		return out
	}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "Test") || testingParam(fn) == "" {
			continue
		}
		t := circTest{Name: fn.Name.Name, Line: fset.Position(fn.Pos()).Line, End: fset.Position(fn.End()).Line}
		taint := goTaint(fn.Body, imports)
		for _, a := range goAsserts(fn.Body) {
			t.Asserts = append(t.Asserts, circAssert{Line: fset.Position(a.at).Line, Calls: goCalls(a.node, imports),
				Idents: expandIdents(goNames(a.node, imports), taint)})
		}
		if len(t.Asserts) > 0 {
			out.Tests = append(out.Tests, t)
		}
	}
	return out
}

// goImportNames are the names a file's imports are used by.
func goImportNames(f *ast.File) map[string]bool {
	out := map[string]bool{}
	for _, im := range f.Imports {
		name := strings.Trim(im.Path.Value, `"`)
		name = name[strings.LastIndex(name, "/")+1:]
		if im.Name != nil {
			name = im.Name.Name
		}
		out[name] = true
	}
	return out
}

// goCollection reports a list, array or map value.
func goCollection(typ, value ast.Expr) bool {
	if c, ok := value.(*ast.CompositeLit); ok && c.Type != nil {
		typ = c.Type
	}
	switch typ.(type) {
	case *ast.ArrayType, *ast.MapType:
		return true
	}
	return false
}

// goNames are the identifiers a node uses. A selector's name counts only
// when it qualifies an imported package (p.Codes): a field or method of a
// value (cmd.Execute) is not a package-level name.
func goNames(n ast.Node, imports map[string]bool) []string {
	seen := map[string]bool{}
	var visit func(ast.Node) bool
	visit = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			// A struct field key names a field. Keep map keys, which are expressions.
			if _, ok := n.Type.(*ast.MapType); !ok {
				for _, elt := range n.Elts {
					if pair, ok := elt.(*ast.KeyValueExpr); ok {
						elt = pair.Value
					}
					ast.Inspect(elt, visit)
				}
				return false
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && (id.Name == "len" || id.Name == "cap") {
				return false
			}
		case *ast.SelectorExpr:
			if x, ok := n.X.(*ast.Ident); ok && imports[x.Name] {
				seen[n.Sel.Name] = true
			} else {
				ast.Inspect(n.X, visit)
			}
			return false
		case *ast.Ident:
			seen[n.Name] = true
		}
		return true
	}
	ast.Inspect(n, visit)
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// goCalls are the names of the functions a node calls.
func goCalls(n ast.Node, imports map[string]bool) []string {
	var out []string
	ast.Inspect(n, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			switch fn := c.Fun.(type) {
			case *ast.Ident:
				out = append(out, fn.Name)
			case *ast.SelectorExpr:
				if x, ok := fn.X.(*ast.Ident); ok && imports[x.Name] {
					out = append(out, fn.Sel.Name)
				}
			}
		}
		return true
	})
	return out
}

// goTaint maps each local to the names it was assigned from, and a range
// loop's variables to the names of the collection they walk.
func goTaint(body *ast.BlockStmt, imports map[string]bool) map[string][]string {
	taint := map[string][]string{}
	add := func(lhs []ast.Expr, rhs []ast.Node) {
		var from []string
		for _, r := range rhs {
			from = append(from, goNames(r, imports)...)
		}
		for _, l := range lhs {
			if id, ok := l.(*ast.Ident); ok && id.Name != "_" {
				taint[id.Name] = append(taint[id.Name], from...)
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			rhs := make([]ast.Node, len(n.Rhs))
			for i, r := range n.Rhs {
				rhs[i] = r
			}
			add(n.Lhs, rhs)
		case *ast.ValueSpec:
			var lhs []ast.Expr
			for _, id := range n.Names {
				lhs = append(lhs, id)
			}
			rhs := make([]ast.Node, len(n.Values))
			for i, r := range n.Values {
				rhs[i] = r
			}
			add(lhs, rhs)
		case *ast.RangeStmt:
			add([]ast.Expr{n.Key, n.Value}, []ast.Node{n.X})
		}
		return true
	})
	return taint
}

// goAsserts are a test's assertions: testify calls (assert.Equal(t, …),
// require.True(t, …)) and the conditions of ifs that fail the test.
type goAssert struct {
	node ast.Node // the arguments of a testify call, or an if's condition
	at   token.Pos
}

func goAsserts(body *ast.BlockStmt) []goAssert {
	var out []goAssert
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && assertMethods[sel.Sel.Name] && !errorAsserts[sel.Sel.Name] {
				if x, ok := sel.X.(*ast.Ident); ok && x.Name != "t" {
					out = append(out, goAssert{node: &ast.CallExpr{Fun: ast.NewIdent("_"), Args: n.Args}, at: n.Pos()})
				}
			}
		case *ast.IfStmt:
			if n.Cond != nil && failsTest(n.Body) {
				out = append(out, goAssert{node: &ast.IfStmt{Init: n.Init, Cond: n.Cond, Body: &ast.BlockStmt{}}, at: n.Pos()})
			}
		}
		return true
	})
	return out
}

// errorAsserts check an error or a nil, not a value a mapping produced.
var errorAsserts = map[string]bool{"Error": true, "ErrorIs": true, "ErrorAs": true, "ErrorContains": true, "NotNil": true,
	"Errorf": true, "Panics": true, "PanicsWithValue": true, "NotPanics": true, "Fail": true, "FailNow": true,
	"FileExists": true, "DirExists": true}

func failsTest(b *ast.BlockStmt) bool {
	fails := false
	ast.Inspect(b, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
				switch sel.Sel.Name {
				case "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow":
					fails = true
				}
			}
		}
		return !fails
	})
	return fails
}
