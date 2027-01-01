package changemutate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

type testGroup struct {
	pattern, pkg string
	names        []string
}

func declarations(src []byte, dst map[string]string) error {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "", src, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || !verifygate.IsGoTest(fn) {
			continue
		}
		name := fn.Name.Name
		if _, dup := dst[name]; dup {
			return fmt.Errorf("ambiguous test name %s", name)
		}
		dst[name] = f.Name.Name + " " + string(src[fs.Position(fn.Pos()).Offset:fs.Position(fn.End()).Offset])
	}
	return nil
}

// Read declarations by package, not just filename. A test moved to a
// different file in the same package is still an existing test.
func testOrigins(ctx context.Context, dir, base string, active []string) (map[string]string, error) {
	git := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir
		return cmd.Output()
	}
	files, err := git("ls-tree", "--name-only", "-z", base)
	if err != nil {
		return nil, err
	}
	diff, err := git("diff", "--relative", "--no-renames", "--no-ext-diff", "--name-only", "-z", base, "--", ".")
	if err != nil {
		return nil, err
	}
	changed := strings.Split(string(diff), "\x00")
	old, now := map[string]string{}, map[string]string{}
	for file := range strings.SplitSeq(string(files), "\x00") {
		if !strings.HasSuffix(file, "_test.go") {
			continue
		}
		var data []byte
		if slices.Contains(changed, file) {
			data, err = git("cat-file", "blob", base+":./"+file)
		} else if slices.Contains(active, file) {
			data, err = os.ReadFile(filepath.Join(dir, file))
		} else {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := declarations(data, old); err != nil {
			return nil, err
		}
	}
	for _, file := range active {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return nil, err
		}
		if err := declarations(data, now); err != nil {
			return nil, err
		}
	}
	for name, body := range now {
		switch prev, ok := old[name]; {
		case !ok:
			now[name] = "new"
		case prev != body:
			now[name] = "edited"
		default:
			now[name] = "existing"
		}
		delete(old, name)
	}
	if len(old) > 0 {
		return nil, errors.New("removed or renamed tests make new test identity ambiguous")
	}
	return now, nil
}

func compareBase(ctx context.Context, o Options) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--verify", "--end-of-options", o.Base+"^{commit}")
	cmd.Dir = o.Root
	sha, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("cannot resolve comparison base %q: %w", o.Base, err)
	}
	return strings.TrimSpace(string(sha)), nil
}

func (p *plan) prepareComparison(ctx context.Context, o Options) error {
	if !o.CompareExisting {
		return nil
	}
	if p.pairError != nil {
		return p.pairError
	}
	for _, t := range p.targets {
		if err := t.comparisonGroups(ctx, o); err != nil {
			return err
		}
	}
	return nil
}

func (t *target) comparisonGroups(ctx context.Context, o Options) error {
	t.origins = map[goTest]string{}
	if !slices.Contains(t.testPkgs, t.dir) {
		t.testPkgs = append(t.testPkgs, t.dir)
	}
	t.tests = nil
	for _, pattern := range t.testPkgs {
		lines, err := goList(ctx, t.modDir, o.Tags, "-f", `{{.ImportPath}}{{range .TestGoFiles}}{{"\n"}}{{.}}{{end}}{{range .XTestGoFiles}}{{"\n"}}{{.}}{{end}}`, pattern)
		if err != nil {
			return err
		}
		pkg := lines[0]
		origins, err := testOrigins(ctx, filepath.Join(t.modDir, pattern), o.Base, lines[1:])
		if err != nil {
			return fmt.Errorf("%s: %w", pkg, err)
		}
		existing, fresh := testGroup{pattern: pattern, pkg: pkg}, testGroup{pattern: pattern, pkg: pkg}
		for _, name := range slices.Sorted(maps.Keys(origins)) {
			t.origins[goTest{pkg, name}] = origins[name]
			t.tests = append(t.tests, name)
			if origins[name] == "new" {
				fresh.names = append(fresh.names, name)
			} else {
				existing.names = append(existing.names, name)
			}
		}
		for _, g := range []testGroup{existing, fresh} {
			if len(g.names) > 0 {
				t.groups = append(t.groups, g)
			}
		}
	}
	return nil
}

// Use separate test processes for each package and cohort, keeping the
// overlay and the timeout shared. A failing process must name its failing test.
func runGroups(ctx context.Context, o Options, t *target, overlay string, timeout time.Duration) (testRun, error) {
	started := time.Now()
	var all testRun
	for _, g := range t.groups {
		group := target{modDir: t.modDir, testPkgs: []string{g.pattern}, tests: g.names}
		res, err := runTests(ctx, o, &group, overlay, timeout-time.Since(started), true)
		if err != nil || res.TimedOut {
			return res, err
		}
		all.Output = append(all.Output, res.Output...)
		if res.Exit != 0 {
			all.Exit = res.Exit
		}
		results := verifygate.GoTestOutcomes(res.Output)
		failed := false
		for _, name := range g.names {
			switch results[g.pkg+"."+name].Action {
			case "pass":
			case "fail":
				failed = true
			default:
				all.uncertain = true
			}
		}
		all.uncertain = all.uncertain || failed != (res.Exit != 0) || bytes.Contains(res.Output, []byte("panic: test timed out after "))
		for _, result := range results {
			all.uncertain = all.uncertain || result.Skipped
		}
	}
	all.took = time.Since(started)
	return all, nil
}

func (v *ValueReport) additional() {
	detected := map[int]bool{}
	for _, row := range v.Tests {
		if row.Origin == "existing" || row.Origin == "edited" {
			for _, n := range row.Detected {
				detected[n] = true
			}
		}
	}
	for i := range v.Tests {
		row := &v.Tests[i]
		if row.Origin != "new" {
			continue
		}
		row.Additional = []int{}
		for _, n := range row.Detected {
			if !detected[n] {
				row.Additional = append(row.Additional, n)
			}
		}
		row.ReviewCandidate = len(row.Detected) > 0 && len(row.Additional) == 0
	}
}
