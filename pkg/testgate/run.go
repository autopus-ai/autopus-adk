// Package testgate decides whether a test command an agent is about to run
// only repeats tests the project's CI, or its Stop hook, runs anyway. It
// reads text only (the command, script files, workflow files, package.json,
// Makefile) and runs nothing. Whatever it cannot read or decide is allowed.
package testgate

import (
	"path/filepath"
	"slices"
	"strings"
)

// Run is one test invocation found in a command line.
type Run struct {
	// Tool is the runner: go, cargo, vitest, jest, playwright or pytest.
	Tool string `json:"tool"`
	// Match is the invocation as it was written, for messages.
	Match string `json:"command"`
	// Dir is where it runs (for cargo, the manifest's directory); "" unknown.
	Dir string `json:"dir,omitempty"`
	// Targets are the packages a go run names.
	Targets []Target `json:"-"`
	// Filtered runs select some tests (-run, a file, a test name).
	Filtered bool `json:"-"`
	// Special runs do something a CI run does not repeat even over the same
	// tests: a coverage profile, -count above 1, a benchmark, snapshots.
	Special bool `json:"-"`
	Race    bool `json:"-"`
	Short   bool `json:"-"`
	// LibOnly is `cargo test --lib`.
	LibOnly bool     `json:"-"`
	Tags    []string `json:"-"`
	// Variant holds the options that make it another suite (a config file, a
	// project, cargo features), sorted.
	Variant []string `json:"-"`
	// InLoop marks a run inside for, while or until: repeated on purpose,
	// like -count above 1.
	InLoop bool `json:"-"`
	// overlay runs test other source than the files on disk.
	overlay bool
	// uncertain runs may not happen, or may not fail the step.
	uncertain bool
}

// Target is one go package pattern.
type Target struct {
	Dir       string
	Recursive bool
	// Unknown is a pattern only the shell can resolve, such as "$PKGS".
	Unknown bool
}

// Covered reports whether ci, a run in another checkout of the same files
// under the same root, runs every test local would run.
func (local Run) Covered(ci Run) bool {
	if local.Tool != ci.Tool || local.Dir == "" || ci.Dir == "" || ci.Filtered || local.Filtered || local.Special || local.InLoop {
		return false
	}
	if (local.Race && !ci.Race) || (ci.Short && !local.Short) || (ci.LibOnly && !local.LibOnly) {
		return false
	}
	if !slices.Equal(local.Variant, ci.Variant) {
		return false
	}
	for _, tag := range local.Tags {
		if !slices.Contains(ci.Tags, tag) {
			return false
		}
	}
	if local.Tool != "go" {
		return local.Dir == ci.Dir
	}
	if len(local.Targets) == 0 {
		return false
	}
	for _, t := range local.Targets {
		if t.Unknown || !slices.ContainsFunc(ci.Targets, func(c Target) bool { return t.within(c, ci.Dir) }) {
			return false
		}
	}
	return true
}

// within reports whether CI's pattern c covers t. A pattern CI computes at
// run time (a shard, a changed-package list) counts as its whole module.
func (t Target) within(c Target, ciDir string) bool {
	module := moduleRoot(t.Dir)
	if module == "" {
		return false
	}
	if c.Unknown {
		return module == moduleRoot(ciDir)
	}
	if module != moduleRoot(c.Dir) {
		return false
	}
	if !c.Recursive {
		return !t.Recursive && t.Dir == c.Dir
	}
	return under(t.Dir, c.Dir)
}

// moduleRoot is the nearest directory at or above dir holding a go.mod.
func moduleRoot(dir string) string { return findUp(dir, "go.mod") }

// RepoRoot is the nearest directory at or above dir holding .git, a
// directory in a clone and a file in a linked worktree.
func RepoRoot(dir string) string { return findUp(dir, ".git") }

func findUp(dir, name string) string {
	if !filepath.IsAbs(dir) {
		return ""
	}
	for dir = filepath.Clean(dir); ; dir = filepath.Dir(dir) {
		if exists(filepath.Join(dir, name)) {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return ""
		}
	}
}

// under reports whether path is dir or below it.
func under(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}
