package verifygate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

func goSourcePath(f string) bool {
	return path.Ext(f) == ".go" && !strings.Contains("/"+f, "/testdata/") && !strings.HasPrefix(f, "vendor/")
}

// goSteps returns the Go steps that run first, the build and the tests the
// change edited, and the whole changed packages, which Plan runs after every
// other toolchain. A large package (one CI splits into shards) can outlast
// the budget, compiling its test binary included, so both test steps are
// BudgetBound: a failure seen in time blocks, running out of time without
// one skips instead of blocking every stop. The changed tests get at most
// half the budget, so a slow new test cannot keep the package from running;
// the whole-package step runs them again, so their share running out leaves
// nothing unchecked.
func goSteps(root string, changed []string) (first, whole []Step) {
	pkgs := goPackages(root, changed)
	if len(pkgs) == 0 && !slices.ContainsFunc(changed, func(f string) bool {
		return goSourcePath(f) && !IsTest(f)
	}) {
		return nil, nil
	}
	first = []Step{{Name: "go build", Argv: []string{"go", "build", "./..."}, Dir: root}}
	// Removing the last source of a package leaves no test target, but
	// surviving packages can still import the one that just disappeared.
	if len(pkgs) == 0 {
		return first, nil
	}
	names, testPkgs := ChangedGoTests(root, changed)
	if pattern := "^(" + strings.Join(names, "|") + ")$"; len(names) > 0 && len(pattern) <= maxRunPattern {
		first = append(first, Step{Name: "go test (changed tests)",
			Argv: append([]string{"go", "test", "-json", "-run", pattern}, testPkgs...),
			Dir:  root, GoTestJSON: true, BudgetBound: true, Share: 0.5, CoveredLater: true})
	}
	whole = []Step{{Name: "go test", Argv: append([]string{"go", "test", "-json"}, pkgs...), Dir: root,
		GoTestJSON: true, BudgetBound: true, GoPackages: importPaths(root, pkgs)}}
	return first, whole
}

// importPaths turns ./dir patterns into import paths under the module
// go.mod declares; nil when it declares none.
func importPaths(root string, patterns []string) []string {
	module := goModule(root)
	if module == "" {
		return nil
	}
	out := make([]string, 0, len(patterns))
	for _, p := range patterns {
		if p == "." {
			out = append(out, module)
		} else {
			out = append(out, module+"/"+strings.TrimPrefix(p, "./"))
		}
	}
	return out
}

// maxRunPattern bounds the -run argument: one argument may not exceed 128
// KiB on Linux and a whole command line 32 KiB on Windows. A change that
// touches more tests than fit (a module rename) skips straight to the whole
// packages, which run the same tests.
const maxRunPattern = 4096

var goTestName = regexp.MustCompile(`^Test($|[^\p{Ll}])`)

// IsGoTest recognizes a top-level test selectable by go test -run.
// Like cmd/go, distinguish TestMain(*T) from the suite hook TestMain(*M)
// by the final type name, including aliased and dot imports.
func IsGoTest(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !goTestName.MatchString(fn.Name.Name) {
		return false
	}
	if fn.Name.Name != "TestMain" {
		return true
	}
	params := fn.Type.Params.List
	if len(params) != 1 || len(params[0].Names) > 1 || fn.Type.Results.NumFields() != 0 {
		return false
	}
	ptr, ok := params[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch arg := ptr.X.(type) {
	case *ast.Ident:
		return arg.Name == "T"
	case *ast.SelectorExpr:
		return arg.Sel.Name == "T"
	}
	return false
}

// ChangedGoTests returns the top-level Test functions declared in changed
// _test.go files, and the ./dir patterns of the packages that hold them. A file that does not
// parse contributes nothing; the whole-package step still compiles it.
func ChangedGoTests(root string, changed []string) ([]string, []string) {
	var names, pkgs []string
	fset := token.NewFileSet()
	for _, f := range changed {
		if !strings.HasSuffix(f, "_test.go") || strings.Contains("/"+f, "/testdata/") || strings.HasPrefix(f, "vendor/") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(f)), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		found := false
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !IsGoTest(fn) {
				continue
			}
			found = true
			if !slices.Contains(names, fn.Name.Name) {
				names = append(names, fn.Name.Name)
			}
		}
		if dir := path.Dir(f); found {
			pattern := "./" + dir
			if dir == "." {
				pattern = "."
			}
			if !slices.Contains(pkgs, pattern) {
				pkgs = append(pkgs, pattern)
			}
		}
	}
	slices.Sort(names)
	slices.Sort(pkgs)
	return names, pkgs
}
