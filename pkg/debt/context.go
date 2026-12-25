package debt

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"strconv"
	"strings"
)

const (
	// KindContextRisk is an advisory, not proof a caller lacks the value.
	KindContextRisk Kind = "context-risk"
	// KindInvariant is a write outside a project's explicitly declared owner.
	KindInvariant Kind = "invariant-owner"
	// KindSkippedTest and KindPartialCopy are judged on the lines a change
	// adds (pkg/changecheck): a test that always skips itself, and a copy of
	// a struct that leaves out some of its fields.
	KindSkippedTest Kind = "skipped-test"
	KindPartialCopy Kind = "partial-copy"
	// KindSharedComponent is a new import of a library component the
	// project wraps in a shared one (lint.shared_components).
	KindSharedComponent Kind = "shared-component"
)

type contextFact struct {
	Line              int
	Read, Key, Writer string
	State, Column     string
	Judged            bool // the state is compared with, not set
}

func validateWriters(r Concept) error {
	for _, c := range r.Match.Columns {
		if !tableColumn.MatchString(c) {
			return fmt.Errorf("%w: role %q: expected table.column, got %q", ErrConcepts, r.Name, c)
		}
	}
	for _, list := range [][]string{r.Match.ContextKeys, r.Match.Writers, r.Match.States} {
		for _, name := range list {
			parts := strings.Split(name, ".")
			if len(parts) > 2 || !token.IsIdentifier(parts[0]) || len(parts) == 2 && !token.IsIdentifier(parts[1]) {
				return fmt.Errorf("%w: role %q: expected a Go identifier or selector, got %q", ErrConcepts, r.Name, name)
			}
		}
	}
	return nil
}

// Use the package's path basename for explicit import aliases. Local
// identifiers are syntactic matches; this scan does not load packages.
func contextFacts(set *token.FileSet, tree *ast.File, roles []customRole) []contextFact {
	aliases := map[string]string{}
	for _, imp := range tree.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(p)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		aliases[name] = path.Base(p)
	}
	nameOf := func(expr ast.Expr) string {
		switch x := ast.Unparen(expr).(type) {
		case *ast.Ident:
			return x.Name
		case *ast.SelectorExpr:
			if q, ok := x.X.(*ast.Ident); ok {
				prefix := q.Name
				if a := aliases[prefix]; a != "" {
					prefix = a
				}
				return prefix + "." + x.Sel.Name
			}
		}
		return ""
	}
	facts := stateFacts(set, tree, roles, nameOf)
	ast.Inspect(tree, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if len(x.Lhs) != 2 || len(x.Rhs) != 1 || nameOf(x.Lhs[1]) != "_" || nameOf(x.Lhs[0]) == "_" {
				break
			}
			if read := uncheckedContext(ast.Unparen(x.Rhs[0])); read != "" {
				facts = append(facts, contextFact{Line: set.PositionFor(x.Pos(), false).Line, Read: read})
			}
		case *ast.CallExpr:
			name := nameOf(x.Fun)
			if name == "" {
				break
			}
			var fact contextFact
			if name == "context.WithValue" && len(x.Args) == 3 {
				key := ast.Unparen(x.Args[1])
				if lit, ok := key.(*ast.CompositeLit); ok && len(lit.Elts) == 0 && lit.Type != nil {
					key = lit.Type
				}
				fact.Key = nameOf(key)
				if lit, ok := key.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if k, err := strconv.Unquote(lit.Value); err == nil && token.IsIdentifier(k) {
						fact.Key = k
					}
				}
			}
			for _, role := range roles {
				if containsStr(role.writers, name) {
					fact.Writer = name
					break
				}
			}
			if fact.Key != "" || fact.Writer != "" {
				fact.Line = set.PositionFor(x.Pos(), false).Line
				facts = append(facts, fact)
			}
		}
		return true
	})
	return facts
}

func uncheckedContext(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.CallExpr:
		if name := calleeName(x); len(x.Args) > 0 && strings.HasSuffix(name, "FromContext") {
			return name
		}
	case *ast.TypeAssertExpr:
		if call, ok := x.X.(*ast.CallExpr); ok && len(call.Args) == 1 && calleeName(call) == "Value" {
			if _, ok := call.Fun.(*ast.SelectorExpr); ok {
				return "Value"
			}
		}
	}
	return ""
}

// Match owners at report time so an owner change also checks cached files.
func contextItems(files []string, entries map[string]*fileEntry, reg Concepts) []Item {
	var out []Item
	seen := map[string]int{}
	first := map[string]string{}
	for _, file := range files {
		for _, fact := range entries[file].ContextFacts {
			emit := func(kind Kind, text string) {
				out = append(out, Item{Kind: kind, Key: string(kind) + "\x00" + file + "\x00" + digest(text), File: file, Line: fact.Line, Lines: 1, Text: text})
			}
			if fact.Read != "" {
				emit(KindContextRisk, fact.Read+" discards lookup status; check for a missing value before storing or sending it")
				continue
			}
			if fact.Key != "" {
				if prev := first[fact.Key]; prev != "" {
					emit(KindContextRisk, fmt.Sprintf("multiple writers for %s (also %s); check which callers supply it", fact.Key, prev))
				} else {
					first[fact.Key] = fmt.Sprintf("%s:%d", file, fact.Line)
				}
			}
			for _, r := range reg.Roles {
				if r.Draft || owns(r.Owner, "", []string{file}) {
					continue
				}
				if what := r.claims(fact); what != "" {
					text := fmt.Sprintf("%s: %s only in %s", r.Name, what, r.Owner)
					// Each site is an item of its own, so one that is fixed
					// or added shows.
					seen[file+text]++
					if n := seen[file+text]; n > 1 {
						text += fmt.Sprintf(" (site %d in this file)", n)
					}
					emit(KindInvariant, text)
				}
			}
		}
	}
	return out
}
