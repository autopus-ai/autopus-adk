package impact

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Steps uses the same gate planner as Stop. TS and JS impacts are file
// level but test selection stays at package level for runner portability.
func (p Project) Steps() []verifygate.Step {
	groups := map[string][]string{}
	manifests := map[string]bool{}
	for _, f := range p.files {
		manifests[f] = true
	}
	for _, f := range p.Affected {
		dir := owner(f, manifests)
		rel := f
		if dir != "." {
			rel = strings.TrimPrefix(f, dir+"/")
		}
		groups[dir] = append(groups[dir], rel)
	}
	var dirs []string
	for dir := range groups {
		dirs = append(dirs, dir)
	}
	slices.Sort(dirs)
	var steps []verifygate.Step
	for _, dir := range dirs {
		root := filepath.Join(p.Root, filepath.FromSlash(dir))
		for _, s := range verifygate.Plan(root, groups[dir]) {
			if s.GoTestJSON && !s.CoveredLater && p.Full {
				s.Argv = []string{"go", "test", "-json", "./..."}
				s.GoPackages = nil
			}
			// An explicit verification records success only for completed steps.
			s.PassExit = nil
			steps = append(steps, s)
		}
	}
	return steps
}

func owner(file string, manifests map[string]bool) string {
	var names []string
	switch {
	case script(file):
		names = []string{"package.json"}
	case path.Ext(file) == ".go":
		names = []string{"go.mod"}
	case path.Ext(file) == ".rs":
		names = []string{"Cargo.toml"}
	case path.Ext(file) == ".py":
		names = []string{"pytest.ini", "pyproject.toml"}
	}
	for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
		for _, name := range names {
			if manifests[path.Join(dir, name)] && !strings.Contains("/"+dir+"/", "/testdata/") {
				return dir
			}
		}
	}
	return "."
}
