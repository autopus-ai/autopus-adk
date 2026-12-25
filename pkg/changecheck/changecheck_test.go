package changecheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
)

func put(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	}
}

func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	put(t, dir, files)
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "base"}} {
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	return dir
}

func found(t *testing.T, dir string, kind debt.Kind) []string {
	t.Helper()
	items, err := Check(t.Context(), dir, "HEAD")
	require.NoError(t, err)
	var out []string
	for _, it := range items {
		if it.Kind == kind {
			out = append(out, strings.TrimPrefix(it.Text, "copies "))
		}
	}
	return out
}

const recipient = "package model\n\ntype Recipient struct {\n\tNumber    string\n\tVariables map[string]string\n%s}\n"

// The reported fault: an old function rebuilds the value, and the field the
// change adds to its type is lost there. The type is in another package.
func TestAddedFieldNamesTheOldCopiesThatDropIt(t *testing.T) {
	dir := repo(t, map[string]string{
		"go.mod":             "module example.org/app\n\ngo 1.23\n",
		"model/recipient.go": strings.Replace(recipient, "%s", "", 1),
		"send/dedupe.go": `package send

import "example.org/app/model"

func Deduplicate(in []model.Recipient) (out []model.Recipient) {
	for _, r := range in {
		out = append(out, model.Recipient{Number: r.Number, Variables: r.Variables})
	}
	return out
}
`,
	})
	put(t, dir, map[string]string{"notes.go": "package app\n"})
	require.Empty(t, found(t, dir, debt.KindPartialCopy))
	put(t, dir, map[string]string{"model/recipient.go": strings.Replace(recipient, "%s", "\tContactID string\n", 1)})
	require.Equal(t, []string{"Recipient from r without ContactID"}, found(t, dir, debt.KindPartialCopy))
}

func TestPartialCopyOnAddedLines(t *testing.T) {
	const head = "package app\n\nimport \"maps\"\n\ntype R struct {\n\tA, B string\n\tM map[string]string\n\tC string\n}\n\ntype View struct{ A, B string }\n\nvar _ = maps.Clone[map[string]string]\n\n"
	for _, tc := range []struct {
		name, body string
		want       []string
	}{
		{"pointer", "func f(r *R) *R { return &R{A: r.A, B: r.B, M: r.M} }", []string{"R from r without C"}},
		{"through a call", "func f(r R) R { return R{A: r.A, M: maps.Clone(r.M)} }", []string{"R from r without B, C"}},
		{"every field", "func f(r R) R { return R{A: r.A, B: r.B, M: r.M, C: \"new\"} }", nil},
		{"set afterwards", "func f(r R) R { out := R{A: r.A, B: r.B, M: r.M}; out.C = r.C; return out }", nil},
		{"another type", "func f(r R) View { return View{A: r.A, B: r.B} }", nil},
		{"from another type", "func f(v View) R { return R{A: v.A, B: v.B} }", nil},
		{"one field only", "func f(r R) R { return R{A: r.A} }", nil},
		{"reason given", "func f(r R) R {\n\t// autopus:allow partial-copy the key alone\n\treturn R{A: r.A, B: r.B}\n}", nil},
		{"no reason", "func f(r R) R {\n\t// autopus:allow partial-copy\n\treturn R{A: r.A, B: r.B}\n}", []string{"R from r without M, C"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := repo(t, map[string]string{"go.mod": "module example.org/app\n\ngo 1.23\n"})
			put(t, dir, map[string]string{"app.go": head + tc.body + "\n"})
			require.Equal(t, tc.want, found(t, dir, debt.KindPartialCopy))
		})
	}
}

func TestAlwaysSkippedTests(t *testing.T) {
	dir := repo(t, map[string]string{"go.mod": "module example.org/app\n\ngo 1.23\n",
		"old_test.go": "package app\n\nimport \"testing\"\n\nfunc TestOld(t *testing.T) { t.Skip() }\n"})
	put(t, dir, map[string]string{
		"new_test.go": `package app

import (
	"os"
	"testing"
)

func TestAlways(t *testing.T) { t.Skip("later") }

func TestSometimes(t *testing.T) {
	if os.Getenv("SCHEMA") == "" {
		t.Skip("needs a schema")
	}
}

func TestRunsOrSkips(t *testing.T) {
	if os.Getenv("HOME") != "" {
		return
	}
	t.Skip("no home")
}

func TestStated(t *testing.T) {
	// autopus:allow skipped-test the vendor's sandbox is closed
	t.Skip("sandbox")
}
`,
		"web/a.spec.ts": `test.skip('pays twice', async () => {})
test('pays once', async ({ isMobile }) => {
  test.skip(isMobile, 'desktop only')
})
// autopus:allow skipped-test flaky vendor page, #12
test.skip('stated', async () => {})
`,
	})
	require.ElementsMatch(t, []string{"TestAlways always skips itself, so it proves nothing", "pays twice: always skipped, so it proves nothing"},
		found(t, dir, debt.KindSkippedTest))
	require.Equal(t, []string{"new_test.go:12 TestSometimes", "new_test.go:20 TestRunsOrSkips"}, MaySkip(t.Context(), dir, "HEAD"))
}

func TestSkippedJSForms(t *testing.T) {
	dir := repo(t, map[string]string{"a.md": "x\n"})
	put(t, dir, map[string]string{"a.test.ts": `test.skip(
  'on the next line',
  async () => {},
)
it.skip.each([1, 2])('case %i', () => {})
it.skip<Ctx>('typed', () => {})
test.describe.skip("group", () => {})
/*
test.skip('in a comment', () => {})
*/
const example = ` + "`\ntest.skip('in a template', () => {})\n`" + `
suite.test.skipped('no', 1)
list.skip('no')
`})
	const tail = ": always skipped, so it proves nothing"
	require.ElementsMatch(t, []string{"on the next line" + tail, "a table of cases" + tail, "typed" + tail, "group" + tail},
		found(t, dir, debt.KindSkippedTest))
}
