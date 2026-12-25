package impact

import (
	"path"
	"path/filepath"
	"regexp"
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

// maxSpecArgs bounds the specs named in one command; past it the whole
// configuration runs.
const maxSpecArgs = 60

// BrowserSteps are the Playwright commands for the specs the change
// reaches. Nothing in the harness runs them: they may need a server.
func (p Project) BrowserSteps() []verifygate.Step {
	args := map[string][]string{}
	for _, s := range p.Specs {
		rel, err := filepath.Rel(filepath.FromSlash(path.Dir(s.Config)), filepath.FromSlash(s.File))
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		if strings.ContainsAny(rel, "[](){}+*?|^$") {
			rel = regexp.QuoteMeta(rel) // Playwright reads the argument as a pattern
		}
		args[s.Config] = append(args[s.Config], rel)
	}
	var steps []verifygate.Step
	for _, config := range sortedKeys(args) {
		argv := []string{"npx", "playwright", "test", "--config", path.Base(config)}
		name := "playwright test (specs of the change)"
		if len(args[config]) <= maxSpecArgs {
			argv = append(argv, args[config]...)
		} else {
			name = "playwright test (every spec: the change reaches most of them)"
		}
		steps = append(steps, verifygate.Step{Name: name, Argv: argv, Dir: filepath.Join(p.Root, filepath.FromSlash(path.Dir(config)))})
	}
	return steps
}
