package changemutate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gitRepo makes a module in a temp dir with files committed as HEAD.
func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n"})
	write(t, dir, files)
	git(t, dir, "init", "-q")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "base")
	return dir
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_CONFIG_GLOBAL=/dev/null")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

const baseFind = `package m

// Big returns the values above the limit.
func Big(xs []int, limit int) []int {
	return nil
}

// Untouched stays as it is in every change.
func Untouched(a, b int) bool { return a > b }
`

const changedFind = `package m

// Big returns the values above the limit.
func Big(xs []int, limit int) []int {
	var out []int
	for _, x := range xs {
		if x > limit {
			out = append(out, x)
		}
	}
	return out
}

// Untouched stays as it is in every change.
func Untouched(a, b int) bool { return a > b }
`

// vacuousTest passes whatever Big returns: it checks only that nothing
// panicked and the count is not negative.
const vacuousTest = `package m

import "testing"

func TestBig(t *testing.T) {
	if got := Big([]int{1, 5, 9}, 4); len(got) < 0 {
		t.Fatal("negative")
	}
}
`

const strongTest = `package m

import (
	"slices"
	"testing"
)

func TestBig(t *testing.T) {
	if got := Big([]int{1, 4, 5, 9}, 4); !slices.Equal(got, []int{5, 9}) {
		t.Fatalf("Big = %v", got)
	}
}
`

func runCheck(t *testing.T, dir string) Report {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return Check(ctx, Options{Root: dir, Parallel: 2, Budget: 8 * time.Minute})
}

func TestCheck_VacuousTestLeavesSurvivorsOnChangedLines(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": vacuousTest})
	r := runCheck(t, dir)
	if r.Status != StatusSurvivors || len(r.Survivors()) == 0 {
		t.Fatalf("want survivors, got %s\n%s", r.Status, r.Text())
	}
	text := r.Text()
	for _, want := range []string{"find.go:7: flip comparison: `x > limit` -> `x <= limit`", "find.go:11: return zero value: `out` -> `*new([]int)`",
		"the changed tests (TestBig) still pass", "do not prove them"} {
		if !strings.Contains(text, want) {
			t.Errorf("report lacks %q:\n%s", want, text)
		}
	}
	for _, o := range r.Outcomes {
		if o.Line < 5 || o.Line > 11 {
			t.Errorf("mutant outside the changed lines 5-11: %d %s", o.Line, Describe(o.Mutant))
		}
	}
	if strings.Contains(text, "find.go:15") {
		t.Errorf("unchanged line reported:\n%s", text)
	}
}

func TestCheck_StrongTestKillsEveryMutant(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": strongTest})
	r := runCheck(t, dir)
	if r.Status != StatusPassed || r.Survived != 0 || r.Killed == 0 {
		t.Fatalf("want every mutant killed, got %s\n%s", r.Status, r.Text())
	}
	if !strings.Contains(r.Text(), "Result: passed") || strings.Contains(r.Text(), "Survived:") {
		t.Errorf("report:\n%s", r.Text())
	}
}

func TestCheck_ChangedCodeWithoutChangedTestIsNotProven(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind, "find_test.go": strongTest})
	write(t, dir, map[string]string{"find.go": strings.Replace(changedFind, "x > limit", "x >= limit", 1)})
	r := runCheck(t, dir)
	if r.Status != StatusNotProven || len(r.Outcomes) != 0 {
		t.Fatalf("want not-proven without running, got %s\n%s", r.Status, r.Text())
	}
	if !strings.Contains(r.Text(), "No changed test proves this change: find.go") || strings.Contains(r.Text(), "Result: passed") {
		t.Errorf("report:\n%s", r.Text())
	}
}

func TestCheck_NonGoChangeIsUnsupported(t *testing.T) {
	dir := gitRepo(t, map[string]string{"tool.py": "def f(a):\n    return a\n", "find.go": baseFind})
	write(t, dir, map[string]string{"tool.py": "def f(a):\n    return a > 1\n"})
	r := runCheck(t, dir)
	if r.Status != StatusNotApplicable || len(r.Outcomes) != 0 {
		t.Fatalf("got %s\n%s", r.Status, r.Text())
	}
	if !strings.Contains(r.Text(), "supports Go only; .py changes were not mutated (tool.py)") {
		t.Errorf("report:\n%s", r.Text())
	}
}

func TestCheck_TestFailingUnmutatedIsNotJudged(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	failing := strings.Replace(strongTest, "[]int{5, 9}", "[]int{1}", 1)
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": failing})
	r := runCheck(t, dir)
	if r.Status != StatusUnavailable || len(r.Outcomes) != 0 || !strings.Contains(r.Text(), "fail with no mutation applied") {
		t.Fatalf("got %s\n%s", r.Status, r.Text())
	}
}

func TestCheck_WorkTreeIsNotWritten(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": vacuousTest})
	_ = runCheck(t, dir)
	got, err := os.ReadFile(filepath.Join(dir, "find.go"))
	if err != nil || string(got) != changedFind {
		t.Fatalf("work tree changed: %v\n%s", err, got)
	}
}

// A file the build leaves out would let every mutant survive; it is named
// as not built instead, and the built file next to it is still judged.
func TestCheck_FileLeftOutOfTheBuildIsNotASurvivor(t *testing.T) {
	ignored := "//go:build ignore\n\npackage m\n\nfunc Never(a int) bool { return a > 1 }\n"
	dir := gitRepo(t, map[string]string{"find.go": baseFind, "never.go": ignored})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": vacuousTest,
		"never.go": strings.Replace(ignored, "a > 1", "a > 2", 1)})
	r := runCheck(t, dir)
	for _, o := range r.Outcomes {
		if o.File == "never.go" {
			t.Errorf("mutant of a file the build leaves out was run: %s", Describe(o.Mutant))
		}
	}
	if !strings.Contains(r.Text(), "build leaves out never.go") || r.Status != StatusSurvivors {
		t.Errorf("got %s\n%s", r.Status, r.Text())
	}
}
