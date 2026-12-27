package debt

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"
)

// KindRule catches short predicates that never reach the line-based
// duplicate window. Only compare complete decisions inside one package or directory.
const KindRule Kind = "duplicate-rule"

type ruleFact struct {
	Key, Name string
	Line, End int
}

// Go package names cannot contain a dot. Other languages use the dotted
// extension as their scope, keeping the existing Go keys stable.
func newRule(file, scope, name, signature string, start, end int) ruleFact {
	key := string(KindRule) + "\x00" + digest(path.Dir(file), scope, signature)
	return ruleFact{key, name, start, end}
}

func goRules(file string, set *token.FileSet, tree *ast.File) ([]ruleFact, []string) {
	if ast.IsGenerated(tree) {
		return nil, nil
	}
	for _, group := range tree.Comments {
		if group.Pos() > tree.Package {
			break
		}
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "//go:build") || strings.HasPrefix(comment.Text, "// +build") {
				return nil, nil
			}
		}
	}
	for _, imp := range tree.Imports {
		if imp.Name != nil && imp.Name.Name == "." {
			return nil, nil // an unqualified type may refer to an imported definition
		}
	}
	var out []ruleFact
	var pure []string
	for _, d := range tree.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil ||
			fn.Type.Results.NumFields() != 1 || fn.Name.Name == "_" {
			continue
		}
		res := fn.Type.Results.List[0]
		if id, ok := res.Type.(*ast.Ident); !ok || id.Name != "bool" || len(res.Names) != 0 {
			continue
		}
		sig, comparisons := predicate(fn)
		if sig == "" {
			continue
		}
		pure = append(pure, tree.Name.Name+"."+fn.Name.Name)
		if comparisons >= 2 {
			out = append(out, newRule(file, tree.Name.Name, fn.Name.Name, sig, set.PositionFor(fn.Pos(), false).Line, set.PositionFor(fn.End(), false).Line))
		}
	}
	return out, pure
}

// Encode a restricted AST, preserving operand order, grouping, types and
// literal bytes. No calls, global reads, assignments or shadowed locals.
func predicate(fn *ast.FuncDecl) (string, int) {
	params := map[string]string{}
	var sig strings.Builder
	for _, field := range fn.Type.Params.List {
		typ, ok := field.Type.(*ast.Ident)
		if !ok || len(field.Names) == 0 {
			return "", 0
		}
		for _, name := range field.Names {
			if name.Name == "_" {
				return "", 0
			}
			params[name.Name] = strconv.Itoa(len(params))
			sig.WriteString(typ.Name + ";")
		}
	}
	valid, comparisons := true, 0
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		sig.WriteByte(0)
		switch v := n.(type) {
		case nil:
			sig.WriteByte(')')
		case *ast.BlockStmt:
			sig.WriteByte('{')
		case *ast.IfStmt:
			valid = v.Init == nil
			sig.WriteString("if")
		case *ast.ReturnStmt:
			sig.WriteString("return")
		case *ast.BinaryExpr:
			sig.WriteString(v.Op.String())
			switch v.Op {
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				comparisons++
			}
		case *ast.ParenExpr:
			sig.WriteByte('(')
		case *ast.UnaryExpr:
			valid = v.Op == token.NOT || v.Op == token.SUB
			sig.WriteString("unary" + v.Op.String())
		case *ast.BasicLit:
			sig.WriteString(v.Value)
		case *ast.Ident:
			if id, ok := params[v.Name]; ok {
				sig.WriteString("$" + id)
			} else {
				valid = v.Name == "true" || v.Name == "false"
				sig.WriteString(v.Name)
			}
		default:
			valid = false
		}
		return valid
	})
	if !valid || len(params) == 0 {
		return "", 0
	}
	return sig.String(), comparisons
}

func duplicateRules(files []string, entries map[string]*fileEntry, rustParents map[string]string) []Item {
	groups := map[string]*Item{}
	for _, file := range files {
		if rustParents[file] != "" {
			continue // external Rust test module
		}
		for _, r := range entries[file].Rules {
			it := groups[r.Key]
			if it == nil {
				it = &Item{Kind: KindRule, Key: r.Key, File: file, Line: r.Line}
				groups[r.Key] = it
			} else {
				it.Also = append(it.Also, fmt.Sprintf("%s:%d", file, r.Line))
			}
			it.Ends = append(it.Ends, r.End)
			it.Members = append(it.Members, r.Name)
			it.Lines += r.End - r.Line + 1
		}
	}
	var out []Item
	for _, it := range groups {
		if len(it.Also) == 0 {
			continue
		}
		slices.Sort(it.Members)
		if len(slices.Compact(it.Members)) != len(it.Members) {
			continue // same-name platform implementations
		}
		it.Text = "same decision in " + strings.Join(it.Members, ", ")
		out = append(out, *it)
	}
	return out
}
