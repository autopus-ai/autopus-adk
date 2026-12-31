package verifygate

import (
	"context"
	"maps"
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
	Verdict      RedVerdict
	Sources      []string
	Tests        []string
	DeletedTests []string
	Detail       string
	// Reviewable is true only when every gap in a completed replay can be explained by a reviewer.
	Reviewable bool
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
	res, decided := PrecheckRedAt(ctx, root, changed)
	if decided {
		return res
	}
	unavailable := func(detail string) RedResult {
		result := res
		result.Verdict, result.Detail = RedUnavailable, detail
		return result
	}
	scratch, err := os.MkdirTemp("", "autopus-red-")
	if err != nil {
		return unavailable(err.Error())
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	if err := exportHead(ctx, root, scratch); err != nil {
		return unavailable("exporting HEAD: " + err.Error())
	}
	// Apply deletions only inside this private snapshot. A renamed test may
	// still declare the same test name or helper as its predecessor.
	for _, f := range res.DeletedTests {
		if err := harnessfb.RemoveFile(scratch, f); err != nil {
			return unavailable(err.Error())
		}
	}
	for _, f := range res.Tests {
		if err := copyFile(root, scratch, f); err != nil {
			return unavailable(err.Error())
		}
	}
	if hasExt(res.Tests, nodeExts...) {
		if err := prepareNodeModules(ctx, root, scratch, res.Tests); err != nil {
			return unavailable("unverified: cannot isolate dependencies: " + err.Error())
		}
	}
	return evaluateRed(ctx, root, scratch, res, budget)
}

type redStep struct {
	Step
	tests []string // Go test names requested by this command.
}

// Keep each package's selectors separate. Otherwise a test with the same
// name in another package could run or stand in for a missing test.
func redSteps(scratch string, tests []string) []redStep {
	var steps []redStep
	var py []string
	byDir := map[string][]string{}
	for _, f := range tests {
		if goSourcePath(f) {
			dir := path.Dir(f)
			byDir[dir] = append(byDir[dir], f)
		} else if path.Ext(f) == ".py" {
			py = append(py, filepath.FromSlash(f))
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(byDir)) {
		names, pkgs := ChangedGoTests(scratch, byDir[dir])
		if len(pkgs) != 1 || len(names) == 0 {
			return nil
		}
		for len(names) > 0 {
			// Count one separator per name, except the first, and both anchors.
			n, size := 0, len("^()$")-1
			for n < len(names) && size+1+len(names[n]) <= maxRunPattern {
				size += 1 + len(names[n])
				n++
			}
			if n == 0 {
				return nil
			}
			pattern := "^(" + strings.Join(names[:n], "|") + ")$"
			step := Step{Name: "go test (before the change)", Argv: []string{"go", "test", "-run", pattern, pkgs[0]}, Dir: scratch}
			steps = append(steps, redStep{Step: step, tests: names[:n]})
			names = names[n:]
		}
	}
	if len(py) > 0 {
		steps = append(steps, redStep{Step: Step{Name: "pytest (before the change)", Argv: append([]string{"python3", "-m", "pytest", "-q"}, py...), Dir: scratch}})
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

// PrecheckRedAt distinguishes a Git deletion from an unexpected read failure.
// Keep deleted sources in scope. Only a test that is both absent and reported
// deleted by Git can be omitted from the replay.
func PrecheckRedAt(ctx context.Context, root string, changed []string) (RedResult, bool) {
	res, decided := PrecheckRed(changed)
	if decided {
		return res, true
	}
	var gone map[string]bool
	for _, name := range res.Tests {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(name))); !os.IsNotExist(err) {
			continue
		}
		if gone == nil {
			_, deleted, err := WorkTreeStatus(ctx, root)
			if err != nil {
				return res, false
			}
			gone = map[string]bool{}
			for _, f := range deleted {
				gone[f] = true
			}
		}
		if gone[name] {
			res.DeletedTests = append(res.DeletedTests, name)
		}
	}
	if len(res.DeletedTests) > 0 {
		res.Tests = slices.DeleteFunc(res.Tests, func(name string) bool { return slices.Contains(res.DeletedTests, name) })
		if len(res.Tests) == 0 {
			res.Verdict = RedNoTest
			return res, true
		}
	}
	return res, false
}
