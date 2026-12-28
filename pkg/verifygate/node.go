package verifygate

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/setup"
)

// The current-tree plan and the HEAD replay use the same package owner.
// A root test continues to own its suite, including any workspace dispatch.
type nodePackage struct {
	Scripts        map[string]string `json:"scripts"`
	PackageManager string            `json:"packageManager"`
}

type nodeProject struct {
	root     string
	manager  string
	patterns []string
	packages map[string]nodePackage
}

func readNodePackage(dir string) (nodePackage, []byte) {
	var pkg nodePackage
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil || json.Unmarshal(data, &pkg) != nil {
		return nodePackage{}, nil
	}
	return pkg, data
}

func nodeProjectAt(root string) nodeProject {
	pkg, data := readNodePackage(root)
	return nodeProject{root: root, manager: nodeManager(root, pkg.PackageManager),
		patterns: setup.NodeWorkspacePatterns(root, data), packages: map[string]nodePackage{".": pkg}}
}

func (p nodeProject) member(dir string) bool {
	included := false
	for _, pattern := range p.patterns {
		glob, exclude := strings.CutPrefix(pattern, "!")
		if checklist.MatchGlob(strings.TrimSuffix(strings.TrimPrefix(glob, "./"), "/"), dir) {
			if exclude {
				return false
			}
			included = true
		}
	}
	return included
}

func (p nodeProject) owner(file string) string {
	if p.packages["."].Scripts["test"] != "" || !filepath.IsLocal(filepath.FromSlash(file)) {
		return "."
	}
	for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
		if !p.member(dir) {
			continue
		}
		if _, ok := p.packages[dir]; !ok {
			owner := filepath.Join(p.root, filepath.FromSlash(dir))
			if !fileExists(filepath.Join(owner, "package.json")) {
				continue
			}
			p.packages[dir], _ = readNodePackage(owner)
		}
		return dir
	}
	return "."
}

func (p nodeProject) step(owner, script string) (Step, bool) {
	pkg := p.packages[owner]
	if strings.TrimSpace(pkg.Scripts[script]) == "" {
		return Step{}, false
	}
	dir := filepath.Join(p.root, filepath.FromSlash(owner))
	manager := p.manager
	if pkg.PackageManager != "" {
		manager = nodeManager(dir, pkg.PackageManager)
	}
	argv := []string{manager, "run", script}
	if _, err := lookPath(manager); err != nil && manager != "npm" && manager != "bun" {
		if _, err := lookPath("corepack"); err == nil {
			argv = append([]string{"corepack"}, argv...)
		}
	}
	deps := filepath.Join(dir, "node_modules")
	if owner != "." && !fileExists(deps) {
		deps = filepath.Join(p.root, "node_modules")
	}
	name := manager + " run " + script
	if owner != "." {
		name = owner + ": " + name
	}
	return Step{Name: name, Argv: argv, Dir: dir, Requires: []string{deps}, UnavailableExit: []int{127}}, true
}

func nodeSteps(root string, changed []string) []Step {
	p := nodeProjectAt(root)
	var steps []Step
	if step, ok := p.step(".", "typecheck"); ok {
		steps = append(steps, step)
	}
	var owners []string
	tests := map[string][]string{}
	for _, file := range changed {
		if slices.Contains(nodeExts, path.Ext(file)) {
			owner := p.owner(file)
			owners = append(owners, owner)
			if IsTest(file) && fileExists(filepath.Join(root, file)) {
				tests[owner] = append(tests[owner], file)
			}
		}
	}
	slices.Sort(owners)
	for _, dir := range slices.Compact(owners) {
		if step, ok := p.step(dir, "test"); ok {
			steps = append(steps, step)
			if suite, _ := p.nativeSuite(dir, tests[dir]); len(suite.files) > 0 {
				steps = append(steps, suite.step(false))
			}
		}
	}
	return steps
}
