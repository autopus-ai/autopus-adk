package debt

import (
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func churnLines(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, it := range churnItems(t, root) {
		out[fmt.Sprintf("%s:%d", it.File, it.Line)] = it.Text
	}
	return out
}

// Two lines of the same text bumped together are two pins.
func TestChurnedPinsKeepsIdenticalLinesApart(t *testing.T) {
	r := newChurnRepo(t)
	for n := 1; n <= 7; n++ {
		line := fmt.Sprintf("\tassert.Equal(t, \"0.%d.0\", V)\n", n)
		r.commit("v_test.go", "package a\nfunc TestA(t *testing.T) {\n"+line+"}\nfunc TestB(t *testing.T) {\n"+line+"}\n")
	}
	got := churnLines(t, r.root)
	require.Len(t, got, 2, "%v", got)
	assert.Contains(t, got["v_test.go:3"], "edited 6 times")
	assert.Contains(t, got["v_test.go:6"], "edited 6 times")
}

// A deleted file, a deleted line and a change of shape end a line's
// history; the same text later starts from zero.
func TestChurnedPinsEndsAtDeletionAndShapeChange(t *testing.T) {
	body := func(l string) string { return "package a\nfunc TestS(t *testing.T) {\n\t" + l + "\n}\n" }
	for name, steps := range map[string][]string{
		"file deleted":   {"assert.Equal(t, 1, f())", "assert.Equal(t, 2, f())", "assert.Equal(t, 3, f())", "", "assert.Equal(t, 3, f())", "assert.Equal(t, 4, f())"},
		"shape and back": {"assert.Equal(t, 3, x)", "assert.Equal(t, 4, x)", "assert.Equal(t, 5, x)", "require.Equal(t, 5, x)", "assert.Equal(t, 5, x)", "assert.Equal(t, 6, x)"},
		"line deleted":   {"assert.Equal(t, 3, x)", "assert.Equal(t, 4, x)", "assert.Equal(t, 5, x)", "x := 0", "x := 0\n\tassert.Equal(t, 5, x)", "x := 0\n\tassert.Equal(t, 6, x)"},
		// Positive control: the same steps without the break make a pin.
		"control": {"assert.Equal(t, 3, x)", "assert.Equal(t, 4, x)", "assert.Equal(t, 5, x)", "assert.Equal(t, 5, x)", "assert.Equal(t, 5, x)", "assert.Equal(t, 6, x)"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newChurnRepo(t)
			for _, l := range steps {
				if l == "" {
					r.git("rm", "-q", "s_test.go")
					r.git("commit", "-q", "-m", "del")
					continue
				}
				r.commit("s_test.go", body(l))
			}
			got := churnLines(t, r.root)
			if name == "control" {
				assert.Len(t, got, 1, "%v", got)
				return
			}
			assert.Empty(t, got)
		})
	}
}

// Changing only white space is no edit.
func TestChurnedPinsIgnoresWhiteSpace(t *testing.T) {
	r := newChurnRepo(t)
	for _, l := range []string{"x := 3", "x  := 3", "x   :=  3", "x := 3 ", "x :=\t3"} {
		r.commit("w_test.go", "package a\nfunc f() {\n\t"+l+"\n}\n")
	}
	assert.Empty(t, churnLines(t, r.root))
	r.commit("w_test.go", "package a\nfunc f() {\n\tx := 4\n}\n")
	r.commit("w_test.go", "package a\nfunc f() {\n\tx := 5\n}\n")
	r.commit("w_test.go", "package a\nfunc f() {\n\tx := 6\n}\n")
	assert.Len(t, churnLines(t, r.root), 1, "positive control: three literal edits")
}

// The output format is pinned against the user's git configuration.
func TestChurnedPinsUnderGitConfig(t *testing.T) {
	r := newChurnRepo(t)
	for n := 1; n <= 4; n++ {
		r.commit("a_test.go", fmt.Sprintf("package a\nfunc TestA(t *testing.T) {\n\tassert.Equal(t, %d, a())\n\tx := 1\n\tassert.Equal(t, \"s%d\", b())\n}\n", n, n),
			"my pkg/z_test.go", fmt.Sprintf("package a\nvar zz = %d\n", n))
	}
	want := map[string]bool{"a_test.go:3": true, "a_test.go:5": true, "my pkg/z_test.go:2": true}
	keys := func() map[string]bool {
		out := map[string]bool{}
		for k := range churnLines(t, r.root) {
			out[k] = true
		}
		return out
	}
	assert.Equal(t, want, keys(), "positive control: plain config")
	for _, kv := range [][2]string{{"diff.noprefix", "true"}, {"diff.dstPrefix", "new/"}, {"diff.mnemonicPrefix", "true"},
		{"diff.interHunkContext", "3"}, {"diff.suppressBlankEmpty", "true"}} {
		r.git("config", kv[0], kv[1])
		assert.Equal(t, want, keys(), kv[0])
		r.git("config", "--unset", kv[0])
	}
	t.Setenv("GIT_DIFF_OPTS", "-u3")
	assert.Equal(t, want, keys(), "GIT_DIFF_OPTS")
}

