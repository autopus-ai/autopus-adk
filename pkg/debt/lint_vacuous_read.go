package debt

import (
	"go/ast"
	"strings"
)

// goTestRead is what one test or helper function asserts.
type goTestRead struct {
	asserts    []goAssertion
	positive   []string // functions a positive assertion or an if-guarded t.Error/Fatal checks
	helperArgs []helperArg
	other      bool // skipped, compile-time or race checked, or hands t to a helper
	fails      bool // calls t.Error/Fatal/Fail
}

// readGoTest reads a function with a *testing.T parameter named tv.
func readGoTest(fn *ast.FuncDecl, tv string) goTestRead {
	r := goTestRead{other: compileOrRace(fn.Body, tv)}
	calls := assignedCalls(fn.Body)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if ifs, ok := n.(*ast.IfStmt); ok && failsIn(ifs.Body, tv) {
			ast.Inspect(ifs.Cond, func(c ast.Node) bool {
				if e, ok := c.(ast.Expr); ok {
					if s := subjectOf(e, calls); s != "" {
						r.positive = append(r.positive, s)
					}
				}
				return true
			})
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, isSel := call.Fun.(*ast.SelectorExpr)
		recv := ""
		if isSel {
			if id, isID := sel.X.(*ast.Ident); isID {
				recv = id.Name
			}
		}
		switch {
		case isSel && recv == tv && strings.HasPrefix(sel.Sel.Name, "Skip"):
			r.other = true // a skipped test is not a check
		case isSel && recv == tv && failCall(sel.Sel.Name):
			r.fails = true
		case isSel && recv != tv && (negativeAsserts[sel.Sel.Name] || assertMethods[sel.Sel.Name]):
			a := classify(sel.Sel.Name, call.Args, calls)
			r.asserts = append(r.asserts, a)
			if !a.negative && a.subject != "" {
				r.positive = append(r.positive, a.subject)
			}
		case passesT(call.Args, tv):
			r.other = true
			h := helperArg{Helper: calleeName(call)}
			for _, a := range call.Args {
				if s := subjectOf(a, calls); s != "" {
					h.Subjects = append(h.Subjects, s)
				}
			}
			r.helperArgs = append(r.helperArgs, h)
		}
		return true
	})
	return r
}

func failCall(name string) bool {
	return strings.HasPrefix(name, "Error") || strings.HasPrefix(name, "Fatal") || strings.HasPrefix(name, "Fail")
}

// failsIn reports a t.Error/Fatal/Fail call directly in an if body.
func failsIn(body *ast.BlockStmt, tv string) bool {
	for _, st := range body.List {
		if es, ok := st.(*ast.ExprStmt); ok {
			if call, ok := es.X.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == tv && failCall(sel.Sel.Name) {
						return true
					}
				}
			}
		}
	}
	return false
}
