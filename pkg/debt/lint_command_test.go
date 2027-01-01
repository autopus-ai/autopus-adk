package debt

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVacuousExternalFailure(t *testing.T) {
	const source = `test("search", () => {
  let source = "";
  try {
    source = execFileSync(
      "rg", ["(button|input)", "src"],
      { encoding: "utf8" },
    );
  } catch (error) {
    source = (error as { stdout?: string }).stdout ?? "";
  }
  const visible = source
    .split("\n")
    .filter((line) => line.trim() && !/<input type="hidden"/.test(line));
  expect(visible).toEqual([]);
});
`
	const fallback = `source = (error as { stdout?: string }).stdout ?? "";`
	safe := strings.Replace(source, fallback, `if ((error as {status?: number}).status !== 1) throw error; `+fallback, 1)
	root := lintRepo(t, map[string]string{
		"bad.spec.ts":             source,
		"stdout-optional.spec.ts": strings.Replace(source, fallback, `source = error?.stdout ?? "";`, 1),
		"stdout-string.spec.ts":   strings.Replace(source, fallback, `source = error.stdout.toString();`, 1),
		"stdout-shadow.spec.ts":   strings.Replace(source, "let source", `const execSync = () => ""; let source`, 1),
		"stdout-positive.spec.ts": strings.Replace(source, fallback, `source = error?.stdout ?? "failed";`, 1),
		"guarded.spec.ts":         safe,
		"inline.spec.ts":          strings.Replace(safe, "source\n    .split", "source.split", 1),
		"rethrow.spec.ts":         strings.Replace(source, fallback, "throw error;", 1),
		"other.spec.ts":           strings.Replace(source, "expect(visible)", "const unrelated = []; expect(unrelated)", 1),
		"overwrite.spec.ts":       strings.Replace(source, "const visible", "source = other; const visible", 1),
		"normal.spec.ts":          strings.Replace(source, "toEqual([])", "toEqual(['found'])", 1),
		"text.spec.ts":            "/*\n" + source + "*/\ntest('literal', () => { const s = 'try { x = execSync() } catch(e){ x = \"\"; } expect(x).toBe(\"\");'; expect(s).toContain('try'); });",
		"allowed.spec.ts":         "// autopus:allow vacuous-test optional command\n" + source,
		"other-catch.spec.ts":     strings.Replace(source, "execFileSync(", "readFileSync(", 1),
		"local.spec.ts":           strings.Replace(source, "let source", "const execFileSync = stub; let source", 1),
		"direct.spec.ts":          `test('silent', () => { let raw = ''; try { raw = execSync('tool'); } catch {} expect(raw).toBe(''); });`,
		"search_test.go": `package search
import ("testing"; "os/exec")
func TestMissing(t *testing.T) {
	out, _ := exec.Command("rg", "needle", "missing").Output()
	if len(out) != 0 { t.Fatal(string(out)) }
}
func TestFound(t *testing.T) {
	out, err := exec.Command("rg", "needle", "existing").Output()
	if err != nil || len(out) == 0 { t.Fatal(err) }
}
`,
	})
	items, err := Scan(t.Context(), root, 0)
	require.NoError(t, err)
	var findings []Item
	for _, it := range items {
		if it.Kind == KindVacuous {
			findings = append(findings, it)
		}
	}
	require.Len(t, findings, 6)
	require.Equal(t, "stdout-optional.spec.ts", findings[3].File)
	require.Equal(t, "stdout-shadow.spec.ts", findings[4].File)
	require.Equal(t, "stdout-string.spec.ts", findings[5].File)
	require.Equal(t, "bad.spec.ts", findings[0].File)
	require.Contains(t, findings[0].Text, "search")
	require.Contains(t, findings[0].Text, "external")
	require.Equal(t, "direct.spec.ts", findings[1].File)
	require.Contains(t, findings[1].Text, "external")
	require.Equal(t, "search_test.go", findings[2].File)
	require.Contains(t, findings[2].Text, "TestMissing")
	require.Contains(t, findings[2].Text, "external")
	require.Equal(t, findings[:1], Unknown(findings, Baseline{Version: 7}, func(it Item) bool { return it.File == "bad.spec.ts" }))
	require.Equal(t, findings[1:], New(findings, Baseline{Version: baselineVersion, Items: findings[:1]}))
}
