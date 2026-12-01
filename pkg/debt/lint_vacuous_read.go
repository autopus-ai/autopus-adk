package debt

import (
	"go/ast"
	"go/token"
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
	guarded := map[ast.Node]bool{} // t.Fatal calls an if condition explains
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if ifs, ok := n.(*ast.IfStmt); ok {
			if fail := failsIn(ifs.Body, tv); fail != nil {
				guarded[fail] = true
				a := guardAssertion(ifs.Cond, calls)
				r.asserts = append(r.asserts, a)
				if !a.negative && a.subject != "" {
					r.positive = append(r.positive, a.subject)
				}
			}
		}
		if guarded[n] {
			return true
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

// failsIn is a t.Error/Fatal/Fail call directly in an if body, or nil.
func failsIn(body *ast.BlockStmt, tv string) ast.Node {
	for _, st := range body.List {
		if es, ok := st.(*ast.ExprStmt); ok {
			if call, ok := es.X.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == tv && failCall(sel.Sel.Name) {
						return call
					}
				}
			}
		}
	}
	return nil
}

// guardAssertion reads `if cond { t.Fatal(...) }` as the assertion "not
// cond", as testify would name it. It passes on nothing, like NoError, Nil
// or Empty, when cond fails on an error or a value (err != nil, x != nil),
// on anything at all (len(x) != 0, len(x) > 0, x != "", x != 0) or on a bare
// flag (ok); it checks a result when cond compares one with an expected
// value (got != 3, len(x) != 2, x == "", !reflect.DeepEqual(...), !ok) or
// requires one (err == nil: Error; x == nil: NotNil). The subject is the function the
// checked value came from.
func guardAssertion(cond ast.Expr, calls map[string]string) goAssertion {
	subject := ""
	ast.Inspect(cond, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && subject == "" {
			subject = subjectOf(e, calls)
		}
		return subject == ""
	})
	return goAssertion{negative: negativeGuard(cond), subject: subject}
}

func negativeGuard(cond ast.Expr) bool {
	switch x := cond.(type) {
	case *ast.ParenExpr:
		return negativeGuard(x.X)
	case *ast.Ident:
		return true // if ok { t.Fatal }: the flag must be false
	case *ast.BinaryExpr:
		if x.Op == token.LOR || x.Op == token.LAND {
			return negativeGuard(x.X) && negativeGuard(x.Y)
		}
		lit := x.Y
		if zeroLit(x.X) {
			lit = x.X
		}
		if id, ok := lit.(*ast.Ident); ok && id.Name == "nil" {
			// err != nil fails on any error: NoError. err == nil fails when
			// the expected error is missing: Error, a positive check, as
			// x == nil is NotNil.
			return x.Op == token.NEQ
		}
		if !zeroLit(lit) {
			return false // compared with an expected value
		}
		// x != 0, len(x) > 0, x != "": anything fails, so it asserts nothing
		return x.Op == token.NEQ || x.Op == token.GTR
	}
	return false
}

// checksSomething reports a helper whose assertions can fail on a wrong
// result: a positive assertion (whatever value it checks) or an
// unconditional failure.
func (r goTestRead) checksSomething() bool {
	for _, a := range r.asserts {
		if !a.negative {
			return true
		}
	}
	return r.fails
}
