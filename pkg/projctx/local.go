package projctx

import (
	"path"
	"regexp"
	"strings"
)

// The local verification is what runs on a change without anyone choosing
// it: the plan `auto verify` runs, and the git hooks the repository
// installs before a commit or a push (with the Makefile targets and package
// scripts they call). A CI-vs-local gap closes when this side gains what CI
// runs, not when CI drops it.

// hookNames are the git hooks that run before a change leaves the machine.
var hookNames = []string{"pre-commit", "pre-push"}

// hookRun is a command line in a hook manager's configuration.
var hookRun = regexp.MustCompile(`^\s*(?:-\s*)?(?:run|entry):\s*(.+)$`)

// localCommands are the shell lines of the local verification, computed
// once; empty when the repository was loaded to read CI alone.
func (r *Repo) localCommands() []string {
	if r.ciOnly {
		return nil
	}
	if r.local != nil {
		return r.local
	}
	r.local = []string{}
	add := func(text string) {
		r.local = append(r.local, text)
		for _, call := range makeCalls(text) {
			if m := r.makefileAt(call.dir); m != nil {
				seen := map[string]bool{}
				for _, t := range call.targets {
					for _, l := range m.targetLines(t, seen) {
						r.local = append(r.local, l.text)
					}
				}
			}
		}
		for _, l := range r.scriptsAt(".").calls(text) {
			r.local = append(r.local, l.text)
		}
	}
	for _, s := range r.localPlan() {
		add(strings.Join(s.Argv, " "))
	}
	for _, f := range r.hookFiles() {
		text, _ := r.Read(f)
		for _, l := range shellLines(text, 1) {
			if m := hookRun.FindStringSubmatch(l.text); m != nil {
				add(strings.Trim(m[1], `"'`))
			} else if !strings.HasSuffix(f, ".yml") && !strings.HasSuffix(f, ".yaml") {
				add(l.text)
			}
		}
	}
	return r.local
}

// hookFiles are the repository's pre-commit and pre-push hooks: in
// .githooks, .husky, a directory a Makefile or package.json points
// core.hooksPath at, and a lefthook configuration.
func (r *Repo) hookFiles() []string {
	dirs := []string{".githooks", ".husky"}
	for _, m := range r.Grep([]string{"Makefile", "package.json"}, hooksPathSet) {
		dirs = append(dirs, path.Clean(m.Groups[1]))
	}
	var out []string
	for _, d := range dirs {
		for _, h := range hookNames {
			if _, ok := r.Read(path.Join(d, h)); ok {
				out = append(out, path.Join(d, h))
			}
		}
	}
	for _, f := range []string{"lefthook.yml", ".lefthook.yml"} {
		if _, ok := r.Read(f); ok {
			out = append(out, f)
		}
	}
	return out
}

// localFlags are what the local verification passes to `go test`, all its
// go test runs together.
func (r *Repo) localFlags() map[string]string {
	flags := map[string]string{}
	var cmds []Command
	for _, text := range r.localCommands() {
		cmds = append(cmds, Command{Text: text})
	}
	for _, run := range goTestRuns(cmds) {
		for k, v := range run.Flags {
			if k == "tags" && flags[k] != "" {
				v = flags[k] + "," + v
			}
			flags[k] = v
		}
	}
	return flags
}

// localStepText is every command the local verification runs.
func localStepText(r *Repo) string { return strings.Join(r.localCommands(), "\n") }
