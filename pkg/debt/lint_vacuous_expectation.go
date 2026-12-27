package debt

import (
	"go/ast"
	"go/token"
	"strconv"
)

// checkedPair recognizes a single equality assertion. Messages and
// formatting arguments are never treated as part of the comparison.
func checkedPair(stmt ast.Stmt, tv string) (ast.Expr, ast.Expr) {
	switch s := stmt.(type) {
	case *ast.IfStmt:
		cmp, ok := s.Cond.(*ast.BinaryExpr)
		if ok && cmp.Op == token.NEQ && s.Init == nil && s.Else == nil && failsIn(s.Body, tv) != nil {
			return cmp.X, cmp.Y
		}
	case *ast.ExprStmt:
		call, ok := s.X.(*ast.CallExpr)
		if !ok || len(call.Args) < 3 || !passesT(call.Args[:1], tv) {
			break
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			break
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || (id.Name != "require" && id.Name != "assert") {
			break
		}
		switch sel.Sel.Name {
		case "Equal", "Equalf", "EqualValues":
			return call.Args[2], call.Args[1]
		case "Len":
			return &ast.CallExpr{Fun: ast.NewIdent("len"), Args: call.Args[1:2]}, call.Args[2]
		}
	}
	return nil, nil
}

// A repeated call may check a state transition. Require a known pure
// product predicate before reporting it. Leave unknown data flow to review.
func uninformativeCheck(body *ast.BlockStmt, tv string) (reason, predicate string) {
	last := len(body.List) - 1
	if last < 0 {
		return "", ""
	}
	left, right := checkedPair(body.List[last], tv)
	if left == nil {
		return "", ""
	}
	defs := map[string]ast.Expr{}
	for _, s := range body.List[:last] {
		switch v := s.(type) {
		case *ast.AssignStmt:
			if v.Tok != token.DEFINE || len(v.Lhs) != 1 || len(v.Rhs) != 1 {
				return "", ""
			}
			id, ok := v.Lhs[0].(*ast.Ident)
			if !ok {
				return "", ""
			}
			if !simpleInput(v.Rhs[0]) {
				return "", ""
			}
			defs[id.Name] = v.Rhs[0]
		case *ast.RangeStmt:
			if v.Tok != token.DEFINE || len(v.Body.List) != 1 || !simpleInput(v.X) {
				return "", ""
			}
			stmt, ok := v.Body.List[0].(*ast.ExprStmt)
			if !ok || !discardedCall(stmt.X) {
				return "", ""
			}
		case *ast.ExprStmt:
			if c, ok := v.X.(*ast.CallExpr); ok && len(c.Args) == 0 {
				if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Parallel" {
					if recv, ok := sel.X.(*ast.Ident); ok && recv.Name == tv {
						continue
					}
				}
			}
			if !discardedCall(v.X) {
				return "", ""
			}
		default:
			return "", ""
		}
	}
	resolve := func(e ast.Expr) ast.Expr {
		if id, ok := e.(*ast.Ident); ok {
			return defs[id.Name]
		}
		return e
	}
	a, ok := resolve(left).(*ast.CallExpr)
	if !ok {
		return "", ""
	}
	name, ok := a.Fun.(*ast.Ident)
	if !ok || defs[name.Name] != nil {
		return "", ""
	}
	if name.Name == "len" && len(a.Args) == 1 {
		lit, ok := resolve(a.Args[0]).(*ast.CompositeLit)
		if !ok {
			return "", ""
		}
		arr, ok := lit.Type.(*ast.ArrayType)
		n, isNumber := right.(*ast.BasicLit)
		if !ok || arr.Len != nil || !isNumber || n.Value != strconv.Itoa(len(lit.Elts)) {
			return "", ""
		}
		if !simpleInput(lit) {
			return "", ""
		}
		builtin := ""
		if name.Pos().IsValid() {
			builtin = "len"
		} // Testify Len has no source identifier.
		return "asserts only the length of a fixed input slice; check the result of the operation", builtin
	}
	b, ok := resolve(right).(*ast.CallExpr)
	if !ok || len(a.Args) != len(b.Args) {
		return "", ""
	}
	other, ok := b.Fun.(*ast.Ident)
	if !ok || other.Name != name.Name {
		return "", ""
	}
	for i, arg := range a.Args {
		x, xok := arg.(*ast.BasicLit)
		y, yok := b.Args[i].(*ast.BasicLit)
		if !xok || !yok || x.Value != y.Value {
			return "", ""
		}
	}
	return "compares " + name.Name + " with the same call; assert an independent expected result", name.Name
}

func simpleInput(e ast.Expr) bool {
	switch v := e.(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.CompositeLit:
		for _, elem := range v.Elts {
			if _, ok := elem.(*ast.BasicLit); !ok {
				return false
			}
		}
		return true
	}
	return discardedCall(e)
}

// No address-taking or nested calls that might change a local slice header.
func discardedCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	if _, ok := call.Fun.(*ast.Ident); !ok {
		return false
	}
	for _, arg := range call.Args {
		switch arg.(type) {
		case *ast.Ident, *ast.BasicLit:
		default:
			return false
		}
	}
	return true
}

// Record package declarations in both product and test files, including
// function variables. Local definitions are checked at the call site.
func shadowsLen(f *ast.File) string {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == "len" {
				return f.Name.Name
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.ValueSpec:
					for _, id := range s.Names {
						if id.Name == "len" {
							return f.Name.Name
						}
					}
				case *ast.TypeSpec:
					if s.Name.Name == "len" {
						return f.Name.Name
					}
				}
			}
		}
	}
	return ""
}
