package changemutate

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/mutate"
)

func checkWith(t *testing.T, o Options) Report {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if o.Budget == 0 {
		o.Budget = 8 * time.Minute
	}
	return Check(ctx, o)
}

// M2: a run with mutants left out never says "passed" or "all".
func TestReport_NotRunIsNeverAPass(t *testing.T) {
	m := mutate.Mutant{File: "a.go", Line: 1, Operator: OpFlipConstant}
	r := Report{Outcomes: []mutate.Outcome{{Mutant: m, Verdict: mutate.Killed}, {Mutant: m, Verdict: NotRun}}}.finish()
	if r.Status != StatusIncomplete || strings.Contains(r.Text(), "passed") || strings.Contains(r.Text(), "killed all") {
		t.Errorf("status %s:\n%s", r.Status, r.Text())
	}
	if !strings.Contains(r.Text(), "1 were not run; this is not a pass") {
		t.Errorf("counts missing:\n%s", r.Text())
	}
	capped := Report{Outcomes: []mutate.Outcome{{Mutant: m, Verdict: mutate.Killed}}, Capped: 3}.finish()
	if capped.Status != StatusIncomplete {
		t.Errorf("capped run status %s", capped.Status)
	}
	// Positive control: everything run and killed is a pass.
	all := Report{Outcomes: []mutate.Outcome{{Mutant: m, Verdict: mutate.Killed}}}.finish()
	if all.Status != StatusPassed || !strings.Contains(all.Text(), "killed all 1 mutants") {
		t.Errorf("status %s:\n%s", all.Status, all.Text())
	}
}

// M7: an unknown base, or a shallow clone's parent, is not "nothing to
// mutate".
func TestCheck_UnknownBaseIsNotChecked(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": strongTest})
	r := checkWith(t, Options{Root: dir, Base: "no-such-ref"})
	if r.Status != StatusUnavailable || !strings.Contains(r.Text(), `base "no-such-ref" is not a commit`) {
		t.Fatalf("status %s:\n%s", r.Status, r.Text())
	}
	if r := checkWith(t, Options{Root: dir, Base: "HEAD"}); r.Status != StatusPassed {
		t.Fatalf("positive control: HEAD %s\n%s", r.Status, r.Text())
	}
}

// M4: a changed test a build tag keeps out did not run; it is not called
// vacuous, and with the tag it judges the change.
func TestCheck_ChangedTestThatDidNotRunIsNotBlamed(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	tagged := "//go:build integration\n\n" + strongTest
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": tagged})
	r := checkWith(t, Options{Root: dir})
	if r.Status != StatusNotProven || len(r.Survivors()) != 0 {
		t.Fatalf("status %s:\n%s", r.Status, r.Text())
	}
	if !strings.Contains(r.Text(), "TestBig") || !strings.Contains(r.Text(), "did not run") {
		t.Errorf("report:\n%s", r.Text())
	}
	if r := checkWith(t, Options{Root: dir, Tags: "integration"}); r.Status != StatusPassed {
		t.Fatalf("positive control with the tag: %s\n%s", r.Status, r.Text())
	}
	skipped := strings.Replace(strongTest, "func TestBig(t *testing.T) {", "func TestBig(t *testing.T) {\n\tt.Skip(\"later\")", 1)
	write(t, dir, map[string]string{"find_test.go": skipped})
	if r := checkWith(t, Options{Root: dir}); len(r.Survivors()) != 0 || !strings.Contains(r.Text(), "did not run") {
		t.Fatalf("t.Skip blamed: %s\n%s", r.Status, r.Text())
	}
}

// M5: a file moved with git mv and edited on one line is mutated on that
// line only.
func TestCheck_RenamedFileMutatesOnlyTheEditedLine(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": changedFind, "find_test.go": strongTest})
	git(t, dir, "mv", "find.go", "found.go")
	write(t, dir, map[string]string{"found.go": strings.Replace(changedFind, "x > limit", "x >= limit+1", 1),
		"find_test.go": strongTest + "\nfunc TestMore(t *testing.T) {}\n"})
	r := checkWith(t, Options{Root: dir})
	if len(r.Outcomes) == 0 {
		t.Fatalf("positive control: the edited line has mutants\n%s", r.Text())
	}
	for _, o := range r.Outcomes {
		if o.File != "found.go" || o.Line != 7 {
			t.Errorf("moved, unchanged line mutated: %s:%d %s", o.File, o.Line, Describe(o.Mutant))
		}
	}
}

