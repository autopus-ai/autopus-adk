package cli

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/debt"
)

const realTest = "package stopgate\n\nimport (\n\t\"testing\"\n\n\t\"github.com/stretchr/testify/assert\"\n)\n\n" +
	"func TestTriple(t *testing.T) {\n\tgot := Add(1, 2)\n\tassert.Equal(t, 3, got)\n}\n"

// C1: editing a test into a vacuous one blocks the stop; the item spans
// the test, so the edited line inside it is in the change.
func TestDebtGate_EditedIntoVacuousBlocks(t *testing.T) {
	isolateStop(t)
	dir := lintProject(t)
	writeFile(t, dir, "triple_test.go", realTest)
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-qm", "test")
	session := "vacuous-edit"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "debt")) })
	writeFile(t, dir, "triple_test.go", strings.Replace(realTest, "\tassert.Equal(t, 3, got)\n", "\t_ = got\n", 1))
	block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"triple_test.go"})
	require.NotNil(t, block)
	assert.Contains(t, block.Reason, "triple_test.go:9 vacuous-test TestTriple: asserts nothing")
	assert.Contains(t, block.Reason, "autopus:allow vacuous-test <reason>")

	writeFile(t, dir, "triple_test.go", strings.Replace(realTest, "func TestTriple", "// autopus:allow vacuous-test only documents the call\nfunc TestTriple", 1))
	block, _ = debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"triple_test.go"})
	assert.Nil(t, block, "the unchanged real test, with or without the comment, does not block")
}

// C1 over a v3 baseline: CI judges by the lines added since the base.
func TestDebtCheck_EditedIntoVacuousOverOlderBaseline(t *testing.T) {
	dir := lintProject(t)
	writeFile(t, dir, "triple_test.go", realTest)
	writeFile(t, dir, debt.BaselinePath, "{\"version\": 3, \"items\": []}\n")
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-qm", "older")
	gitT(t, dir, "branch", "-M", "main")
	writeFile(t, dir, "triple_test.go", strings.Replace(realTest, "\tassert.Equal(t, 3, got)\n", "\t_ = got\n", 1))
	out, err := runDebtCheck(t, dir)
	require.Error(t, err, out)
	assert.Contains(t, out, "triple_test.go:9 vacuous-test")
	assert.NotContains(t, out, "safe/fs.go:3 safe-write-helper", "the helper committed before the change is not new")
}

// C6: a fresh project records its first baseline with the checklist, so
// the ratchet works from the first session; a project with no baseline
// is told how to make one.
func TestSyncChecklist_RecordsFirstBaseline(t *testing.T) {
	bare := newStopRepo(t, "")
	out, err := runDebtCheck(t, bare)
	require.Error(t, err)
	assert.Contains(t, err.Error()+out, "auto debt baseline")
	dir := newStopRepo(t, "")
	assert.Empty(t, syncChecklist(context.Background(), dir))
	_, err = debt.LoadBaseline(dir)
	require.NoError(t, err)
	_, statErr := os.Stat(filepath.Join(dir, ".autopus/runtime/debt/index.gob"))
	assert.True(t, os.IsNotExist(statErr), "no index left behind")
	writeFile(t, dir, "none_test.go", "package stopgate\n\nimport \"testing\"\n\nfunc TestNone(t *testing.T) {\n\tAdd(1, 2)\n}\n")
	out, err = runDebtCheck(t, dir)
	require.Error(t, err, "a vacuous test blocks with no declaration at all")
	assert.Contains(t, out, "none_test.go:5 vacuous-test")
}

