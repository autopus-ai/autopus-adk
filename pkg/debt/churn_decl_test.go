package debt

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// twoPins are two lines of one shape: line 5 edited four times, line 7
// three times.
func twoPins(t *testing.T) *churnRepo {
	r := newChurnRepo(t)
	b := func(x, y string) string {
		return fmt.Sprintf("package a\n\nfunc TestA(t *testing.T) {\n\tgot := f(\"a\")\n\tassert.Equal(t, %q, got)\n\tgot = f(\"b\")\n\tassert.Equal(t, %q, got)\n}\n", x, y)
	}
	for _, p := range [][2]string{{"a1", "b1"}, {"a2", "b2"}, {"a3", "b3"}, {"a4", "b4"}, {"a5", "b4"}} {
		r.commit("a_test.go", b(p[0], p[1]))
	}
	return r
}

func declare(t *testing.T, r *churnRepo, rows ...string) {
	t.Helper()
	write(t, r.root, FalsePositivesPath, FalsePositivesHeader+"\n"+strings.Join(rows, "\n")+"\n")
}

func TestChurnedPinsDeclarationTakesItsLine(t *testing.T) {
	r := twoPins(t)
	items := churnItems(t, r.root)
	require.Len(t, items, 2)
	require.Equal(t, DeclKey(items[0]), DeclKey(items[1]), "one shape, one declaration key")
	key := EscapeKey(DeclKey(items[0]))
	declare(t, r, key+"\ta_test.go:7\t\tthe second call's value is the subject")
	got := churnLines(t, r.root)
	assert.Equal(t, []string{"a_test.go:5"}, keysOf(got), "the row takes line 7, not the first item of its key")
	declare(t, r, key+"\ta_test.go:5\t\tthe first call's value is the subject")
	assert.Equal(t, []string{"a_test.go:7"}, keysOf(churnLines(t, r.root)), "positive control: line 5")
}

func keysOf(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// A row is stale only once its line's shape is gone from its file, not
// when the pin is under the threshold; a reason-less row is bad.
func TestChurnedPinsDeclarationStaleness(t *testing.T) {
	r := twoPins(t)
	items := churnItems(t, r.root)
	key := EscapeKey(DeclKey(items[0]))
	other := EscapeKey(churnKey("a_test.go", "no such shape"))
	declare(t, r, key+"\ta_test.go:5\t\tsubject", other+"\ta_test.go:9\t\tgone", key+"\ta_test.go:7\t\t")

	got, err := ChurnedPins(t.Context(), r.root, 90, 10) // nothing reaches ten edits
	require.NoError(t, err)
	var texts []string
	for _, it := range got {
		texts = append(texts, string(it.Kind)+" "+it.Text)
	}
	require.Len(t, got, 2, strings.Join(texts, "\n"))
	assert.Contains(t, got[0].Text, "matches no line of its shape")
	assert.Contains(t, got[0].Text, EscapeKey(dropFileKey(churnKey("a_test.go", "no such shape"))), "only the row whose shape is gone is stale")
	assert.Contains(t, got[1].Text, "needs a reason")

	// The scan never judges churned-pin rows; its own stale rows (a
	// duplicate's, an orphan's) in the same file are reported.
	declare(t, r, key+"\ta_test.go:5\t\tsubject", other+"\ta_test.go:9\t\tgone", key+"\ta_test.go:7\t\t",
		`duplicate\u0000deadbeef`+"\ta.go:1\t\tgone", `orphan\u0000uncalled-code\u0000Gone`+"\ta.go:1\t\tgone")
	fp := loadFalsePositives(r.root)
	scan, orphans := fp.apply(nil, false), fp.apply(nil, true)
	require.Len(t, scan, 1)
	assert.Contains(t, scan[0].Text, "duplicate")
	require.Len(t, orphans, 1)
	assert.Contains(t, orphans[0].Text, "Gone")
	assert.Empty(t, fp.bad)
	assert.Len(t, fp.badChurn, 1)
}

// The key holds no file: a row follows its pin through a rename, and the
// full key printed by --json is accepted too.
func TestChurnedPinsDeclarationFollowsRename(t *testing.T) {
	r := newChurnRepo(t)
	for n := 1; n <= 4; n++ {
		r.commit("old_test.go", fmt.Sprintf("package a\nvar want = \"0.%d.0\"\n", n))
	}
	items := churnItems(t, r.root)
	require.Len(t, items, 1)
	declare(t, r, EscapeKey(items[0].Key)+"\told_test.go:2\t\tthe version is the subject")
	assert.Empty(t, churnItems(t, r.root), "the full key declares it")
	r.git("mv", "old_test.go", "new_test.go")
	r.commit()
	assert.Empty(t, churnItems(t, r.root), "the row follows the renamed file")
	declare(t, r)
	assert.Len(t, churnItems(t, r.root), 1, "positive control: undeclared it is reported")
}
