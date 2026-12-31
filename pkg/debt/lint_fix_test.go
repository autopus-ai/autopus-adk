package debt

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// C2: only an open() whose mode writes is a write: the mode is the
// builtin's second positional argument or mode=, a method open's first;
// commas inside nested calls and letters in file names are not modes.
func TestLint_PythonOpenModes(t *testing.T) {
	src := strings.Join([]string{
		"import os",
		"with open(os.path.join(base, \"data.json\")) as fh:", // 2: read
		"    pass",
		"text = open(os.path.join(base, \"README.txt\"), encoding=\"utf-8\").read()", // 4: read
		"open(os.path.join(base, \"a,w\"), \"r\")",                                   // 5: read
		"with open(target, \"w\") as out:",                                           // 6: write
		"    pass",
		"open(log, mode=\"a\", encoding=\"utf-8\")", // 8: write
		"p.open(\"w\").write(\"x\")",                // 9: write
		"p.open().read()",                           // 10: read
		"io.open(path, 'wb')",                       // 11: write
	}, "\n") + "\n"
	root := lintRepo(t, map[string]string{"safe/fs.go": safeHelper, "tool/io.py": src})
	assert.ElementsMatch(t, []string{"tool/io.py:6", "tool/io.py:8", "tool/io.py:9", "tool/io.py:11"}, lintItems(t, root, KindUnsafeWrite))
}

// C9, C10: aliased, referenced and flag-variable writes in Go; aliased,
// destructured and fs-extra writes in Node; File::options in Rust. A call
// in a multi-line string is no call, and an allow comment in one allows
// nothing.
func TestLint_MoreWriteForms(t *testing.T) {
	goSrc := "package app\n\nimport (\n\txos \"os\"\n)\n\n" +
		"func A() { _ = xos.WriteFile(\"a\", nil, 0o644) }\n" + // 7
		"func B() { write := xos.WriteFile; _ = write }\n" + // 8
		"func C(p string) {\n\tflag := xos.O_WRONLY | xos.O_CREATE\n\tf, _ := xos.OpenFile(p, flag, 0o600)\n\t_ = f\n}\n" + // 11
		"func D(p string) { f, _ := xos.OpenFile(p, xos.O_RDONLY, 0); _ = f }\n" + // 14: read
		"const doc = `\nos.WriteFile(\"x\", nil, 0)\n// autopus:allow unsafe-write in a string\n`\n" +
		"func E() { _ = xos.Remove(\"x\") }\n" // 19: the string's allow comment does not reach it
	nodeSrc := "import { promises as pfs } from 'fs'\nimport nodeFs from 'node:fs'\nimport {\n  writeFile,\n  readFile,\n} from 'fs/promises'\n" +
		"const { rmSync: zap } = require('fs')\nconst fse = require('fs-extra')\n" +
		"await pfs.writeFile('a', 'b')\nnodeFs.writeFileSync('a', 'b')\nawait writeFile('a', 'b')\nzap('x')\nfse.outputFile('a', 'b')\nawait readFile('a')\n"
	rsSrc := "use std::fs::File;\nfn main() {\n    let f = File::options().append(true).open(\"log\");\n    let g = File::options().read(true).open(\"in\");\n}\n"
	root := lintRepo(t, map[string]string{"safe/fs.go": safeHelper, "app/a.go": goSrc, "web/a.ts": nodeSrc, "core/a.rs": rsSrc})
	assert.ElementsMatch(t, []string{"app/a.go:7", "app/a.go:8", "app/a.go:11", "app/a.go:19",
		"web/a.ts:9", "web/a.ts:10", "web/a.ts:11", "web/a.ts:12", "web/a.ts:13", "core/a.rs:3"}, lintItems(t, root, KindUnsafeWrite))
}

// C7: a declaration is an item of its own, needs a reason, and only a
// reasoned one exempts its file.
func TestLint_SafeHelperDeclarations(t *testing.T) {
	bare := strings.Replace(safeHelper, " every write here refuses links and files it does not own", "", 1)
	in := map[string]string{"safe/fs.go": bare,
		"app/save.go": "package app\n\nimport \"os\"\n\nfunc Save(p string) error { return os.WriteFile(p, nil, 0o644) }\n"}
	root := lintRepo(t, in)
	assert.Equal(t, []string{"safe/fs.go:3"}, lintItems(t, root, KindSafeHelper))
	assert.Empty(t, lintItems(t, root, KindUnsafeWrite), "no reason, no helper: nothing is declared")
	write(t, root, "safe/fs.go", safeHelper)
	assert.Equal(t, []string{"app/save.go:5"}, lintItems(t, root, KindUnsafeWrite), "a reasoned declaration declares")
	write(t, root, "docs/rule.go", "package docs\n\n// A helper is declared with an `autopus:safe-write-helper <reason>` comment.\nvar _ = 1\n")
	assert.Equal(t, []string{"safe/fs.go:3"}, lintItems(t, root, KindSafeHelper), "a comment that only mentions it declares nothing")
	block, _ := Blocking([]Item{{Kind: KindSafeHelper}})
	assert.Len(t, block, 1, "a new declaration blocks until a person records it")
}

// A channel receive is an expression statement but not a call. It must
// disqualify a declaration-only test without interrupting the file scan.
func TestLint_VacuousGoChannelReceive(t *testing.T) {
	const src = `package p

import (
	"testing"
	"time"
)

func after(t *testing.T, wait time.Duration) string {
	t.Helper()
	<-time.After(wait)
	return t.Name()
}

func TestAfter(t *testing.T) {
	if after(t, 0) != t.Name() {
		t.Fatal("wrong test name")
	}
}

func TestImplements(t *testing.T) {
	t.Parallel()
	var _ interface{ String() string } = time.Now()
}

func TestWaitOnly(t *testing.T) {
	var _ interface{ String() string } = time.Now()
	<-time.After(0)
}
`
	root := lintRepo(t, map[string]string{"wait_test.go": src})
	assert.Equal(t, []string{"wait_test.go:25"}, lintItems(t, root, KindVacuous))
}

