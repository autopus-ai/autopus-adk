package debt

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lintRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	for name, body := range files {
		write(t, root, name, body)
	}
	return root
}

const safeHelper = "package safe\n\n// autopus:safe-write-helper every write here refuses links and files it does not own\nimport \"os\"\n\nfunc Write(p string, b []byte) error { return os.WriteFile(p, b, 0o644) }\n"

func lintItems(t *testing.T, root string, k Kind, helpers ...string) []string {
	t.Helper()
	items, err := ScanWith(context.Background(), root, Options{SafeWriteHelpers: helpers})
	require.NoError(t, err)
	var out []string
	for _, it := range items {
		if it.Kind == k {
			out = append(out, it.File+":"+itoa(it.Line))
		}
	}
	return out
}

// AC-2, AC-3: a raw write beside a declared safe helper is reported at its
// line, in every supported language; the helper's own file, an allowed
// line, a string and a project without a helper are not.
func TestLint_UnsafeWrites(t *testing.T) {
	root := lintRepo(t, map[string]string{
		"safe/fs.go": safeHelper,
		"app/save.go": "package app\n\nimport \"os\"\n\nfunc Save(p string) error {\n\treturn os.WriteFile(p, nil, 0o644)\n}\n\n" +
			"func Log() { _ = \"os.WriteFile(not a call)\" }\n\nfunc Tmp(d string) {\n\t// autopus:allow unsafe-write a temp dir this function made\n\t_ = os.RemoveAll(d)\n}\n" +
			"\nfunc Open(p string) { f, _ := os.OpenFile(p, os.O_CREATE|os.O_WRONLY, 0o600); _ = f }\n",
		"web/save.ts":  "import { writeFileSync as put } from 'node:fs'\nimport * as fs from 'fs'\nput('a', 'b')\nfs.rmSync('x')\n",
		"tool/run.py":  "import shutil\nwith open('out.txt', 'w') as f:\n    f.write('x')\nshutil.rmtree('build')\nopen('in.txt').read()\n",
		"core/main.rs": "use std::fs;\nfn main() { fs::write(\"a\", \"b\").unwrap(); }\n",
	})
	got := lintItems(t, root, KindUnsafeWrite)
	assert.ElementsMatch(t, []string{"app/save.go:6", "app/save.go:16", "web/save.ts:3", "web/save.ts:4",
		"tool/run.py:2", "tool/run.py:4", "core/main.rs:2"}, got)

	items, _ := Scan(context.Background(), root, 0)
	for _, it := range items {
		if it.Kind == KindUnsafeWrite {
			assert.Contains(t, it.Text, "use the safe write helper (safe/fs.go)")
		}
	}
	write(t, root, "safe/fs.go", strings.Replace(safeHelper, "// autopus:safe-write-helper every write here refuses links and files it does not own\n", "", 1))
	assert.Empty(t, lintItems(t, root, KindUnsafeWrite), "no helper declared: the lesson only")
	assert.Contains(t, lintItems(t, root, KindUnsafeWrite, "safe"), "app/save.go:6", "a configured helper path declares one")
	assert.NotContains(t, lintItems(t, root, KindUnsafeWrite, "safe"), "safe/fs.go:6")
}

// AC-6: a test that asserts nothing, or only "nothing" about a function no
// test shows returning something, is vacuous; a positive control in the
// file, a helper given t, a compile-time or race check is not.
func TestLint_VacuousGoTests(t *testing.T) {
	src := "package p\n\nimport (\n\t\"testing\"\n\n\t\"github.com/stretchr/testify/assert\"\n)\n\n" +
		"func TestNone(t *testing.T) {\n\titems, err := Find(\"\")\n\tassert.NoError(t, err)\n\tassert.Empty(t, items)\n}\n\n" +
		"func TestNothing(t *testing.T) {\n\t_ = Find\n\tFind(\"x\")\n}\n\n" +
		"func TestOtherNone(t *testing.T) {\n\tassert.Len(t, Other(), 0)\n}\n\n" +
		"func TestHelper(t *testing.T) {\n\tcheck(t, Other())\n}\n\n" +
		"func TestCompiles(t *testing.T) {\n\tt.Parallel()\n\tvar _ I = (*T)(nil)\n}\n\n" +
		"func TestRace(t *testing.T) {\n\tgo Other()\n}\n\n" +
		"func TestImplements(t *testing.T) {\n\tt.Parallel()\n\tvar _ I = NewT(nil)\n}\n\n" +
		"func TestHelperProcess(t *testing.T) {\n\tif len(Other()) == 0 {\n\t\treturn\n\t}\n\tos.Exit(0)\n}\n"
	root := lintRepo(t, map[string]string{"p/p_test.go": src})
	assert.ElementsMatch(t, []string{"p/p_test.go:9", "p/p_test.go:15", "p/p_test.go:20"}, lintItems(t, root, KindVacuous))

	write(t, root, "p/p_test.go", src+"\nfunc TestSome(t *testing.T) {\n\titems, _ := Find(\"a\")\n\tassert.NotEmpty(t, items)\n}\n")
	assert.ElementsMatch(t, []string{"p/p_test.go:15", "p/p_test.go:20"}, lintItems(t, root, KindVacuous),
		"Find has a positive control now")
}

func TestLint_VacuousTSTests(t *testing.T) {
	src := "import { find } from './find'\n\n" +
		"it('finds none', () => {\n  const got = find('')\n  expect(got).toHaveLength(0)\n})\n\n" +
		"test('runs', () => {\n  find('x')\n})\n"
	root := lintRepo(t, map[string]string{"web/find.test.ts": src})
	assert.ElementsMatch(t, []string{"web/find.test.ts:3", "web/find.test.ts:8"}, lintItems(t, root, KindVacuous))
	write(t, root, "web/find.test.ts", src+"\nit('finds one', () => {\n  expect(find('a')).toEqual(['a'])\n})\n")
	assert.ElementsMatch(t, []string{"web/find.test.ts:8"}, lintItems(t, root, KindVacuous))
}

// The ratchet: known violations are the baseline, a new one is new; over a
// baseline written before these kinds, only the lines a change adds count.
func TestLint_Ratchet(t *testing.T) {
	root := lintRepo(t, map[string]string{"safe/fs.go": safeHelper,
		"app/save.go": "package app\n\nimport \"os\"\n\nfunc Save(p string) error { return os.WriteFile(p, nil, 0o644) }\n"})
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	_, _, err = WriteBaseline(root, items, false)
	require.NoError(t, err)
	base, _ := LoadBaseline(root)
	assert.Empty(t, New(items, base))
	write(t, root, "app/more.go", "package app\n\nimport \"os\"\n\nfunc Drop(p string) error { return os.Remove(p) }\n")
	items, _ = Scan(context.Background(), root, 0)
	fresh := New(items, base)
	require.Len(t, fresh, 1)
	assert.Equal(t, "app/more.go", fresh[0].File)

	old := Baseline{Version: 3, Items: base.Items}
	assert.Empty(t, Unknown(items, old, nil), "an older baseline cannot tell: nothing without a change")
	inMore := func(it Item) bool { return it.File == "app/more.go" }
	got := Unknown(items, old, inMore)
	require.Len(t, got, 1)
	assert.Equal(t, KindUnsafeWrite, got[0].Kind)
}