func TestChurnLogWindow(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	args := strings.Join(churnLogArgs("/r", 90, now), " ")
	assert.Contains(t, args, fmt.Sprintf("--since=@%d", now.Add(-90*24*time.Hour).Unix()))
	assert.NotContains(t, strings.Join(churnLogArgs("/r", 36500, now), " "), "--since", "a window past the epoch reads all history")
	assert.NotContains(t, strings.Join(churnLogArgs("/r", 1_000_000, now), " "), "--since", "a window that overflows a duration reads all history")
	assert.Equal(t, []string{"A=1", "PATH=x"}, churnEnv([]string{"A=1", "GIT_DIFF_OPTS=-u3", "PATH=x"}))
}

func TestChurnShape(t *testing.T) {
	goLang, ts, py := churnLangOf("a_test.go"), churnLangOf("a.test.ts"), churnLangOf("test_a.py")
	for _, c := range []struct {
		line        string
		lang        churnLang
		code, shape string
	}{
		{`assert.Len(t, files, 4, "should generate 4 files")`, goLang, `assert.Len(t, files, 4, "should generate 4 files")`, `assert.Len(t, files, N, S)`},
		{`x := 0x1F + 1e-3 + 1_000 + 2.5 // was 3`, goLang, `x := 0x1F + 1e-3 + 1_000 + 2.5`, `x := N + N + N + N`},
		{"v := `C:\\` + v2", goLang, "v := `C:\\` + v2", `v := S + v2`},
		{"expect(m).toBe(`Created ${len(a)} files`);", ts, "expect(m).toBe(`Created ${len(a)} files`);", "expect(m).toBe(S${len(a)}S);"},
		{`assert r.msg == f"count {r.count()} of {{n}}"  # pinned`, py, `assert r.msg == f"count {r.count()} of {{n}}"`, `assert r.msg == fS{r.count()}S`},
		{`assert r.msg == "count {n}"`, py, `assert r.msg == "count {n}"`, `assert r.msg == S`},
		{`*p = 3`, goLang, `*p = 3`, `*p = N`},
		{`* returns 3 items`, goLang, ``, ``},
		{`// 21 skills`, goLang, ``, ``},
		{`# 21 skills`, py, ``, ``},
		{`a := f(/* 3 */ 4)`, goLang, `a := f( 4)`, `a := f( N)`},
	} {
		code, shape := churnShape(c.line, c.lang)
		assert.Equal(t, c.code, code, c.line)
		assert.Equal(t, c.shape, shape, c.line)
	}
}

// A pin whose line was deleted is not revived by the same text added later
// as a new line elsewhere in the file.
func TestChurnedPinsDeletedLineStaysEnded(t *testing.T) {
	r := newChurnRepo(t)
	for n := 3; n <= 6; n++ {
		r.commit("d_test.go", fmt.Sprintf("package a\nfunc TestA(t *testing.T) {\n\tassert.Equal(t, %d, n)\n}\n", n))
	}
	require.Len(t, churnLines(t, r.root), 1, "positive control: the pin")
	r.commit("d_test.go", "package a\nfunc TestA(t *testing.T) {\n}\n")
	r.commit("d_test.go", "package a\nfunc TestA(t *testing.T) {\n}\n\nfunc TestB(t *testing.T) {\n\tassert.Equal(t, 6, n)\n}\n")
	assert.Empty(t, churnLines(t, r.root))
}

// Of two lines of one text, an edit continues the one at its line number,
// whichever reached the text first.
func TestChurnedPinsTakesTheLineAtItsPosition(t *testing.T) {
	body := func(a, b int) string {
		return fmt.Sprintf("package a\nfunc TestA(t *testing.T) {\n\tassert.Equal(t, %d, V)\n\tx := 1\n\ty := 2\n\tz := 3\n\tassert.Equal(t, %d, V)\n}\n", a, b)
	}
	r := newChurnRepo(t)
	// Line 7 reaches the text 4 first in both files; then line 7 (p) or
	// line 3 (q) goes on alone.
	p := [][2]int{{1, 1}, {2, 2}, {2, 3}, {2, 4}, {4, 4}, {4, 5}, {4, 6}, {4, 7}}
	q := [][2]int{{1, 1}, {2, 2}, {2, 3}, {2, 4}, {4, 4}, {5, 4}, {6, 4}, {7, 4}}
	for i := range q {
		pi := p[min(i, len(p)-1)]
		r.commit("p_test.go", body(pi[0], pi[1]), "q_test.go", body(q[i][0], q[i][1]))
	}
	got := churnLines(t, r.root)
	assert.Equal(t, []string{"p_test.go:7", "q_test.go:3", "q_test.go:7"}, churnSortedKeys(got))
	assert.Contains(t, got["p_test.go:7"], "edited 6 times", "%v", got)
	assert.Contains(t, got["q_test.go:3"], "edited 5 times", "%v", got)
	assert.Contains(t, got["q_test.go:7"], "edited 3 times", "%v", got)
}

func churnSortedKeys(m map[string]string) []string {
	out := keysOf(m)
	sort.Strings(out)
	return out
}
