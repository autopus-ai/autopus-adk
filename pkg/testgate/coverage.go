package testgate

import (
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/cireport"
)

// Cover is a run something other than the agent performs.
type Cover struct {
	Run
	// Source is where, such as `CI (.github/workflows/ci.yml, job test)`.
	Source string `json:"source"`
	paths  []string
	root   string
}

// CI lists the test runs the repository's GitHub Actions workflows perform
// on every pull request, read from the checkout at root.
func CI(root string) []Cover {
	files, err := cireport.LoadWorkflows(filepath.Join(root, ".github", "workflows"))
	if err != nil {
		return nil
	}
	var out []Cover
	for _, step := range cireport.PullRequestSteps(files) {
		for _, r := range parseCI(step.Script, filepath.Join(root, filepath.FromSlash(step.Dir)), root, step.Env) {
			out = append(out, Cover{Run: r, Source: "CI (.github/workflows/" + step.File + ", job " + step.Job + ")",
				paths: step.Paths, root: root})
		}
	}
	return out
}

// Planned turns a command something runs in dir into covers named source.
func Planned(argv []string, dir, source string) []Cover {
	out := &Command{}
	w := &walker{out: out, env: map[string]string{"PWD": dir}, dir: dir}
	if len(argv) > 0 {
		w.command(argv)
	}
	covers := make([]Cover, 0, len(out.Runs))
	for _, r := range out.Runs {
		covers = append(covers, Cover{Run: r, Source: source})
	}
	return covers
}

// covers reports whether c runs everything r would, for a change in r's
// directory.
func (c Cover) covers(r Run) bool {
	return r.Covered(c.Run) && c.triggers(r)
}

// triggers reports whether a change under r's directories matches the
// workflow's paths patterns; a pattern is read up to its first wildcard.
func (c Cover) triggers(r Run) bool {
	if len(c.paths) == 0 {
		return true
	}
	dirs := []string{r.Dir}
	if r.Tool == "go" {
		dirs = nil
		for _, t := range r.Targets {
			dirs = append(dirs, t.Dir)
		}
	}
	for _, dir := range dirs {
		if !c.matchesPath(dir) {
			return false
		}
	}
	return true
}

func (c Cover) matchesPath(dir string) bool {
	for _, pattern := range c.paths {
		if strings.HasPrefix(pattern, "!") {
			return false // an exclusion may hold back exactly this change
		}
	}
	for _, pattern := range c.paths {
		prefix, _, wild := strings.Cut(pattern, "*")
		if !wild {
			continue
		}
		if cut := strings.LastIndex(prefix, "/"); cut >= 0 {
			prefix = prefix[:cut]
		} else {
			prefix = ""
		}
		if strings.Contains(pattern, "**") && under(dir, filepath.Join(c.root, filepath.FromSlash(prefix))) {
			return true
		}
	}
	return false
}
