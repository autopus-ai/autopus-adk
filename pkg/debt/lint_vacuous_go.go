package debt

import (
	"go/ast"
	"go/token"
	"strings"
)

// testingParam is the name of a test function's *testing.T parameter.
func testingParam(fn *ast.FuncDecl) string {
	for _, p := range fn.Type.Params.List {
		star, ok := p.Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		if sel, ok := star.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "T" && len(p.Names) == 1 {
			return p.Names[0].Name
		}
	}
	return ""
}

func passesT(args []ast.Expr, tv string) bool {
	for _, a := range args {
		if id, ok := a.(*ast.Ident); ok && id.Name == tv {
			return true
		}
	}
	return false
}

// assignedCalls maps each variable of a test to the function whose result
// it last held (x, err := F(...) holds F in x and err).
func assignedCalls(body *ast.BlockStmt) map[string]string {
	out := map[string]string{}
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Rhs) != 1 {
			return true
		}
		name := calleeName(as.Rhs[0])
		if name == "" {
			return true
		}
		for _, l := range as.Lhs {
			if id, ok := l.(*ast.Ident); ok && id.Name != "_" {
				out[id.Name] = name
			}
		}
		return true
	})
	return out
}

// calleeName is the name of the function an expression calls, through a
// selector, an index or a conversion: F, pkg.F and x.M(...)[0] give F, F, M.
func calleeName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.CallExpr:
		switch f := x.Fun.(type) {
		case *ast.Ident:
			return f.Name
		case *ast.SelectorExpr:
			return f.Sel.Name
		}
	case *ast.IndexExpr:
		return calleeName(x.X)
	case *ast.SelectorExpr:
		return calleeName(x.X)
	case *ast.UnaryExpr:
		return calleeName(x.X)
	case *ast.ParenExpr:
		return calleeName(x.X)
	}
	return ""
}

// classify reads a testify assertion: Len(t, x, 0) and Equal(t, 0, x) are
// negative like Empty(t, x); the subject is the function the checked value
// came from.
func classify(method string, args []ast.Expr, calls map[string]string) goAssertion {
	actual := 1
	neg := negativeAsserts[method]
	switch strings.TrimSuffix(method, "f") {
	case "Len":
		neg = len(args) > 2 && zeroLit(args[2])
	case "Equal", "EqualValues":
		neg, actual = len(args) > 2 && zeroLit(args[1]), 2
	}
	if len(args) <= actual {
		return goAssertion{negative: neg}
	}
	subject := subjectOf(args[actual], calls)
	if neg && strings.HasPrefix(method, "NoError") && existence[subject] {
		neg = false // the file or directory is there: a positive check
	}
	return goAssertion{negative: neg, subject: subject}
}

// zeroLit is a literal that means "nothing": 0, "", nil, false, or an
// empty composite literal.
func zeroLit(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		return x.Value == "0" || x.Value == `""` || x.Value == "``"
	case *ast.Ident:
		return x.Name == "nil" || x.Name == "false"
	case *ast.CompositeLit:
		return len(x.Elts) == 0
	}
	return false
}

// existence are the calls whose success is the presence of something.
var existence = map[string]bool{"Stat": true, "Lstat": true, "ReadFile": true, "ReadDir": true, "Open": true, "LookPath": true}

// builders make a value to check (a path, a message) rather than return
// the result under test: a check on one says nothing about a subject.
var builders = map[string]bool{"Join": true, "Sprintf": true, "Clean": true, "Abs": true, "Base": true, "Dir": true,
	"TempDir": true, "Getwd": true, "Pipe": true, "MkdirAll": true, "WriteFile": true, "Chdir": true, "Setenv": true}

// conversions wrap a value without naming where it came from.
var conversions = map[string]bool{"string": true, "len": true, "cap": true, "byte": true, "TrimSpace": true, "String": true}

// subjectOf is the function a checked value came from: a call's callee,
// through conversions (string(data), len(items)), or the call a variable
// (or a field of one) last held.
func subjectOf(e ast.Expr, calls map[string]string) string {
	if s := subjectRaw(e, calls); !builders[s] {
		return s
	}
	return ""
}

func subjectRaw(e ast.Expr, calls map[string]string) string {
	switch x := e.(type) {
	case *ast.Ident:
		return calls[x.Name]
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			return calls[id.Name]
		}
	case *ast.CallExpr:
		if name := calleeName(x); conversions[name] {
			if len(x.Args) == 1 {
				return subjectOf(x.Args[0], calls)
			}
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				return subjectOf(sel.X, calls)
			}
		}
	}
	return calleeName(e)
}

// compileOrRace reports a test checked by the compiler (it calls nothing
// but conversions and its own t: `var _ Iface = (*T)(nil)`) or by the race
// detector (it starts goroutines).
func compileOrRace(body *ast.BlockStmt, tv string) bool {
	calls, goes := 0, false
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			switch f := x.Fun.(type) {
			case *ast.ParenExpr, *ast.ArrayType, *ast.StarExpr, *ast.MapType:
			case *ast.SelectorExpr:
				if id, ok := f.X.(*ast.Ident); !ok || id.Name != tv {
					calls++
				}
			default:
				calls++
			}
		case *ast.GoStmt:
			goes = true
		}
		return true
	})
	return calls == 0 || goes || onlyBlankDecls(body, tv) || exits(body)
}

// onlyBlankDecls reports a compile-time check: every statement but t's own
// calls is `var _ Iface = value`.
func onlyBlankDecls(body *ast.BlockStmt, tv string) bool {
	n := 0
	for _, st := range body.List {
		switch x := st.(type) {
		case *ast.DeclStmt:
			gd, ok := x.Decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				return false
			}
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "_" {
					return false
				}
			}
			n++
		case *ast.ExprStmt:
			call, ok := x.X.(*ast.CallExpr)
			if !ok { // A channel receive is also an expression statement.
				return false
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return false
			}
			if id, isID := sel.X.(*ast.Ident); !isID || id.Name != tv {
				return false
			}
		default:
			return false
		}
	}
	return n > 0
}

// exits reports a helper process run by another test (os.Exit in its body).
func exits(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Exit" {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "os" {
				found = true
			}
		}
		return !found
	})
	return found
}