// M6: a nested module (tools/go.mod) no longer aborts the check; each
// module runs its own go commands, and a module without go.mod at the
// root (backend/) works.
func TestCheck_NestedModulesAreCheckedEach(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind,
		"tools/go.mod": "module example.com/tools\n\ngo 1.22\n", "tools/find.go": strings.Replace(baseFind, "package m", "package tools", 1)})
	toolsFind := strings.Replace(changedFind, "package m", "package tools", 1)
	toolsTest := strings.Replace(vacuousTest, "package m", "package tools", 1)
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": strongTest,
		"tools/find.go": toolsFind, "tools/find_test.go": toolsTest})
	r := checkWith(t, Options{Root: dir})
	var rootKilled, toolsSurvived bool
	for _, o := range r.Outcomes {
		rootKilled = rootKilled || (o.File == "find.go" && o.Verdict == mutate.Killed)
		toolsSurvived = toolsSurvived || (o.File == "tools/find.go" && o.Verdict == mutate.Survived)
	}
	if !rootKilled || !toolsSurvived || r.Unavailable != "" {
		t.Fatalf("root killed %v, tools survived %v\n%s", rootKilled, toolsSurvived, r.Text())
	}
}

// M9: other languages say unsupported, vendored Go says vendored.
func TestCheck_LanguagesAndVendoredCodeAreNamed(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"App.java": "class App {}\n", "View.swift": "let x = 1\n", "run.sh": "echo hi\n",
		"vendor/lib/lib.go": "package lib\n\nfunc F(a int) bool { return a > 1 }\n"})
	text := checkWith(t, Options{Root: dir}).Text()
	for _, want := range []string{"supports Go only; .java, .sh, .swift changes", "vendored or fixture Go code is not mutated (vendor/lib/lib.go)"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, ".go changes were not mutated") {
		t.Errorf("vendored Go called an unsupported language:\n%s", text)
	}
}

// Deletions only: said, not silent.
func TestCheck_DeletionOnlyIsSaid(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": changedFind, "find_test.go": strongTest})
	write(t, dir, map[string]string{"find.go": strings.Replace(changedFind, "\t\tif x > limit {\n\t\t\tout = append(out, x)\n\t\t}\n", "\t\tout = append(out, x)\n", 1)})
	r := checkWith(t, Options{Root: dir})
	if strings.Contains(r.Text(), "deletions are not mutated") {
		t.Fatalf("an edit that adds a line is not deletion-only:\n%s", r.Text())
	}
	write(t, dir, map[string]string{"find.go": strings.Replace(changedFind, "// Big returns the values above the limit.\n", "", 1)})
	if text := checkWith(t, Options{Root: dir}).Text(); !strings.Contains(text, "deletions are not mutated (no line is left to break) (find.go)") {
		t.Fatalf("deletion-only not said:\n%s", text)
	}
}

// The Stop hook's line cap: over it, nothing runs and the report says so.
func TestCheck_MaxLinesSkipsALargeChange(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": vacuousTest})
	r := checkWith(t, Options{Root: dir, MaxLines: 3})
	if r.Status != StatusTooLarge || len(r.Outcomes) != 0 || r.TooLarge != 7 {
		t.Fatalf("status %s lines %d\n%s", r.Status, r.TooLarge, r.Text())
	}
	if r := checkWith(t, Options{Root: dir, MaxLines: 40}); r.Status != StatusSurvivors {
		t.Fatalf("positive control under the cap: %s", r.Status)
	}
}

// M3: mutants of one package run one after another. The test below fails
// whenever another run of it overlaps (a fixed shared path), so running
// them concurrently turned survivors into false kills.
func TestCheck_SamePackageMutantsDoNotOverlap(t *testing.T) {
	shared := filepath.Join(t.TempDir(), "shared")
	overlapTest := `package m

import (
	"os"
	"strconv"
	"testing"
	"time"
)

func TestBig(t *testing.T) {
	_ = Big([]int{1}, 0)
	mine := strconv.Itoa(os.Getpid())
	if err := os.WriteFile(` + "`" + shared + "`" + `, []byte(mine), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1500 * time.Millisecond)
	if got, _ := os.ReadFile(` + "`" + shared + "`" + `); string(got) != mine {
		t.Fatal("another run overlapped")
	}
}
`
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": overlapTest})
	r := checkWith(t, Options{Root: dir, Parallel: 4})
	if r.Killed != 0 || r.Survived < 2 {
		t.Fatalf("overlapping runs: %d killed, %d survived\n%s", r.Killed, r.Survived, r.Text())
	}
}

func TestMain(m *testing.M) {
	// Fixture repositories must not inherit a global git config.
	_ = os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	os.Exit(m.Run())
}
