package debt

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// churnRepo is a git repository whose commits carry a fixed identity, so
// the test does not depend on the machine's git configuration.
type churnRepo struct {
	t    *testing.T
	root string
}

func newChurnRepo(t *testing.T) *churnRepo {
	t.Helper()
	r := &churnRepo{t: t, root: t.TempDir()}
	r.git("init", "-q")
	return r
}

func (r *churnRepo) git(args ...string) {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", r.root, "-c", "user.name=t", "-c", "user.email=t@example.com",
		"-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	require.NoError(r.t, err, string(out))
}

// commit writes each file (path, content pairs) and commits them.
func (r *churnRepo) commit(files ...string) {
	r.t.Helper()
	for i := 0; i < len(files); i += 2 {
		write(r.t, r.root, files[i], files[i+1])
	}
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "c")
}

// pinTest is a test file whose three lines take n: a literal-only pin, a
// line whose call is renamed once in between (structural), and a line
// deleted at the end when gone is set.
func pinTest(n int, renamed, gone bool, extra string) string {
	call := "assert.Equal"
	if renamed {
		call = "require.Equal"
	}
	s := "package a\n\n" + extra + "func TestA(t *testing.T) {\n" +
		fmt.Sprintf("\tassert.Len(t, files, %d, \"should generate %d files\")\n", n, n) +
		fmt.Sprintf("\t%s(t, \"v0.%d.0\", version)\n", call, n)
	if !gone {
		s += fmt.Sprintf("\tassert.Equal(t, %d, len(skills))\n", n)
	}
	return s + "}\n"
}

func churnItems(t *testing.T, root string) []Item {
	t.Helper()
	items, err := ChurnedPins(context.Background(), root, 90, 3)
	require.NoError(t, err)
	return items
}

func TestChurnedPinsFollowsLiteralOnlyEdits(t *testing.T) {
	r := newChurnRepo(t)
	r.commit("a_test.go", pinTest(3, false, false, ""))
	r.commit("a_test.go", pinTest(4, false, false, ""))
	r.commit("a_test.go", pinTest(5, true, false, "")) // the version line changes shape here
	r.commit("a_test.go", pinTest(6, true, false, "")) // third literal edit of the pin
	r.commit("a_test.go", pinTest(7, true, true, ""))  // the skills line is deleted after three edits
	// Lines added above move the pin; its current line is reported.
	r.commit("a_test.go", pinTest(7, true, true, "// moved\n// down\n"))

	items := churnItems(t, r.root)
	require.Len(t, items, 1, "%v", items)
	it := items[0]
	assert.Equal(t, KindChurnedPin, it.Kind)
	assert.Equal(t, "a_test.go", it.File)
	assert.Equal(t, 6, it.Line)
	assert.Equal(t, "edited 4 times in 90 days, only the literal changed (last: 6 → 7)", it.Text)
	assert.Equal(t, churnKey("a_test.go", churnMask(`assert.Len(t, files, N, S)`)), it.Key)

	// Positive control for the structural line: with the rename gone, the
	// version line is followed through all four edits too.
	r2 := newChurnRepo(t)
	for n := 3; n <= 7; n++ {
		r2.commit("a_test.go", pinTest(n, false, false, ""))
	}
	got := map[int]string{}
	for _, it := range churnItems(t, r2.root) {
		got[it.Line] = it.Text
	}
	assert.Len(t, got, 3, "%v", got)
	assert.Contains(t, got[5], `"v0.6.0" → "v0.7.0"`)
	assert.Contains(t, got[6], "edited 4 times")
}

func TestChurnedPinsThreshold(t *testing.T) {
	r := newChurnRepo(t)
	for n := 3; n <= 5; n++ {
		r.commit("a_test.go", pinTest(n, false, false, ""))
	}
	assert.Empty(t, churnItems(t, r.root), "two edits are under the threshold of three")
	r.commit("a_test.go", pinTest(6, false, false, ""))
	assert.Len(t, churnItems(t, r.root), 3, "the third edit reaches it")
}

func TestChurnedPinsSkipsProductTestdataAndComments(t *testing.T) {
	r := newChurnRepo(t)
	for n := 3; n <= 6; n++ {
		line := fmt.Sprintf("x := %d\n", n)
		r.commit("a.go", line, "testdata/b_test.go", line, "pkg/testdata/c.spec.ts", line,
			"d_test.go", fmt.Sprintf("// counts %d skills\n", n), "e.test.ts", line, "test_f.py", line)
	}
	files := map[string]bool{}
	for _, it := range churnItems(t, r.root) {
		files[it.File] = true
	}
	assert.Equal(t, map[string]bool{"e.test.ts": true, "test_f.py": true}, files)
}