// C8: in a clone with no merge base, CI does not compare with the
// default branch's tip (where later fixes would look like additions): it
// warns that the newer kinds are not checked and exits 0.
func TestDebtCheck_NoMergeBaseWarns(t *testing.T) {
	src := lintProject(t)
	writeFile(t, src, "legacy/old.go", "package legacy\n\nimport \"os\"\n\nfunc Old() { _ = os.Remove(\"x\") }\n")
	writeFile(t, src, debt.BaselinePath, "{\"version\": 3, \"items\": []}\n")
	gitT(t, src, "add", "-A")
	gitT(t, src, "commit", "-qm", "legacy")
	gitT(t, src, "branch", "-M", "main")
	gitT(t, src, "checkout", "-qb", "feature")
	writeFile(t, src, "app/new.go", "package app\n\nimport \"os\"\n\nfunc New() { _ = os.Remove(\"y\") }\n")
	gitT(t, src, "add", "-A")
	gitT(t, src, "commit", "-qm", "feature")
	gitT(t, src, "checkout", "-q", "main")
	writeFile(t, src, "legacy/old.go", "package legacy\n\nfunc Old() {}\n")
	gitT(t, src, "commit", "-qam", "fixed on main")
	clone := filepath.Join(t.TempDir(), "clone")
	out, err := exec.Command("git", "clone", "-q", "--depth", "1", "--no-single-branch", "--branch", "feature", "file://"+src, clone).CombinedOutput()
	require.NoError(t, err, string(out))
	got, err := runDebtCheck(t, clone)
	require.NoError(t, err, got)
	assert.Contains(t, got, "no merge base with the default branch")
	assert.Contains(t, got, "raw writes, vacuous tests")
	assert.NotContains(t, got, "legacy/old.go")
}

// C7: `auto debt` names the declared helpers.
func TestDebtReport_ListsSafeHelpers(t *testing.T) {
	dir := lintProject(t)
	t.Chdir(dir)
	cmd := newDebtCmd()
	var buf strings.Builder
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"--no-orphans"})
	cmd.SetContext(context.Background())
	require.NoError(t, cmd.Execute())
	assert.Contains(t, buf.String(), "safe write helpers (their writes are exempt): safe/fs.go:3")
	cmd = newDebtCmd()
	buf.Reset()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"--no-orphans", "--json"})
	cmd.SetContext(context.Background())
	require.NoError(t, cmd.Execute())
	var items []debt.Item
	require.NoError(t, json.Unmarshal([]byte(buf.String()), &items))
	found := false
	for _, it := range items {
		found = found || it.Kind == debt.KindSafeHelper
	}
	assert.True(t, found)
}

// The checklist block written into a root document an adapter just
// created is recorded in that adapter's manifest, so the next `auto
// update` finds the checksum it would write and changes nothing.
func TestSyncChecklist_RerecordsRootDocChecksums(t *testing.T) {
	dir := newStopRepo(t, "")
	doc := "# Project\n\n<!-- AUTOPUS:BEGIN -->\nadapter section\n<!-- AUTOPUS:END -->\n"
	writeFile(t, dir, "AGENTS.md", doc)
	m := adapter.NewManifest("codex")
	m.Files["AGENTS.md"] = adapter.ManifestFile{Checksum: adapter.Checksum(doc), Policy: adapter.OverwriteMarker}
	m.Files["other.md"] = adapter.ManifestFile{Checksum: "kept", Policy: adapter.OverwriteAlways}
	require.NoError(t, m.Save(dir))
	syncChecklist(context.Background(), dir)
	data, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	require.NoError(t, err)
	require.Contains(t, string(data), "AUTOPUS:CHECKLIST:BEGIN")
	got, err := adapter.LoadManifest(dir, "codex")
	require.NoError(t, err)
	assert.Equal(t, adapter.Checksum(string(data)), got.Files["AGENTS.md"].Checksum)
	assert.Equal(t, "kept", got.Files["other.md"].Checksum)
	before, _ := os.ReadFile(filepath.Join(dir, ".autopus/codex-manifest.json"))
	syncChecklist(context.Background(), dir)
	after, _ := os.ReadFile(filepath.Join(dir, ".autopus/codex-manifest.json"))
	assert.Equal(t, string(before), string(after), "a second sync rewrites nothing")
}
