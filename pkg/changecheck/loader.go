package changecheck

import (
	"context"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// loader type-checks single packages of a repository without go list or a
// build: imports from the repository's own modules are read from source,
// declarations only; every other import is an empty package. A type that
// needs one of those stays invalid, and nothing is concluded from it.
type loader struct {
	root    string
	fset    *token.FileSet
	files   map[string]*ast.File
	modules map[string]string // module path -> directory
	pkgs    map[string]*types.Package
	dirs    map[*types.Package]string
	current *types.Package
}

func newLoader(ctx context.Context, root string) *loader {
	l := &loader{root: root, fset: token.NewFileSet(), files: map[string]*ast.File{}, modules: map[string]string{},
		pkgs: map[string]*types.Package{}, dirs: map[*types.Package]string{}}
	cmd := exec.CommandContext(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "go.mod", "*/go.mod")
	cmd.Dir = root
	out, _ := cmd.Output()
	for _, f := range strings.Split(string(out), "\x00") {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if f == "" || err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == "module" {
				l.modules[strings.Trim(fields[1], "\"`")] = path.Dir(f)
				break
			}
		}
	}
	return l
}

func (l *loader) line(p token.Pos) int    { return l.fset.Position(p).Line }
func (l *loader) name(p token.Pos) string { return l.fset.Position(p).Filename }

// parse reads one file, by its path in the repository; nil when it cannot.
func (l *loader) parse(file string) *ast.File {
	if f, ok := l.files[file]; ok {
		return f
	}
	l.files[file] = nil
	src, err := os.ReadFile(filepath.Join(l.root, filepath.FromSlash(file)))
	if err != nil {
		return nil
	}
	f, err := parser.ParseFile(l.fset, file, src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil
	}
	l.files[file] = f
	return f
}

// comments maps a line to the comment text on it.
func (l *loader) comments(f *ast.File) map[int]string {
	out := map[int]string{}
	for _, g := range f.Comments {
		for _, c := range g.List {
			out[l.line(c.Pos())] += c.Text
		}
	}
	return out
}

// sources parses the non-test files of a directory this machine builds.
func (l *loader) sources(dir string) []*ast.File {
	entries, err := os.ReadDir(filepath.Join(l.root, filepath.FromSlash(dir)))
	if err != nil {
		return nil
	}
	var out []*ast.File
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if ok, err := build.Default.MatchFile(filepath.Join(l.root, filepath.FromSlash(dir)), name); err != nil || !ok {
			continue
		}
		if f := l.parse(path.Join(dir, name)); f != nil && (len(out) == 0 || out[0].Name.Name == f.Name.Name) {
			out = append(out, f)
		}
	}
	return out
}

func (l *loader) config(bodies bool) types.Config {
	return types.Config{Importer: l, Error: func(error) {}, IgnoreFuncBodies: !bodies, FakeImportC: true, DisableUnusedImportCheck: true}
}

// Import resolves an import: from the repository's source, or empty.
func (l *loader) Import(name string) (*types.Package, error) {
	if p := l.pkgs[name]; p != nil {
		return p, nil
	}
	empty := types.NewPackage(name, path.Base(name))
	empty.MarkComplete()
	l.pkgs[name] = empty // also breaks a cycle
	dir, ok := l.dirOf(name)
	if !ok {
		return empty, nil
	}
	files := l.sources(dir)
	if len(files) == 0 {
		return empty, nil
	}
	conf := l.config(false)
	p, _ := conf.Check(name, l.fset, files, nil)
	if p == nil {
		return empty, nil
	}
	p.MarkComplete()
	l.pkgs[name], l.dirs[p] = p, dir
	return p, nil
}

// dirOf finds the repository directory of an import path, by the longest
// module path that holds it.
func (l *loader) dirOf(name string) (string, bool) {
	best := ""
	for m := range l.modules {
		if (name == m || strings.HasPrefix(name, m+"/")) && len(m) > len(best) {
			best = m
		}
	}
	if best == "" {
		return "", false
	}
	return path.Join(l.modules[best], strings.TrimPrefix(name, best)), true
}

// check type-checks one directory with its function bodies.
func (l *loader) check(dir string) ([]*ast.File, *types.Info) {
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	files := l.sources(dir)
	if len(files) == 0 {
		return nil, info
	}
	conf := l.config(true)
	p, _ := conf.Check(l.importPath(dir), l.fset, files, info)
	l.current = p
	if p != nil {
		l.dirs[p] = dir
	}
	return files, info
}

func (l *loader) importPath(dir string) string {
	best, at := "", ""
	paths := make([]string, 0, len(l.modules))
	for m := range l.modules {
		paths = append(paths, m)
	}
	slices.Sort(paths)
	for _, m := range paths {
		d := l.modules[m]
		if (d == "." || dir == d || strings.HasPrefix(dir, d+"/")) && (best == "" || len(d) > len(at) || at == ".") {
			best, at = m, d
		}
	}
	if at == "." {
		return path.Join(best, dir)
	}
	return path.Join(best, strings.TrimPrefix(dir, at))
}

// typeKey names a type as grownStructs does.
func (l *loader) typeKey(t *types.Named) string {
	return l.dirs[t.Obj().Pkg()] + "." + t.Obj().Name()
}
