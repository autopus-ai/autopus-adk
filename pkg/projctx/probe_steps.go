package projctx

import (
	"context"
	"maps"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/techstack"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// probeStep is one command probe runs: a step of verifygate's plan for one
// project directory, or a run of the tests CI builds with a tag.
type probeStep struct {
	step verifygate.Step
	dir  string // project directory, relative to the root
	tag  string // the build tag a tagged run passes
	// prep is CI's preparation of a tagged run, read, never run.
	prep *ciPrep
}

func (p probeStep) display() string {
	cmd := displayCommand(p.step.Argv)
	if p.dir != "." {
		cmd += " (in " + p.dir + ")"
	}
	return cmd
}

// probeSteps is what `auto verify` would run for a change to every source
// file git does not ignore, project by project (a Go module or package.json
// below the root is its own project), with go test made uncached and given
// the probe's time limit, plus a run of each build tag CI uses that the
// local verification does not.
func probeSteps(ctx context.Context, r *Repo, timeout time.Duration) []probeStep {
	files := sourceList(ctx, r)
	projects := map[string][]string{".": nil}
	for _, f := range files {
		// A directory with a manifest is a project of its own; Plan decides
		// what, if anything, it verifies there.
		if techstack.IsManifest(path.Base(f)) && !generatedPath(f) {
			projects[path.Dir(f)] = nil
		}
	}
	dirs := make([]string, 0, len(projects))
	for d := range projects {
		dirs = append(dirs, d)
	}
	for _, f := range files {
		d := deepest(dirs, f)
		rel := strings.TrimPrefix(f, d+"/")
		projects[d] = append(projects[d], rel)
	}
	sort.Strings(dirs)
	tagOnly := tagOnlyDirs(r)
	var out []probeStep
	for _, d := range dirs {
		for _, s := range verifygate.Plan(filepath.Join(r.Root, filepath.FromSlash(d)), projects[d]) {
			if s.CoveredLater {
				continue
			}
			if s.GoTestJSON {
				// A package every file of which builds only with a CI tag
				// runs in the tagged step; plainly it does not build.
				rest := slices.DeleteFunc(slices.Clone(s.Argv[2:]), func(a string) bool {
					return strings.HasPrefix(a, ".") && tagOnly[path.Join(d, a)]
				})
				if len(rest) == len(s.Argv[2:]) || slices.ContainsFunc(rest, func(a string) bool { return strings.HasPrefix(a, ".") }) {
					s.Argv = goTestArgv(rest, timeout, "")
				} else {
					continue // nothing left to run plainly
				}
				s.Name = "go test"
			}
			if d != "." {
				s.Name += " (" + d + ")"
			}
			out = append(out, probeStep{step: s, dir: d})
		}
	}
	return append(out, taggedSteps(r, timeout)...)
}

// tagOnlyDirs are the package directories whose every Go file builds only
// with a tag CI passes and the local verification does not.
func tagOnlyDirs(r *Repo) map[string]bool {
	tagged := map[string]bool{}
	for _, files := range ciOnlyTags(r) {
		for _, m := range files {
			tagged[m.Loc.File] = true
		}
	}
	all := map[string]bool{}
	for _, f := range r.GoFiles {
		d := path.Dir(f)
		if _, seen := all[d]; !seen {
			all[d] = true
		}
		all[d] = all[d] && tagged[f]
	}
	return all
}

// goTestArgv is `go test -json` uncached, with the probe's time limit and
// an optional tag, before rest.
func goTestArgv(rest []string, timeout time.Duration, tag string) []string {
	rest = slices.DeleteFunc(slices.Clone(rest), func(a string) bool { return a == "-json" })
	argv := []string{"go", "test", "-json", "-count=1", "-timeout", timeout.String()}
	if tag != "" {
		argv = append(argv, "-tags", tag)
	}
	return append(argv, rest...)
}

// taggedSteps run, per Go module, the packages whose files build only with
// a tag CI passes and the local verification does not.
func taggedSteps(r *Repo, timeout time.Duration) []probeStep {
	tags := ciOnlyTags(r)
	names := make([]string, 0, len(tags))
	for t := range tags {
		names = append(names, t)
	}
	sort.Strings(names)
	mods := make([]string, 0, len(r.Modules))
	for d := range r.Modules {
		mods = append(mods, d)
	}
	var out []probeStep
	for _, tag := range names {
		byMod := map[string][]string{}
		for _, m := range tags[tag] {
			mod := deepest(mods, m.Loc.File)
			if _, ok := r.Modules[mod]; !ok {
				continue
			}
			pkg := pkgDir(m.Loc.File)
			if mod != "." {
				pkg = pkgDir(strings.TrimPrefix(m.Loc.File, mod+"/"))
			}
			if !slices.Contains(byMod[mod], pkg) {
				byMod[mod] = append(byMod[mod], pkg)
			}
		}
		for _, mod := range slices.Sorted(maps.Keys(byMod)) {
			step := verifygate.Step{Name: "go test -tags " + tag, Dir: filepath.Join(r.Root, filepath.FromSlash(mod)), GoTestJSON: true,
				Argv: goTestArgv(byMod[mod], timeout, tag)}
			if mod != "." {
				step.Name += " (" + mod + ")"
			}
			out = append(out, probeStep{step: step, dir: mod, tag: tag, prep: prepFor(r, tag)})
		}
	}
	return out
}

// deepest is the longest directory in dirs that holds file ("." holds all).
func deepest(dirs []string, file string) string {
	best := "."
	for _, d := range dirs {
		if d != "." && strings.HasPrefix(file, d+"/") && len(d) > len(best) {
			best = d
		}
	}
	return best
}

var generatedDir = regexp.MustCompile(`(^|/)(testdata|node_modules|vendor)/`)

// generatedPath is a file under a fixture or dependency directory.
func generatedPath(f string) bool { return generatedDir.MatchString(f) }

// sourceList is every file git does not ignore; the Go files scan walked
// when git cannot say.
func sourceList(ctx context.Context, r *Repo) []string {
	out, err := exec.CommandContext(ctx, "git", "-C", r.Root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil || len(out) == 0 {
		return r.GoFiles
	}
	return strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
}

var testFunc = regexp.MustCompile(`(?m)^func Test([A-Z0-9_]\w*)?\(\w+ \*testing\.T\)`)

// declaresTests reports whether the package at an import path declares a
// Test function, so a pass with no test run is noticed.
func (r *Repo) declaresTests(importPath string) bool {
	for dir, mod := range r.Modules {
		rest, ok := strings.CutPrefix(importPath, mod)
		if !ok || (rest != "" && !strings.HasPrefix(rest, "/")) {
			continue
		}
		pkg := path.Join(dir, strings.TrimPrefix(rest, "/"))
		for _, f := range r.TestFiles() {
			if path.Dir(f) == pkg {
				if text, ok := r.Read(f); ok && testFunc.MatchString(text) {
					return true
				}
			}
		}
	}
	return false
}