func TestChurnedPinsFollowsRenames(t *testing.T) {
	r := newChurnRepo(t)
	r.commit("old_test.go", pinTest(3, false, false, ""))
	r.commit("old_test.go", pinTest(4, false, false, ""))
	r.git("mv", "old_test.go", "new_test.go")
	r.commit()
	r.commit("new_test.go", pinTest(5, false, false, ""))
	r.commit("new_test.go", pinTest(6, false, false, ""))
	items := churnItems(t, r.root)
	require.NotEmpty(t, items)
	for _, it := range items {
		assert.Equal(t, "new_test.go", it.File)
		assert.Contains(t, it.Text, "edited 3 times")
	}
}

// A hunk line whose content starts with "++" shows as "+++" in the patch;
// it must not be taken for a file header that ends the file's hunks.
func TestChurnedPinsReadsHunksByCount(t *testing.T) {
	r := newChurnRepo(t)
	for n := 3; n <= 6; n++ {
		r.commit("a_test.go", fmt.Sprintf("var s = `\n++ step %d\n`\nvar n = %d\n", n, n))
	}
	items := churnItems(t, r.root)
	require.Len(t, items, 2, "%v", items)
	assert.Equal(t, 2, items[0].Line)
	assert.Equal(t, 4, items[1].Line)
}

func TestChurnedPinsDeclaredFalsePositive(t *testing.T) {
	r := newChurnRepo(t)
	for n := 3; n <= 6; n++ {
		r.commit("a_test.go", pinTest(n, false, true, ""))
	}
	items := churnItems(t, r.root)
	require.Len(t, items, 2)
	row := EscapeKey(DeclKey(items[0])) + "\ta_test.go:5\t\tthe release tag is the subject of this test\n"
	stale := EscapeKey(churnKey("a_test.go", "gone")) + "\ta_test.go:9\t\tno longer there\n"
	noReason := EscapeKey(DeclKey(items[1])) + "\ta_test.go:6\t\t\n"
	write(t, r.root, FalsePositivesPath, FalsePositivesHeader+"\n"+row+stale+noReason)

	got := churnItems(t, r.root)
	var kinds []string
	for _, it := range got {
		kinds = append(kinds, string(it.Kind)+" "+it.Text)
	}
	require.Len(t, got, 3, strings.Join(kinds, "\n"))
	assert.Equal(t, items[1].Key, got[0].Key, "the undeclared pin stays")
	assert.Equal(t, KindDeclaration, got[1].Kind)
	assert.Contains(t, got[1].Text, "matches no item")
	assert.Equal(t, KindDeclaration, got[2].Kind)
	assert.Contains(t, got[2].Text, "needs a reason")

	// The scan judges no churned-pin row: neither as stale nor as bad.
	fp := loadFalsePositives(r.root)
	assert.Empty(t, fp.apply(nil, false))
	assert.Empty(t, fp.apply(nil, true))
	assert.Empty(t, fp.bad)
	assert.Len(t, fp.badChurn, 1)
}

func TestChurnChangeCutsToTheDifference(t *testing.T) {
	assert.Equal(t, "3 → 4", churnChange("assert.Len(t, x, 3)", "assert.Len(t, x, 4)"))
	assert.Equal(t, `...opus-adk_0.58.0_windows_a... → ...opus-adk_0.59.0_windows_a...`,
		churnChange(`f("dist/release/autopus-adk_0.58.0_windows_arm64.tar.gz")`, `f("dist/release/autopus-adk_0.59.0_windows_arm64.tar.gz")`))
	minus, plus, ok := hunkCounts("@@ -12 +12,0 @@ func A()")
	assert.True(t, ok)
	assert.Equal(t, []int{1, 0}, []int{minus, plus})
}

func TestChurnedPinsWithoutHistory(t *testing.T) {
	r := newChurnRepo(t)
	items, err := ChurnedPins(context.Background(), r.root, 90, 3)
	require.NoError(t, err, "a repository without commits has nothing churned")
	assert.Empty(t, items)
	_, err = ChurnedPins(context.Background(), t.TempDir(), 90, 3)
	assert.NoError(t, err, "outside git there is no history either")
}
