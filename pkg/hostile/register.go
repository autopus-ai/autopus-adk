package hostile

import (
	"go/ast"
	"go/token"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// funcWalk reads one function body: what it refers to, the command it
// builds, and the subcommands it registers however they reach AddCommand:
// a constructor call, a variable assigned from one, a literal built in
// place, or a constructor wrapped in another call.
type funcWalk struct {
	g       *graph
	fset    *token.FileSet
	info    *fn
	imports map[string]string
	vars    map[string][]string        // variable -> the function keys it was assigned from
	lits    map[*ast.CompositeLit]bool // subcommand literals walked on their own
	params  []string                   // the function's parameter names
}

func (w *funcWalk) visit(n ast.Node) bool {
	info := w.info
	switch n := n.(type) {
	case *ast.Ident:
		info.refs = append(info.refs, info.dir+"."+n.Name)
	case *ast.SelectorExpr:
		if x, ok := n.X.(*ast.Ident); ok && w.imports[x.Name] != "" && w.imports[x.Name] != cobraImport {
			info.refs = append(info.refs, w.imports[x.Name]+"."+n.Sel.Name)
		} else {
			info.refs = append(info.refs, info.dir+".#"+n.Sel.Name)
		}
	case *ast.AssignStmt:
		for i, lhs := range n.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok || i >= len(n.Rhs) {
				continue
			}
			if lit := w.cobraLit(n.Rhs[i]); lit != nil && info.use != "" {
				w.vars[id.Name] = []string{w.subcommand(lit)}
			} else if lit != nil {
				w.setUse(lit)
				w.vars[id.Name] = []string{info.key}
			} else {
				w.vars[id.Name] = w.callees(n.Rhs[i])
			}
		}
	case *ast.CompositeLit:
		if w.lits[n] {
			return false // a subcommand: its refs are its own
		}
		if info.use == "" && info.param == 0 && w.cobraLit(n) != nil {
			w.setUse(n)
		}
	case *ast.CallExpr:
		if k := w.instance(n); k != "" {
			info.refs = append(info.refs, k)
		}
		w.call(n)
	}
	return true
}

func (w *funcWalk) call(n *ast.CallExpr) {
	sel, ok := n.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	switch sel.Sel.Name {
	case "AddCommand":
		for _, a := range n.Args {
			switch a := a.(type) {
			case *ast.Ident:
				w.info.children = append(w.info.children, w.vars[a.Name]...)
			default:
				if lit := w.cobraLit(a); lit != nil {
					w.info.children = append(w.info.children, w.subcommand(lit))
				} else {
					w.info.children = append(w.info.children, w.callees(a)...)
				}
			}
		}
	case "BoolVar", "BoolVarP", "Bool", "BoolP", "StringVar", "StringVarP", "IntVar", "DurationVar":
		target := w.info
		if keys := w.vars[receiver(sel.X)]; len(keys) == 1 && w.g.funcs[keys[0]] != nil {
			target = w.g.funcs[keys[0]] // listCmd.Flags().BoolVar(...) belongs to listCmd
		}
		for _, a := range n.Args {
			if lit, ok := a.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				name, _ := strconv.Unquote(lit.Value)
				target.flags = append(target.flags, name)
				break
			}
		}
	}
}

// receiver is the variable at the start of x.Flags() or x.PersistentFlags().
func receiver(x ast.Expr) string {
	for {
		switch e := x.(type) {
		case *ast.CallExpr:
			x = e.Fun
		case *ast.SelectorExpr:
			x = e.X
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}

// cobraLit returns the cobra.Command literal e is or points to.
func (w *funcWalk) cobraLit(e ast.Expr) *ast.CompositeLit {
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = u.X
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	sel, ok := lit.Type.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Command" {
		return nil
	}
	if x, ok := sel.X.(*ast.Ident); ok && w.imports[x.Name] == cobraImport {
		return lit
	}
	return nil
}

// subcommand records a command literal built inside this function as a
// function of its own, so its Use, RunE and lines are its, not the parent's.
func (w *funcWalk) subcommand(lit *ast.CompositeLit) string {
	start, end := w.fset.Position(lit.Pos()).Line, w.fset.Position(lit.End()).Line
	key := w.info.key + "#" + strconv.Itoa(start)
	if w.g.funcs[key] == nil {
		sub := &fn{key: key, dir: w.info.dir, file: w.info.file, start: start, end: end, use: useOf(lit)}
		w.g.funcs[key] = sub
		inner := &funcWalk{g: w.g, fset: w.fset, info: sub, imports: w.imports, vars: map[string][]string{}, lits: map[*ast.CompositeLit]bool{}}
		for _, e := range lit.Elts {
			ast.Inspect(e, inner.visit)
		}
		w.info.holes = append(w.info.holes, [2]int{start, end})
	}
	w.lits[lit] = true
	return key
}

// callees are the module functions called anywhere in e: a constructor,
// and any wrapper around it. A call with string literals is kept as an
// instance reference (see resolveInstances).
func (w *funcWalk) callees(e ast.Expr) []string {
	var keys []string
	ast.Inspect(e, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			k := w.instance(call)
			if k == "" {
				k = calleeKey(w.info.dir, w.imports, call.Fun)
			}
			if k != "" && !slices.Contains(keys, k) {
				keys = append(keys, k)
			}
		}
		return true
	})
	return keys
}

