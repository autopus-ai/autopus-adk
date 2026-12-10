package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// lintProject is a committed project (not ADK) with a declared safe write
// helper and a current baseline.
func lintProject(t *testing.T) string {
	t.Helper()
	dir := newStopRepo(t, "")
	writeFile(t, dir, "safe/fs.go", "package safe\n\n// autopus:safe-write-helper writes here refuse links and unowned files\nimport \"os\"\n\nfunc Write(p string, b []byte) error { return os.WriteFile(p, b, 0o644) }\n")
	items, err := debt.Scan(context.Background(), dir, 0)
	require.NoError(t, err)
	_, _, err = debt.WriteBaseline(dir, items, false)
	require.NoError(t, err)
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-qm", "helper")
	return dir
}

const rawSave = "package app\n\nimport \"os\"\n\nfunc Save(p string) error {\n\treturn os.WriteFile(p, nil, 0o644)\n}\n"

// AC-2, AC-3, AC-6, AC-8: in a project that is not ADK, the change-stage
// check fails on a raw write (naming its file, line and the helper) and on
// a vacuous test, and passes once the code uses the helper and the test
// has a positive control.
func TestDebtCheck_LintBlocksRawWritesAndVacuousTests(t *testing.T) {
	dir := lintProject(t)
	writeFile(t, dir, "app/save.go", rawSave)
	out, err := runDebtCheck(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "app/save.go:6 unsafe-write os.WriteFile(p, nil, 0o644); use the safe write helper (safe/fs.go)")
	assert.Contains(t, out, "safe write helper")

	writeFile(t, dir, "app/save.go", "package app\n\nimport \"stopgate/safe\"\n\nfunc Save(p string) error {\n\treturn safe.Write(p, nil)\n}\n")
	out, err = runDebtCheck(t, dir)
	require.NoError(t, err, out)
	assert.NotContains(t, out, "unsafe-write")

	test := "package app\n\nimport (\n\t\"testing\"\n\n\t\"github.com/stretchr/testify/assert\"\n)\n\n" +
		"func TestSaveNothing(t *testing.T) {\n\tassert.NoError(t, Save(\"\"))\n}\n"
	writeFile(t, dir, "app/save_test.go", test)
	out, err = runDebtCheck(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "app/save_test.go:9 vacuous-test TestSaveNothing: asserts only empty, zero or no error on Save")
	writeFile(t, dir, "app/save_test.go", test+"\nfunc TestSaveFails(t *testing.T) {\n\tassert.Error(t, Save(\"/\"))\n}\n")
	out, err = runDebtCheck(t, dir)
	require.NoError(t, err, out)
}

// AC-2 in the Stop hook: the raw write blocks the stop, every stop, with
// the advice.
func TestDebtGate_RawWriteBlocks(t *testing.T) {
	isolateStop(t)
	dir := lintProject(t)
	session := "raw-write"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "debt")) })
	writeFile(t, dir, "app/save.go", rawSave)
	for i := 0; i < 3; i++ {
		block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"app/save.go"})
		require.NotNil(t, block, "stop %d", i)
		assert.Contains(t, block.Reason, "app/save.go:6 unsafe-write")
		assert.Contains(t, block.Reason, "autopus:allow unsafe-write <reason>")
	}
	writeFile(t, dir, "app/save.go", strings.Replace(rawSave, "\treturn os", "\t// autopus:allow unsafe-write the caller owns this path\n\treturn os", 1))
	block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"app/save.go"})
	assert.Nil(t, block)
}

// AC-7: a change to YAML, a Makefile or CI configuration does not make the
// check fail by itself; the checklist every session reads carries the lesson.
func TestDebtCheck_ExternalFormatsAreLessonOnly(t *testing.T) {
	dir := lintProject(t)
	writeFile(t, dir, ".github/workflows/ci.yml", "on: push\n")
	writeFile(t, dir, "Makefile", "all:\n\techo ok\n")
	writeFile(t, dir, "db/001_init.sql", "-- autopus:capability things new\nCREATE TABLE things (id int);\n")
	out, err := runDebtCheck(t, dir)
	require.NoError(t, err, out)
	assert.Contains(t, harnessfb.ChecklistText(nil), "Misreading external formats")
	assert.Contains(t, harnessfb.ChecklistText(nil), "run the real program")
	writeFile(t, dir, "app/save.go", rawSave)
	_, err = runDebtCheck(t, dir)
	require.Error(t, err, "positive control: the same check does fail on a raw write")
}

// AC-1, AC-8, AC-9: init and update put the checklist in a project with no
// lessons, naming the built-in defect classes.
func TestSyncChecklist_FreshProject(t *testing.T) {
	dir := newStopRepo(t, "")
	syncChecklist(context.Background(), dir)
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(harnessfb.ChecklistFiles[0])))
	require.NoError(t, err)
	for _, c := range harnessfb.DefectClasses {
		assert.Contains(t, string(data), c.Name)
	}
}
