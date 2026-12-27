package verifygate

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Step is one verification command, run in Dir.
type Step struct {
	Name string
	Argv []string
	Dir  string
	// PassExit lists exit statuses besides 0 that do not fail the gate.
	PassExit []int
	// Requires names paths the step cannot run without, such as installed
	// dependencies; a missing one skips the step as an environment problem.
	Requires []string
	// UnavailableExit lists exit statuses that mean the step could not run at
	// all (127: a command inside it was not found), not that the code failed.
	UnavailableExit []int
	// GoTestJSON marks a `go test -json` step: its output is rendered back
	// to text, and the tests that failed are known before it finishes.
	GoTestJSON bool
	// BudgetBound marks a step that may legitimately outlast the budget. If
	// time runs out before it reports a failure, it is skipped (Skip.Budget)
	// instead of failing the gate.
	BudgetBound bool
	// Share caps the step at that fraction of the whole budget, so a slow
	// step cannot starve the ones after it; 0 lets it use all that is left.
	Share float64
	// CoveredLater marks a step whose tests a later step runs again, so
	// running out of its share leaves nothing unchecked.
	CoveredLater bool
	// GoPackages are the import paths a Go test step was given, so a
	// package that never started a test before time ran out is named.
	GoPackages []string
	// KnownFailing are failed-test keys HEAD is known to fail every time
	// (see BaselineCacheDir): seeing one of them fail does not stop the step
	// early, since checking it on HEAD costs nothing.
	KnownFailing map[string]bool
}

// Plan picks the build and test commands that cover the changed files. It
// only runs a toolchain whose own sources changed: an edited README asks for
// nothing, an edited Go file asks for the build and the tests of its package.
func Plan(root string, changed []string) []Step {
	return plan(root, changed, false)
}

// StopPlan can select mapped regressions for a local work tree. Explicit
// verification and CI may compare a different base, so Plan stays exhaustive.
func StopPlan(root string, changed []string) []Step {
	return plan(root, changed, true)
}

func plan(root string, changed []string, local bool) []Step {
	var steps, goWhole []Step
	if fileExists(filepath.Join(root, "go.mod")) {
		var goFirst []Step
		goFirst, goWhole = goSteps(root, changed)
		steps = append(steps, goFirst...)
	}
	if hasExt(changed, nodeExts...) {
		steps = append(steps, nodeSteps(root, changed)...)
	}
	if hasExt(changed, ".py") && hasPytest(root) {
		steps = append(steps, Step{Name: "pytest", Argv: []string{"python3", "-m", "pytest", "-q"}, Dir: root})
	}
	if hasExt(changed, ".rs") && fileExists(filepath.Join(root, "Cargo.toml")) {
		steps = append(steps, Step{Name: "cargo test", Argv: []string{"cargo", "test", "--quiet"}, Dir: root})
	}
	if len(steps) > 0 || len(goWhole) > 0 {
		if step, ok := qaStep(root, changed, local); ok {
			steps = append(steps, step)
		}
	}
	// The whole Go packages may spend the rest of the budget, so they run
	// after every other check, the exec scenarios included, instead of
	// starving them.
	return append(steps, goWhole...)
}

// goPackages returns the ./dir patterns of changed Go files whose directory
// still holds Go sources. A change under testdata or vendor is not a package.
func goPackages(root string, changed []string) []string {
	var pkgs []string
	seen := map[string]bool{} // a full plan names thousands of files in few directories
	for _, f := range changed {
		if !goSourcePath(f) {
			continue
		}
		dir := path.Dir(f)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		matches, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*.go"))
		if len(matches) == 0 {
			continue
		}
		pattern := "./" + dir
		if dir == "." {
			pattern = "."
		}
		if !slices.Contains(pkgs, pattern) {
			pkgs = append(pkgs, pattern)
		}
	}
	slices.Sort(pkgs)
	return pkgs
}

// lookPath finds a tool on PATH; tests replace it to fix the machine.
var lookPath = exec.LookPath

// nodeManager names the package manager a project declares.
func nodeManager(root, declared string) string {
	if name, _, _ := strings.Cut(strings.TrimSpace(declared), "@"); slices.Contains([]string{"npm", "pnpm", "yarn", "bun"}, name) {
		return name
	}
	switch {
	case fileExists(filepath.Join(root, "pnpm-workspace.yaml")), fileExists(filepath.Join(root, "pnpm-lock.yaml")):
		return "pnpm"
	case fileExists(filepath.Join(root, "yarn.lock")):
		return "yarn"
	case fileExists(filepath.Join(root, "bun.lock")), fileExists(filepath.Join(root, "bun.lockb")):
		return "bun"
	}
	return "npm"
}

var nodeExts = []string{".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".vue", ".svelte"}

// IsSource reports whether a changed file belongs to a toolchain the gate
// verifies.
func IsSource(file string) bool {
	return hasExt([]string{file}, append([]string{".go", ".py", ".rs"}, nodeExts...)...)
}

func hasPytest(root string) bool {
	if fileExists(filepath.Join(root, "pytest.ini")) || fileExists(filepath.Join(root, "conftest.py")) {
		return true
	}
	data, err := os.ReadFile(filepath.Join(root, "pyproject.toml"))
	return err == nil && strings.Contains(string(data), "pytest")
}

func hasExt(files []string, exts ...string) bool {
	return slices.ContainsFunc(files, func(f string) bool { return slices.Contains(exts, path.Ext(f)) })
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
