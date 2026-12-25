package debt

import (
	"context"
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var tableColumn = regexp.MustCompile(`^[A-Za-z_]\w*\.[A-Za-z_]\w*$`)

// claims says what of a fact the role reserves for its owner, or "".
func (r Concept) claims(f contextFact) string {
	switch {
	case f.Key != "" && containsStr(r.Match.ContextKeys, f.Key):
		return "write context key " + f.Key
	case f.Writer != "" && containsStr(r.Match.Writers, f.Writer):
		return "call " + f.Writer
	case f.State != "" && containsStr(r.Match.States, f.State) && f.Judged:
		return "decide on " + f.State
	case f.State != "" && containsStr(r.Match.States, f.State):
		return "set " + f.State
	case f.Column != "" && containsStr(r.Match.Columns, f.Column):
		return "update " + f.Column
	}
	return ""
}

// stateFacts finds the uses of the declared state constants and the SQL
// updates of the declared columns. nameOf names an identifier or selector
// as the registry writes it.
func stateFacts(set *token.FileSet, tree *ast.File, roles []customRole, nameOf func(ast.Expr) string) []contextFact {
	var states, columns []string
	for _, r := range roles {
		states, columns = append(states, r.states...), append(columns, r.columns...)
	}
	if len(states)+len(columns) == 0 {
		return nil
	}
	var out []contextFact
	line := func(n ast.Node) int { return set.PositionFor(n.Pos(), false).Line }
	// Inside its own package, or through a dot import, model.Name is Name.
	bare := map[string]string{}
	inside := []string{tree.Name.Name}
	for _, imp := range tree.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && imp.Name != nil && imp.Name.Name == "." {
			inside = append(inside, path.Base(p))
		}
	}
	for _, s := range states {
		prefix, name, ok := strings.Cut(s, ".")
		if !ok {
			bare[s] = s
		} else if slices.Contains(inside, prefix) {
			bare[name] = s
		}
	}
	shadowed := localNames(tree, bare)
	judged := map[ast.Expr]bool{}
	declared := map[*ast.Ident]bool{}
	joined := map[ast.Expr]bool{}
	ast.Inspect(tree, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ValueSpec:
			for _, id := range x.Names {
				declared[id] = true
			}
		case *ast.KeyValueExpr:
			if id, ok := x.Key.(*ast.Ident); ok {
				declared[id] = true // a field name, not a use of the constant
			}
		case *ast.CaseClause:
			for _, e := range x.List {
				judged[ast.Unparen(e)] = true
			}
		case *ast.BinaryExpr:
			if x.Op == token.EQL || x.Op == token.NEQ {
				judged[ast.Unparen(x.X)], judged[ast.Unparen(x.Y)] = true, true
			}
			if x.Op == token.ADD && !joined[x] {
				for _, c := range updatedColumns(literalText(x, joined), columns) {
					out = append(out, contextFact{Line: line(x), Column: c})
				}
			}
		case *ast.BasicLit:
			if x.Kind == token.STRING && !joined[x] {
				for _, c := range updatedColumns(literalText(x, joined), columns) {
					out = append(out, contextFact{Line: line(x), Column: c})
				}
			}
		case *ast.SelectorExpr:
			if name := nameOf(x); containsStr(states, name) {
				out = append(out, contextFact{Line: line(x), State: name, Judged: judged[x]})
				return false
			}
			declared[x.Sel] = true // pkg.Name is not the bare Name
		case *ast.Ident:
			if state := bare[x.Name]; state != "" && !declared[x] && !shadowed(x) {
				out = append(out, contextFact{Line: line(x), State: state, Judged: judged[x]})
			}
		}
		return true
	})
	return out
}

// localNames reports an identifier that a function declares for itself: a
// parameter or variable spelled like a reserved constant.
func localNames(tree *ast.File, names map[string]string) func(*ast.Ident) bool {
	type span struct {
		from, to token.Pos
		name     string
	}
	var spans []span
	for _, d := range tree.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		local := func(e ast.Expr) {
			if id, ok := e.(*ast.Ident); ok && names[id.Name] != "" {
				spans = append(spans, span{fn.Pos(), fn.End(), id.Name})
			}
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Field:
				for _, id := range x.Names {
					local(id)
				}
			case *ast.ValueSpec:
				for _, id := range x.Names {
					local(id)
				}
			case *ast.AssignStmt:
				for _, e := range x.Lhs {
					if x.Tok == token.DEFINE {
						local(e)
					}
				}
			case *ast.RangeStmt:
				if x.Tok == token.DEFINE {
					local(x.Key)
					local(x.Value)
				}
			}
			return true
		})
	}
	return func(id *ast.Ident) bool {
		return slices.ContainsFunc(spans, func(s span) bool { return s.name == id.Name && s.from <= id.Pos() && id.Pos() < s.to })
	}
}

// literalText joins the string literals of a + chain; anything else in it
// stands for a name. The parts are marked so they are not read again.
func literalText(e ast.Expr, joined map[ast.Expr]bool) string {
	joined[e] = true
	switch x := ast.Unparen(e).(type) {
	case *ast.BasicLit:
		joined[x] = true
		if s, err := strconv.Unquote(x.Value); err == nil && x.Kind == token.STRING {
			return s
		}
	case *ast.BinaryExpr:
		joined[x] = true
		return literalText(x.X, joined) + literalText(x.Y, joined)
	}
	return "%s"
}

// OwnerSite is one place that does what a confirmed role reserves for its
// owner.
type OwnerSite struct {
	Role  string `json:"role"`
	Owner string `json:"owner"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	What  string `json:"what"`
	// Inside marks a site in the owner itself.
	Inside bool `json:"inside"`
}

// OwnerSites lists every place of the work tree that does what a confirmed
// role reserves, the owner's own included. Run on a merged tree it shows
// the paths the other branch brought.
func OwnerSites(ctx context.Context, root string) ([]OwnerSite, error) {
	x, files, reg, regErr, err := openIndex(ctx, root, time.Time{})
	if err != nil {
		return nil, err
	}
	if regErr != nil {
		return nil, regErr
	}
	x.save(root)
	out := []OwnerSite{}
	for _, r := range reg.Roles {
		if r.Draft {
			continue
		}
		for _, f := range files {
			for _, fact := range x.Files[f].ContextFacts {
				if what := r.claims(fact); what != "" {
					out = append(out, OwnerSite{Role: r.Name, Owner: r.Owner, File: f, Line: fact.Line, What: what,
						Inside: owns(r.Owner, "", []string{f})})
				}
			}
		}
	}
	return out, nil
}