// setUse takes the command's name from its literal, or notes which string
// parameter supplies it.
func (w *funcWalk) setUse(lit *ast.CompositeLit) {
	if w.info.use = useOf(lit); w.info.use != "" {
		return
	}
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if k, isIdent := kv.Key.(*ast.Ident); !ok || !isIdent || k.Name != "Use" {
			continue
		}
		v := kv.Value
		if b, ok := v.(*ast.BinaryExpr); ok && b.Op == token.ADD {
			v = b.X // action + " CHK-NNN"
		}
		if id, ok := v.(*ast.Ident); ok {
			w.info.param = slices.Index(w.params, id.Name) + 1
		}
	}
}

// instance encodes a call with string literal arguments as
// "key\x00arg1\x00arg2..." (non-literals empty), or "" when it has none.
func (w *funcWalk) instance(call *ast.CallExpr) string {
	k := calleeKey(w.info.dir, w.imports, call.Fun)
	if k == "" {
		return ""
	}
	args, any := make([]string, len(call.Args)), false
	for i, a := range call.Args {
		if lit, ok := a.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			args[i], _ = strconv.Unquote(lit.Value)
			any = true
		}
	}
	if !any {
		return ""
	}
	return k + "\x00" + strings.Join(args, "\x00")
}

// resolveInstances turns instance references into commands: a call of a
// parametric constructor with its name as a literal is a command named by
// that literal (a copy of the constructor); any other is the plain key.
func (g *graph) resolveInstances() {
	resolve := func(ref string) string {
		k, rest, ok := strings.Cut(ref, "\x00")
		if !ok {
			return ref
		}
		base, args := g.funcs[k], strings.Split(rest, "\x00")
		if base == nil || base.param == 0 || base.param > len(args) || len(strings.Fields(args[base.param-1])) == 0 {
			return k
		}
		name := strings.Fields(args[base.param-1])[0]
		key := k + "(" + name + ")"
		if g.funcs[key] == nil {
			inst := *base
			inst.key, inst.use, inst.param = key, name, 0
			g.funcs[key] = &inst
		}
		return key
	}
	for _, f := range slices.Collect(maps.Values(g.funcs)) {
		for i, c := range f.children {
			f.children[i] = resolve(c)
		}
		for i, r := range f.refs {
			f.refs[i] = resolve(r)
		}
	}
}

// paramNames lists a function's parameter names in order.
func paramNames(ft *ast.FuncType) []string {
	var names []string
	for _, f := range ft.Params.List {
		if len(f.Names) == 0 {
			names = append(names, "_")
		}
		for _, n := range f.Names {
			names = append(names, n.Name)
		}
	}
	return names
}

// expandAliases replaces a child that builds no command itself (a
// wrapper, or newX() returning newXWith(deps)) by the command
// constructors it calls.
func (g *graph) expandAliases() {
	for _, f := range g.funcs {
		var out []string
		for _, k := range f.children {
			out = g.constructors(k, out, 0)
		}
		f.children = out
	}
}

// constructors appends the command constructors k stands for: k itself,
// or, through functions that build none (newStatusCmd() returning
// newStatusCmdWithDeps(...) returning newStatusCmdWith(...)), the ones
// they call.
func (g *graph) constructors(k string, out []string, depth int) []string {
	c := g.funcs[k]
	switch {
	case c == nil || depth > 3:
		return out
	case c.use != "":
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
		return out
	}
	for _, r := range c.refs {
		if t := g.funcs[r]; t != nil && r != k && (t.use != "" || len(t.refs) > 0) {
			out = g.constructors(r, out, depth+1)
		}
	}
	return out
}

// adoptHelperChildren gives the commands that call a registration helper
// (a function with no command of its own that calls AddCommand on a
// parameter, such as addWorkerSubcommands(cmd)) the children it adds.
func (g *graph) adoptHelperChildren() {
	for range 2 { // a helper calling a helper
		for _, h := range g.funcs {
			if h.use != "" || len(h.children) == 0 {
				continue
			}
			for _, c := range g.funcs {
				if c.use != "" && slices.Contains(c.refs, h.key) {
					for _, k := range h.children {
						if !slices.Contains(c.children, k) {
							c.children = append(c.children, k)
						}
					}
				}
			}
		}
	}
}
