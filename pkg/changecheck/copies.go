package changecheck

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// minCopied is how many fields a literal takes from one value of its own
// type before it reads as a copy of it.
const minCopied = 2

var allowCopy = regexp.MustCompile(`autopus:allow\s+partial-copy\s+\S`)

// partialCopies finds T{A: r.A, B: r.B} where r is a T too and a field of T
// is left out: the ones the change wrote, and the older ones that lack a
// field the change added to T.
func partialCopies(ctx context.Context, root, base string, added verifygate.Added) ([]debt.Item, error) {
	l := newLoader(ctx, root)
	grown := grownStructs(ctx, root, base, added)
	dirs := map[string]bool{}
	for _, f := range added.Files() {
		if goProduct(root, f) && l.looksLikeCopy(f, func(from, to int) bool { return added.Touches(f, from, to) }) {
			dirs[path.Dir(f)] = true
		}
	}
	for _, f := range literalFiles(ctx, root, grown) {
		if goProduct(root, f) && l.looksLikeCopy(f, nil) {
			dirs[path.Dir(f)] = true
		}
	}
	var out []debt.Item
	for _, dir := range sortedKeys(dirs) {
		if err := ctx.Err(); err != nil {
			return out, fmt.Errorf("partial copies were not judged in every package: %w", err)
		}
		for _, c := range l.copies(dir) {
			missing := c.missing
			if !added.Touches(c.file, c.from, c.to) {
				missing = slices.DeleteFunc(slices.Clone(missing), func(f string) bool { return !grown[c.typ][f] })
			}
			if len(missing) == 0 || c.allowed {
				continue
			}
			out = append(out, item(debt.KindPartialCopy, c.file, c.from,
				fmt.Sprintf("copies %s from %s without %s", c.name, c.source, strings.Join(missing, ", ")), c.fn+"\x00"+c.name))
		}
	}
	return out, nil
}

func goProduct(root, f string) bool {
	return strings.HasSuffix(f, ".go") && verifygate.IsProductSource(root, f)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// copyLit is one literal that copies a value of its own type.
type copyLit struct {
	file, fn, typ, name, source string
	from, to                    int
	missing                     []string
	allowed                     bool
}

// takenFrom is the value whose field of the same name an element holds,
// directly (F: r.F) or through a call (F: maps.Clone(r.F)).
func takenFrom(kv *ast.KeyValueExpr) ast.Expr {
	key, ok := kv.Key.(*ast.Ident)
	if !ok {
		return nil
	}
	var from ast.Expr
	ast.Inspect(kv.Value, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && from == nil && sel.Sel.Name == key.Name {
			from = sel.X
		}
		return from == nil
	})
	return from
}

// looksLikeCopy is the cheap test before types are worked out: a literal
// that takes two fields of the same name from one value.
func (l *loader) looksLikeCopy(file string, touched func(from, to int) bool) bool {
	f := l.parse(file)
	if f == nil {
		return false
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok || found {
			return !found
		}
		seen := map[string]int{}
		for _, e := range lit.Elts {
			if kv, ok := e.(*ast.KeyValueExpr); ok {
				if from := takenFrom(kv); from != nil {
					seen[types.ExprString(from)]++
				}
			}
		}
		for _, n := range seen {
			if n >= minCopied && (touched == nil || touched(l.line(lit.Pos()), l.line(lit.End()))) {
				found = true
			}
		}
		return !found
	})
	return found
}

// copies finds the partial copies of one package's product files.
func (l *loader) copies(dir string) []copyLit {
	files, info := l.check(dir)
	var out []copyLit
	for _, f := range files {
		name := l.name(f.Pos())
		if !goProduct(l.root, name) {
			continue
		}
		lines := l.comments(f)
		for _, d := range f.Decls {
			fn := ""
			if decl, ok := d.(*ast.FuncDecl); ok {
				fn = decl.Name.Name
			}
			ast.Inspect(d, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				c, ok := l.partial(lit, info, d)
				if !ok {
					return true
				}
				c.file, c.fn, c.from, c.to = name, fn, l.line(lit.Pos()), l.line(lit.End())
				for i := c.from - 1; i <= c.to; i++ {
					c.allowed = c.allowed || allowCopy.MatchString(lines[i])
				}
				out = append(out, c)
				return true
			})
		}
	}
	return out
}