// C3: the allow comment, if-guarded failures, a positive control in a
// helper given t in another file of the package, builder subjects and
// testdata are not vacuous; a test still is without them.
func TestLint_VacuousEscapesAndControls(t *testing.T) {
	head := "package p\n\nimport (\n\t\"testing\"\n\n\t\"github.com/stretchr/testify/assert\"\n)\n\n"
	src := head +
		"// autopus:allow vacuous-test the empty case is the contract\nfunc TestAllowed(t *testing.T) {\n\tassert.Empty(t, Find(\"\"))\n}\n\n" + // 10
		"func TestOther(t *testing.T) {\n\tassert.Empty(t, Other(\"\"))\n}\n\n" + // 14
		"func TestGone(t *testing.T) {\n\tdir := t.TempDir()\n\tassert.NoFileExists(t, filepath.Join(dir, \"x\"))\n}\n\n" + // 18
		"func TestSum(t *testing.T) {\n\tassert.Empty(t, Sum(nil))\n}\n" // 23
	helper := head + "func TestSumSome(t *testing.T) {\n\tcheckSum(t, Sum([]int{1}))\n}\n\n" +
		"func checkSum(t *testing.T, got int) {\n\tif got == 0 {\n\t\tt.Fatalf(\"sum %d\", got)\n\t}\n}\n"
	root := lintRepo(t, map[string]string{"p/a_test.go": src, "p/testdata/x_test.go": head + "func TestX(t *testing.T) {}\n"})
	assert.ElementsMatch(t, []string{"p/a_test.go:14", "p/a_test.go:23"}, lintItems(t, root, KindVacuous))
	write(t, root, "p/b_test.go", helper)
	assert.ElementsMatch(t, []string{"p/a_test.go:14"}, lintItems(t, root, KindVacuous), "Sum's positive control is in a helper in b_test.go")

	// An if-guarded t.Fatal checks a result only when its condition compares
	// one with an expected value; `err != nil` alone is a NoError.
	calc := head + "func TestCalc(t *testing.T) {\n\tgot, err := Calc([]int{1, 2})\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
		"\tif got != 3 {\n\t\tt.Fatalf(\"got %d\", got)\n\t}\n}\n"
	write(t, root, "q/c_test.go", calc)
	assert.NotContains(t, lintItems(t, root, KindVacuous), "q/c_test.go:9", "got != 3 checks the result")
	write(t, root, "q/c_test.go", strings.Replace(calc, "\tif got != 3 {\n\t\tt.Fatalf(\"got %d\", got)\n\t}\n", "\t_ = got\n", 1))
	assert.Contains(t, lintItems(t, root, KindVacuous), "q/c_test.go:9", "only `if err != nil { t.Fatal }` is left")
	for _, guard := range []string{"len(got) != 0", "got != nil", "len(got) > 0"} {
		write(t, root, "q/c_test.go", strings.Replace(calc, "got != 3", guard, 1))
		assert.Contains(t, lintItems(t, root, KindVacuous), "q/c_test.go:9", guard+" checks for nothing")
	}
	for _, guard := range []string{"len(got) != 2", "got == 0", "!reflect.DeepEqual(got, 3)", "got == nil"} {
		write(t, root, "q/c_test.go", strings.Replace(calc, "got != 3", guard, 1))
		assert.NotContains(t, lintItems(t, root, KindVacuous), "q/c_test.go:9", guard+" checks a result")
	}
}

// C3 (TypeScript): Cypress should, Testing Library getBy against a
// queryBy null check, a local helper that expects, and the allow comment.
func TestLint_VacuousTSEscapes(t *testing.T) {
	src := "function expectRow(r) {\n  expect(r).toBeTruthy()\n}\n\n" +
		"it('row', () => {\n  expectRow(load(1))\n})\n\n" + // 5
		"it('page', () => {\n  cy.get('h1').should('contain', 'Hi')\n})\n\n" + // 9
		"it('absent', () => {\n  expect(screen.queryByText('x')).toBeNull()\n})\n\n" + // 13
		"it('present', () => {\n  screen.getByText('y')\n})\n\n" + // 17
		"// autopus:allow vacuous-test documents the empty default\nit('empty', () => {\n  expect(list()).toHaveLength(0)\n})\n\n" + // 22
		"it('nothing', () => {\n  load(2)\n})\n" // 26
	root := lintRepo(t, map[string]string{"web/a.test.ts": src})
	assert.ElementsMatch(t, []string{"web/a.test.ts:26"}, lintItems(t, root, KindVacuous))
	write(t, root, "web/a.test.ts", strings.Replace(src, "  screen.getByText('y')\n", "  render()\n", 1))
	got := lintItems(t, root, KindVacuous)
	assert.Contains(t, got, "web/a.test.ts:13", "without the getBy control the null check is vacuous")
}

// C1: a vacuous item spans its test, so an edit anywhere in it is in the
// change.
func TestLint_VacuousItemSpansItsTest(t *testing.T) {
	root := lintRepo(t, map[string]string{"p/a_test.go": "package p\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {\n\tgot := Find(\"\")\n\t_ = got\n}\n"})
	items := scanT(t, root, nil)
	var v *Item
	for i := range items {
		if items[i].Kind == KindVacuous {
			v = &items[i]
		}
	}
	require.NotNil(t, v)
	assert.Equal(t, 5, v.Line)
	assert.Equal(t, []int{8}, v.Ends)
}
