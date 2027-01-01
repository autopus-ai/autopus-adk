package verifyci

import (
	"cmp"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// SetupCandidate is source evidence only. Elapsed test times include
// assertions, waits and subtests and cannot price a specific helper.
type SetupCandidate struct {
	Package  string   `json:"package"`
	Name     string   `json:"name"`
	Tests    []string `json:"tests"`
	Evidence string   `json:"evidence"`
}

// FindSetup matches top-level tests observed in the stream to calls in
// local test files. Source inspection is optional and never executes tests.
func (r *TimingReport) FindSetup(root string) {
	ran := map[string]map[string]bool{}
	for _, row := range r.Tests {
		if row.Status == "skip" || strings.Contains(row.Test, "/") {
			continue
		}
		if ran[row.Package] == nil {
			ran[row.Package] = map[string]bool{}
		}
		ran[row.Package][row.Test] = true
	}
	r.Candidates = []SetupCandidate{}
	for pkg, names := range ran {
		rel, ok := verifygate.LocalGoPackage(root, pkg)
		if !ok {
			continue
		}
		for helper, tests := range setupCalls(root, rel, names) {
			if len(tests) < 2 || r.measured[setupKey{pkg, helper}] != nil {
				continue
			}
			slices.Sort(tests)
			r.Candidates = append(r.Candidates, SetupCandidate{pkg, helper, tests, "unmeasured"})
		}
	}
	slices.SortFunc(r.Candidates, func(a, b SetupCandidate) int {
		return cmp.Or(cmp.Compare(len(b.Tests), len(a.Tests)), strings.Compare(a.Package, b.Package), strings.Compare(a.Name, b.Name))
	})
}

func setupCalls(root, rel string, ran map[string]bool) map[string][]string {
	dir := root
	if rel != "." {
		var err error
		dir, err = adapter.SafeWorkspacePath(root, rel)
		if err != nil {
			return nil
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	declared := map[string]bool{}
	calls := map[string]map[string]bool{}
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file := filepath.Join(rel, e.Name())
		data, err := harnessfb.ReadFile(root, file)
		if err != nil {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, data, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || len(fn.Type.Params.List) == 0 {
				continue
			}
			arg := fn.Type.Params.List[0]
			ptr, ok := arg.Type.(*ast.StarExpr)
			if !ok || len(arg.Names) != 1 {
				continue
			}
			typ, ok := ptr.X.(*ast.SelectorExpr)
			if !ok || typ.Sel.Name != "T" {
				continue
			}
			name := fn.Name.Name
			key := f.Name.Name + "." + name
			if !ran[name] {
				if setupHelper(name) {
					declared[key] = true
				}
				continue
			}
			for _, stmt := range fn.Body.List {
				call := directSetupCall(stmt)
				if call == nil || len(call.Args) == 0 {
					continue
				}
				id, ok := call.Fun.(*ast.Ident)
				first, isIdent := call.Args[0].(*ast.Ident)
				if !ok || !isIdent || first.Name != arg.Names[0].Name || !setupHelper(id.Name) {
					continue
				}
				callee := f.Name.Name + "." + id.Name
				if calls[callee] == nil {
					calls[callee] = map[string]bool{}
				}
				calls[callee][name] = true
			}
		}
	}
	out := map[string][]string{}
	for helper, tests := range calls {
		if !declared[helper] || len(tests) < 2 {
			continue
		}
		_, name, _ := strings.Cut(helper, ".")
		for test := range tests {
			out[name] = append(out[name], test)
		}
	}
	return out
}

func directSetupCall(stmt ast.Stmt) *ast.CallExpr {
	var expr ast.Expr
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		expr = s.X
	case *ast.AssignStmt:
		if len(s.Rhs) == 1 {
			expr = s.Rhs[0]
		}
	}
	call, _ := expr.(*ast.CallExpr)
	return call
}

func setupHelper(name string) bool {
	for _, prefix := range []string{"setup", "setUp", "newTest", "prepare", "seed", "buildTest", "startTest", "makeTest", "openTest"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