func deref(t types.Type) types.Type {
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

func (l *loader) partial(lit *ast.CompositeLit, info *types.Info, in ast.Node) (copyLit, bool) {
	tv, ok := info.Types[lit]
	if !ok {
		return copyLit{}, false
	}
	named, ok := types.Unalias(deref(tv.Type)).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return copyLit{}, false
	}
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return copyLit{}, false
	}
	set, copied := map[string]bool{}, map[string]int{}
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			return copyLit{}, false // positional: the compiler counts the fields
		}
		if id, ok := kv.Key.(*ast.Ident); ok {
			set[id.Name] = true
		}
		if from := takenFrom(kv); from != nil {
			if ft, ok := info.Types[from]; ok && ft.Type != nil && types.Identical(deref(ft.Type), named) {
				copied[types.ExprString(from)]++
			}
		}
	}
	source := ""
	for from, n := range copied {
		if n >= minCopied && (source == "" || n > copied[source] || n == copied[source] && from < source) {
			source = from
		}
	}
	if source == "" {
		return copyLit{}, false
	}
	for f := range assignedLater(lit, in) {
		set[f] = true
	}
	samePkg := named.Obj().Pkg() == l.current
	var missing []string
	for i := range st.NumFields() {
		f := st.Field(i)
		if !set[f.Name()] && f.Name() != "_" && (f.Exported() || samePkg) && !isLock(f.Name()) {
			missing = append(missing, f.Name())
		}
	}
	if len(missing) == 0 {
		return copyLit{}, false
	}
	return copyLit{typ: l.typeKey(named), name: named.Obj().Name(), source: source, missing: missing}, true
}

// isLock is a field that must not be copied; the standard library is not
// loaded, so its name is all there is.
func isLock(name string) bool {
	switch strings.ToLower(name) {
	case "mu", "mutex", "lock", "once", "wg", "nocopy":
		return true
	}
	return strings.HasSuffix(name, "Mu") || strings.HasSuffix(name, "Mutex")
}

// assignedLater are the fields set on the variable the literal is bound to
// (out := T{…}; out.F = …), anywhere in the same declaration. A variable
// handed on by address may be filled anywhere, so its fields count as set
// only when named here.
func assignedLater(lit *ast.CompositeLit, in ast.Node) map[string]bool {
	name := ""
	is := func(e ast.Expr) bool {
		if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
			e = u.X
		}
		return e == ast.Expr(lit)
	}
	ast.Inspect(in, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, r := range x.Rhs {
				if is(r) && len(x.Lhs) == len(x.Rhs) {
					name = types.ExprString(x.Lhs[i])
				}
			}
		case *ast.ValueSpec:
			for i, v := range x.Values {
				if is(v) && i < len(x.Names) {
					name = x.Names[i].Name
				}
			}
		}
		return true
	})
	out := map[string]bool{}
	if name == "" {
		return out
	}
	ast.Inspect(in, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Pos() < lit.End() {
			return true
		}
		for _, lhs := range as.Lhs {
			for { // out.F[k] = v and out.F.G = v set part of F
				if ix, ok := lhs.(*ast.IndexExpr); ok {
					lhs = ix.X
					continue
				}
				sel, ok := lhs.(*ast.SelectorExpr)
				if !ok {
					break
				}
				if types.ExprString(sel.X) == name {
					out[sel.Sel.Name] = true
				}
				lhs = sel.X
			}
		}
		return true
	})
	return out
}
