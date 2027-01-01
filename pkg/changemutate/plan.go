package changemutate

import (
	"bufio"
	"bytes"
	"context"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/qa/mutate"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// target is one package whose changed lines have mutants, and the changed
// tests that cover it. Every path in it is relative to its module.
type target struct {
	dir      string // ./dir pattern within the module
	modDir   string // the module root (nearest go.mod) the go commands run in
	absDir   string // the directory as `go list` reports it (overlay keys)
	imp      string // the package's import path
	mutants  []Planted
	tests    []string
	testPkgs []string
	baseline map[goTest]string
	origins  map[goTest]string
	groups   []testGroup
}

// Unchecked is a group of changed files the check could not judge, and why.
type Unchecked struct {
	Reason string   `json:"reason"`
	Files  []string `json:"files,omitempty"`
	// unjudged marks product code a test should have judged: the check
	// is then not a pass.
	unjudged bool
}

// plan is what a check will do, decided before anything runs.
type plan struct {
	targets     []*target
	pairError   error
	noTest      []string // changed Go files with mutants and no changed test covering them
	notBuilt    []string // changed Go files this platform's build leaves out (build constraints)
	unsupported []string // changed source files in languages mutation does not cover
	skipped     []Unchecked
	tests       []string
}

// scriptExts are source languages pkg/qa/mutate leaves out, still worth
// naming as unchecked.
var scriptExts = []string{".sh", ".bash", ".ps1"}

func isUnsupportedSource(f string) bool {
	return !strings.HasSuffix(f, ".go") && !verifygate.IsTest(f) &&
		(mutate.IsSource(f) || verifygate.IsSource(f) || slices.Contains(scriptExts, path.Ext(f)))
}

// vendored is Go code the project does not own or a test fixture.
func vendored(f string) bool {
	return strings.HasPrefix(f, "vendor/") || strings.Contains(f, "/vendor/") || strings.Contains("/"+f, "/testdata/")
}

// makePlan generates the mutants of the changed Go lines and pairs each
// package with the changed tests that can reach it.
func makePlan(ctx context.Context, root, tags string, added verifygate.Added) plan {
	var p plan
	var tests, third []string
	byDir := map[string]*target{}
	for _, f := range changedFiles(added) {
		switch {
		case strings.HasSuffix(f, ".go") && vendored(f):
			third = append(third, f)
		case strings.HasSuffix(f, "_test.go"):
			tests = append(tests, f)
		case strings.HasSuffix(f, ".go"):
			src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
			if err != nil {
				continue // deleted or unreadable: nothing to break
			}
			if ms := Generate(f, src, func(l int) bool { return added.Has(f, l) }); len(ms) > 0 {
				dir := path.Dir(f)
				if byDir[dir] == nil {
					byDir[dir] = &target{}
				}
				byDir[dir].mutants = append(byDir[dir].mutants, ms...)
			}
		case isUnsupportedSource(f):
			p.unsupported = append(p.unsupported, f)
		}
	}
	if len(third) > 0 {
		p.skipped = append(p.skipped, Unchecked{Reason: "vendored or fixture Go code is not mutated", Files: third})
	}
	if len(byDir) == 0 {
		return p
	}
	names, testDirs := verifygate.ChangedGoTests(root, tests)
	p.tests = names
	failed := map[string]int{} // module -> its entry in p.skipped: one go list failure per module
	for _, dir := range slices.Sorted(maps.Keys(byDir)) {
		t := byDir[dir]
		t.modDir, t.dir = moduleOf(root, dir)
		if err := p.list(ctx, t, tags); err != nil {
			i, ok := failed[t.modDir]
			if !ok {
				i = len(p.skipped)
				failed[t.modDir] = i
				p.skipped = append(p.skipped, Unchecked{Reason: "go list failed in " + rel(root, t.modDir) + ": " + err.Error(), unjudged: true})
			}
			p.skipped[i].Files = appendFiles(p.skipped[i].Files, t.mutants)
			continue
		}
		if len(t.mutants) == 0 {
			continue
		}
		p.pairTests(ctx, root, tags, t, names, testDirs)
	}
	return p
}

// list asks go which files of t's package this platform builds, and drops
// the mutants of the others: a file left out would let every mutant survive.
func (p *plan) list(ctx context.Context, t *target, tags string) error {
	listed, err := goList(ctx, t.modDir, tags, "-f", "{{.Dir}}\t{{.ImportPath}}\t{{join .GoFiles \" \"}} {{join .CgoFiles \" \"}}", t.dir)
	if err != nil && strings.Contains(err.Error(), "build constraints exclude all Go files") {
		listed, err = []string{"\t\t"}, nil
	}
	if err != nil {
		return err
	}
	fields := strings.SplitN(listed[0]+"\t\t", "\t", 4)
	t.absDir = fields[0]
	built := strings.Fields(fields[2])
	t.mutants = slices.DeleteFunc(t.mutants, func(m Planted) bool {
		out := !slices.Contains(built, path.Base(m.File))
		if out && !slices.Contains(p.notBuilt, m.File) {
			p.notBuilt = append(p.notBuilt, m.File)
		}
		return out
	})
	t.imp = fields[1]
	return nil
}

// pairTests keeps the changed test packages of t's module whose test
// dependencies include t's package.
func (p *plan) pairTests(ctx context.Context, root, tags string, t *target, names, testDirs []string) {
	for _, td := range testDirs {
		mod, pattern := moduleOf(root, td)
		if mod != t.modDir {
			continue
		}
		deps, err := goList(ctx, mod, tags, "-test", "-deps", "-f", "{{.ImportPath}}", pattern)
		if err != nil {
			p.pairError = err
		}
		if slices.ContainsFunc(deps, func(d string) bool { return strings.SplitN(d, " ", 2)[0] == t.imp }) {
			t.testPkgs = append(t.testPkgs, pattern)
		}
	}
	if len(t.testPkgs) == 0 || len(names) == 0 {
		for _, m := range t.mutants {
			if !slices.Contains(p.noTest, m.File) {
				p.noTest = append(p.noTest, m.File)
			}
		}
		return
	}
	t.tests = names
	p.targets = append(p.targets, t)
}

// moduleOf finds the nearest go.mod at or above dir (relative to root, ""
// or "." for root) and returns that module's root and dir's ./pattern
// within it. Without one, root is the module.
func moduleOf(root, dir string) (modDir, pattern string) {
	if dir = strings.TrimPrefix(dir, "./"); dir == "." {
		dir = ""
	}
	for d := dir; ; d = path.Dir(d) {
		if d == "." || d == "/" {
			d = ""
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(d), "go.mod")); err == nil || d == "" {
			sub := strings.TrimPrefix(strings.TrimPrefix(dir, d), "/")
			if sub == "" {
				return filepath.Join(root, filepath.FromSlash(d)), "."
			}
			return filepath.Join(root, filepath.FromSlash(d)), "./" + sub
		}
	}
}

