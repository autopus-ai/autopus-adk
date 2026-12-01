// Package hostile runs the commands a change touched in environments that
// differ from the developer's checkout (a shallow clone, a linked worktree,
// a path through a symlink, no gh on PATH, an empty HOME, no network) and
// reports where the result differs from the normal checkout.
package hostile

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

const cobraImport = "github.com/spf13/cobra"

// fn is one top-level function or method of the module.
type fn struct {
	key, dir, file string
	start, end     int
	refs           []string // keys of the functions it names or calls
	use            string   // first word of the cobra.Command Use it builds
	children       []string // keys passed to AddCommand
	flags          []string // flag names it declares
}

// graph is the module's functions, by key: "dir.Name" for a function,
// "dir.#Name@file:line" for a method. A method is referred to as
// "dir.#Name" (no type information), which methods lists every match of.
type graph struct {
	module  string
	funcs   map[string]*fn
	methods map[string][]string
	// mains maps each main package's dir to the module dirs it imports.
	mains map[string][]string
}

// skipDir reports directories never scanned: hidden, vendored, fixtures.
func skipDir(name string) bool {
	return name != "." && (strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata" || name == "node_modules")
}

// load parses every non-test Go file of the module under root.
func load(root string) *graph {
	g := &graph{module: moduleOf(root), funcs: map[string]*fn{}, methods: map[string][]string{}, mains: map[string][]string{}}
	fset := token.NewFileSet()
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != root && skipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err == nil {
			g.addFile(fset, rel, f)
		}
		return nil
	})
	return g
}

func moduleOf(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`)
		}
	}
	return ""
}

// addFile records the functions of one file and what each refers to.
func (g *graph) addFile(fset *token.FileSet, rel string, f *ast.File) {
	dir := path.Dir(rel)
	imports := map[string]string{} // local name -> module-relative dir, or cobraImport
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		name := path.Base(p)
		if im.Name != nil {
			name = im.Name.Name
		}
		switch {
		case p == cobraImport:
			imports[name] = cobraImport
		case g.module != "" && (p == g.module || strings.HasPrefix(p, g.module+"/")):
			imports[name] = strings.TrimPrefix(strings.TrimPrefix(p, g.module), "/")
			if imports[name] == "" {
				imports[name] = "."
			}
		}
	}
	if f.Name.Name == "main" {
		g.mains[dir] = append(g.mains[dir], dir)
		for _, d := range imports {
			g.mains[dir] = append(g.mains[dir], d)
		}
	}
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.FuncDecl)
		if !ok || d.Body == nil {
			continue
		}
		start := fset.Position(d.Pos()).Line
		key := dir + "." + d.Name.Name
		if d.Recv != nil {
			ref := dir + ".#" + d.Name.Name
			key = ref + "@" + rel + ":" + strconv.Itoa(start)
			g.methods[ref] = append(g.methods[ref], key)
		}
		info := &fn{key: key, dir: dir, file: rel, start: start, end: fset.Position(d.End()).Line}
		ast.Inspect(d.Body, func(n ast.Node) bool { g.inspect(info, imports, n); return true })
		g.funcs[key] = info
	}
}

func (g *graph) inspect(info *fn, imports map[string]string, n ast.Node) {
	switch n := n.(type) {
	case *ast.Ident:
		info.refs = append(info.refs, info.dir+"."+n.Name)
	case *ast.SelectorExpr:
		if x, ok := n.X.(*ast.Ident); ok && imports[x.Name] != "" && imports[x.Name] != cobraImport {
			info.refs = append(info.refs, imports[x.Name]+"."+n.Sel.Name)
		} else {
			info.refs = append(info.refs, info.dir+".#"+n.Sel.Name)
		}
	case *ast.CompositeLit:
		if sel, ok := n.Type.(*ast.SelectorExpr); ok && sel.Sel.Name == "Command" && info.use == "" {
			if x, ok := sel.X.(*ast.Ident); ok && imports[x.Name] == cobraImport {
				info.use = useOf(n)
			}
		}
	case *ast.CallExpr:
		sel, ok := n.Fun.(*ast.SelectorExpr)
		if !ok {
			return
		}
		switch sel.Sel.Name {
		case "AddCommand":
			for _, a := range n.Args {
				if call, ok := a.(*ast.CallExpr); ok {
					info.children = append(info.children, calleeKey(info.dir, imports, call.Fun))
				}
			}
		case "BoolVar", "BoolVarP", "Bool", "BoolP", "StringVar", "StringVarP", "IntVar", "DurationVar":
			for _, a := range n.Args {
				if lit, ok := a.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					name, _ := strconv.Unquote(lit.Value)
					info.flags = append(info.flags, name)
					break
				}
			}
		}
	}
}

func calleeKey(dir string, imports map[string]string, fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		return dir + "." + f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok && imports[x.Name] != "" {
			return imports[x.Name] + "." + f.Sel.Name
		}
	}
	return ""
}

func useOf(lit *ast.CompositeLit) string {
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if k, isIdent := kv.Key.(*ast.Ident); !isIdent || k.Name != "Use" {
			continue
		}
		if v, ok := kv.Value.(*ast.BasicLit); ok && v.Kind == token.STRING {
			s, _ := strconv.Unquote(v.Value)
			if fields := strings.Fields(s); len(fields) > 0 {
				return fields[0]
			}
		}
	}
	return ""
}

// touchedFuncs are the functions with a changed line.
func (g *graph) touchedFuncs(added verifygate.Added) map[string]bool {
	out := map[string]bool{}
	for key, f := range g.funcs {
		if added.Touches(f.file, f.start, f.end) {
			out[key] = true
		}
	}
	return out
}

// reach returns how many calls away from the command built by start the
// nearest touched function is (0: the constructor itself), or -1. The
// subcommands it adds are not followed: their own change touches them, not
// their parent.
func (g *graph) reach(start string, touched map[string]bool) int {
	dist := map[string]int{start: 0}
	queue := []string{start}
	for len(queue) > 0 && len(dist) < maxReach {
		k := queue[0]
		queue = queue[1:]
		if touched[k] {
			return dist[k]
		}
		f := g.funcs[k]
		if f == nil {
			continue
		}
		for _, ref := range f.refs {
			for _, r := range append([]string{ref}, g.methods[ref]...) {
				if c := g.funcs[r]; c != nil && c.use == "" && !slices.Contains(f.children, r) {
					if _, seen := dist[r]; !seen {
						dist[r] = dist[k] + 1
						queue = append(queue, r)
					}
				}
			}
		}
	}
	return -1
}

// maxReach bounds the functions one reachability walk visits.
const maxReach = 20000

// mainFor is the main package that builds the CLI whose root command lives
// in rootDir: rootDir itself when it is a main package, else the first
// main package (by path) importing it.
func (g *graph) mainFor(rootDir string) string {
	for _, dir := range slices.Sorted(maps.Keys(g.mains)) {
		if slices.Contains(g.mains[dir], rootDir) {
			return dir
		}
	}
	return ""
}
