package verifygate

import (
	"context"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// RedVerdict is the outcome of the test-first check.
type RedVerdict int

const (
	// RedNotApplicable means no product source changed, or only sources the
	// check cannot pair with tests (Rust keeps its unit tests inline).
	RedNotApplicable RedVerdict = iota
	// RedProven means the changed tests fail against the code before the
	// change, so they test it.
	RedProven
	// RedNoTest means product source changed with no test change at all.
	RedNoTest
	// RedPassesBefore means the changed tests already pass against the code
	// before the change, so they do not test it.
	RedPassesBefore
	// RedUnavailable means the old tree could not be built or the tests could
	// not run there: the machine, not the change.
	RedUnavailable
)

// RedResult carries the verdict and what the message needs to explain it.
type RedResult struct {
	Verdict RedVerdict
	Sources []string
	Tests   []string
	Detail  string
}

// redLanguages are the source kinds whose tests live in their own files.
var redLanguages = append([]string{".go", ".py"}, nodeExts...)

// IsTest reports whether a changed path is a test or a test fixture.
func IsTest(file string) bool {
	base := path.Base(file)
	switch {
	case strings.HasSuffix(base, "_test.go"),
		strings.Contains("/"+file, "/testdata/"),
		strings.Contains("/"+file, "/__tests__/"),
		strings.Contains(base, ".test."), strings.Contains(base, ".spec."),
		path.Ext(base) == ".py" && (strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py")):
		return true
	}
	return false
}

// CheckRed proves test-first work without asking the agent for it: the
// changed tests are laid over HEAD's sources in a scratch copy and run there.
// They must fail before the change; the normal gate already showed they pass
// after it.
func CheckRed(ctx context.Context, root string, changed []string, budget time.Duration) RedResult {
	res, decided := PrecheckRed(changed)
	if decided {
		return res
	}
	scratch, err := os.MkdirTemp("", "autopus-red-")
	if err != nil {
		return RedResult{Verdict: RedUnavailable, Sources: res.Sources, Tests: res.Tests, Detail: err.Error()}
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	if err := exportHead(ctx, root, scratch); err != nil {
		return RedResult{Verdict: RedUnavailable, Sources: res.Sources, Tests: res.Tests, Detail: "exporting HEAD: " + err.Error()}
	}
	for _, f := range res.Tests {
		if err := copyFile(root, scratch, f); err != nil {
			return RedResult{Verdict: RedUnavailable, Sources: res.Sources, Tests: res.Tests, Detail: err.Error()}
		}
	}
	if hasExt(res.Tests, nodeExts...) {
		if err := prepareNodeModules(ctx, root, scratch, res.Tests); err != nil {
			return RedResult{Verdict: RedUnavailable, Sources: res.Sources, Tests: res.Tests, Detail: "unverified: cannot isolate dependencies: " + err.Error()}
		}
	}
	return evaluateRed(ctx, root, scratch, res, budget)
}

// redSteps plans one non-web language at a time. Do not rerun unrelated
// packages to fill a missing test selection.
func redSteps(scratch string, tests []string) []Step {
	var steps []Step
	if pkgs := goPackages(scratch, tests); len(pkgs) > 0 {
		names, testPkgs := ChangedGoTests(scratch, tests)
		pattern := "^(" + strings.Join(names, "|") + ")$"
		if len(names) > 0 && len(pattern) <= maxRunPattern && slices.Equal(testPkgs, pkgs) {
			steps = append(steps, Step{Name: "go test (before the change)", Argv: append([]string{"go", "test", "-run", pattern}, pkgs...), Dir: scratch})
		}
	}
	var py []string
	for _, f := range tests {
		if path.Ext(f) == ".py" {
			py = append(py, filepath.FromSlash(f))
		}
	}
	if len(py) > 0 {
		steps = append(steps, Step{Name: "pytest (before the change)", Argv: append([]string{"python3", "-m", "pytest", "-q"}, py...), Dir: scratch})
	}
	return steps
}

// exportHead writes HEAD's tracked files into dir without touching the
// repository: no worktree entry, index, or ref is created.
func exportHead(ctx context.Context, root, dir string) error {
	archive := exec.CommandContext(ctx, "git", "archive", "--format=tar", "HEAD")
	archive.Dir = root
	extract := exec.CommandContext(ctx, "tar", "-x", "-C", dir)
	pipe, err := archive.StdoutPipe()
	if err != nil {
		return err
	}
	extract.Stdin = pipe
	if err := extract.Start(); err != nil {
		return err
	}
	if err := archive.Run(); err != nil {
		_ = extract.Wait()
		return err
	}
	return extract.Wait()
}

func stageNodeModules(ctx context.Context, root, scratch string, tests []string, isolate bool) error {
	dst, err := os.OpenRoot(scratch)
	if err != nil {
		return err
	}
	defer func() { _ = dst.Close() }()
	seen := map[string]bool{}
	for _, file := range tests {
		if !slices.Contains(nodeExts, path.Ext(file)) {
			continue
		}
		for dir := path.Dir(file); !seen[dir]; dir = path.Dir(dir) {
			seen[dir] = true
			rel := filepath.Join(filepath.FromSlash(dir), "node_modules")
			if source := filepath.Join(root, rel); fileExists(source) {
				if isolate {
					if err := adapter.RejectSymlinkComponents(root, filepath.ToSlash(rel)); err != nil {
						return err
					}
					if err := copyModules(ctx, source, dst, rel); err != nil {
						return err
					}
				} else if err := dst.Symlink(source, rel); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func copyFile(root, scratch, file string) error {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return err
	}
	return harnessfb.WriteFile(scratch, file, data)
}

// PrecheckRed is the part of CheckRed that runs nothing: it sorts the
// changed files into sources and tests, and decides RedNotApplicable (no
// product source changed) or RedNoTest (no test changed). decided is false
// when the tests have to be run against HEAD to know.
func PrecheckRed(changed []string) (RedResult, bool) {
	var res RedResult
	for _, f := range changed {
		switch {
		case IsTest(f):
			res.Tests = append(res.Tests, f)
		case hasExt([]string{f}, redLanguages...):
			res.Sources = append(res.Sources, f)
		}
	}
	if len(res.Sources) == 0 {
		return res, true
	}
	if len(res.Tests) == 0 {
		res.Verdict = RedNoTest
		return res, true
	}
	return res, false
}