func rel(root, dir string) string {
	if r, err := filepath.Rel(root, dir); err == nil && r != "." {
		return filepath.ToSlash(r)
	}
	return "the repository root"
}

func appendFiles(files []string, ms []Planted) []string {
	for _, m := range ms {
		if !slices.Contains(files, m.File) {
			files = append(files, m.File)
		}
	}
	return files
}

// changedFiles lists the files added carries, sorted.
func changedFiles(added verifygate.Added) []string {
	files := slices.Collect(maps.Keys(added.Lines))
	for f := range added.Whole {
		if added.Lines[f] == nil {
			files = append(files, f)
		}
	}
	slices.Sort(files)
	return files
}

// goList runs `go list` in dir and returns its output lines.
func goList(ctx context.Context, dir, tags string, args ...string) ([]string, error) {
	argv := []string{"go", "list"}
	if tags != "" {
		argv = append(argv, "-tags", tags)
	}
	res, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: "go list", Argv: append(argv, args...), Dir: dir}, nil, listTimeout)
	if err != nil {
		return nil, err
	}
	if res.Exit != 0 || res.TimedOut {
		return nil, &listError{out: string(bytes.TrimSpace(res.Output))}
	}
	var lines []string
	sc := bufio.NewScanner(bytes.NewReader(res.Output))
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return nil, &listError{out: "no output"}
	}
	return lines, nil
}

type listError struct{ out string }

func (e *listError) Error() string { return verifygate.FirstLine(e.out) }

// goLines counts the added or edited lines of non-test Go files (a whole
// new file counts as its line count).
func goLines(root string, a verifygate.Added) int {
	n := 0
	for f, lines := range a.Lines {
		if len(goFiles([]string{f})) > 0 {
			n += len(lines)
		}
	}
	for f := range a.Whole {
		if len(goFiles([]string{f})) > 0 && a.Lines[f] == nil {
			if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f))); err == nil {
				n += bytes.Count(data, []byte("\n"))
			} else {
				n++
			}
		}
	}
	return n
}
