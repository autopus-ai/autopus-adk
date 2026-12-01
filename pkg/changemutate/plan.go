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

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// target is one package whose changed lines have mutants, and the changed
// tests that cover it.
type target struct {
	dir      string // ./dir pattern
	absDir   string // the directory as `go list` reports it (overlay keys)
	mutants  []Planted
	tests    []string
	testPkgs []string
}

// plan is what a check will do, decided before anything runs.
type plan struct {
	targets     []*target
	noTest      []string // changed Go files with mutants and no changed test covering them
	notBuilt    []string // changed Go files this platform's build leaves out (build constraints)
	unsupported []string // changed source files in languages mutation does not cover
	tests       []string
}

// changedFiles lists the files added carries, sorted.
func changedFiles(added verifygate.Added) []string {
	var files []string
	for f := range added.Lines {
		files = append(files, f)
	}
	for f := range added.Whole {
		if added.Lines[f] == nil {
			files = append(files, f)
		}
	}
	slices.Sort(files)
	return files
}

// isGoSource is a changed non-test Go file outside vendor and testdata.
func isGoSource(f string) bool {
	return strings.HasSuffix(f, ".go") && !verifygate.IsTest(f) && !strings.HasPrefix(f, "vendor/")
}

// makePlan generates the mutants of the changed Go lines and pairs each
// package with the changed tests that can reach it.
func makePlan(ctx context.Context, root string, added verifygate.Added) (plan, error) {
	var p plan
	files := changedFiles(added)
	var tests []string
	byDir := map[string]*target{}
	for _, f := range files {
		switch {
		case strings.HasSuffix(f, "_test.go"):
			tests = append(tests, f)
		case isGoSource(f):
			src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
			if err != nil {
				continue // deleted or unreadable: nothing to break
			}
			ms := Generate(f, src, func(l int) bool { return added.Has(f, l) })
			if len(ms) == 0 {
				continue
			}
			dir := "./" + path.Dir(f)
			if path.Dir(f) == "." {
				dir = "."
			}
			if byDir[dir] == nil {
				byDir[dir] = &target{dir: dir}
			}
			byDir[dir].mutants = append(byDir[dir].mutants, ms...)
		case verifygate.IsSource(f) && !verifygate.IsTest(f):
			p.unsupported = append(p.unsupported, f)
		}
	}
	if len(byDir) == 0 {
		return p, nil
	}
	names, testPkgs := verifygate.ChangedGoTests(root, tests)
	p.tests = names
	dirs := slices.Sorted(maps.Keys(byDir))
	importOf := map[string]string{}
	for _, d := range dirs {
		listed, err := goList(ctx, root, []string{"-f", "{{.Dir}}\t{{.ImportPath}}\t{{join .GoFiles \" \"}} {{join .CgoFiles \" \"}}", d})
		if err != nil && strings.Contains(err.Error(), "build constraints exclude all Go files") {
			listed, err = []string{"\t\t"}, nil // nothing built: every file goes to notBuilt below
		}
		if err != nil {
			return p, err
		}
		if len(listed) == 0 {
			continue
		}
		fields := strings.SplitN(listed[0], "\t", 3)
		if len(fields) < 3 {
			continue
		}
		byDir[d].absDir, importOf[d] = fields[0], fields[1]
		// A file the build leaves out would let every mutant "survive".
		built := strings.Fields(fields[2])
		byDir[d].mutants = slices.DeleteFunc(byDir[d].mutants, func(m Planted) bool {
			out := !slices.Contains(built, path.Base(m.File))
			if out && !slices.Contains(p.notBuilt, m.File) {
				p.notBuilt = append(p.notBuilt, m.File)
			}
			return out
		})
		if len(byDir[d].mutants) == 0 {
			delete(byDir, d)
		}
	}
	dirs = slices.Sorted(maps.Keys(byDir))
	deps := map[string][]string{}
	for _, tp := range testPkgs {
		deps[tp], _ = goList(ctx, root, []string{"-test", "-deps", "-f", "{{.ImportPath}}", tp})
	}
	for _, dir := range dirs {
		t := byDir[dir]
		for _, tp := range testPkgs {
			if slices.ContainsFunc(deps[tp], func(d string) bool { return strings.SplitN(d, " ", 2)[0] == importOf[dir] }) {
				t.testPkgs = append(t.testPkgs, tp)
			}
		}
		if len(t.testPkgs) == 0 || len(names) == 0 {
			for _, m := range t.mutants {
				if !slices.Contains(p.noTest, m.File) {
					p.noTest = append(p.noTest, m.File)
				}
			}
			continue
		}
		t.tests = names
		p.targets = append(p.targets, t)
	}
	return p, nil
}

// goList runs `go list` in root and returns its output lines.
func goList(ctx context.Context, root string, args []string) ([]string, error) {
	res, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: "go list", Argv: append([]string{"go", "list"}, args...), Dir: root},
		nil, listTimeout)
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
	return lines, nil
}

type listError struct{ out string }

func (e *listError) Error() string { return "go list failed: " + firstLine(e.out) }

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
