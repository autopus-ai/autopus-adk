package harnessfb

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gitTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	out, err := exec.Command("git", "init", "-q", dir).CombinedOutput()
	require.NoError(t, err, string(out))
	return dir
}

// AC-1, AC-9: with no lessons the checklist names every built-in defect
// classes; a project's repeated review area is added with its lesson.
func TestChecklistText_BuiltinsAndProjectLessons(t *testing.T) {
	text := ChecklistText(nil)
	for _, concept := range []string{"root cause", "same contract", "entry points", "distinct contracts"} {
		assert.Contains(t, text, concept)
	}
	for i, c := range DefectClasses {
		assert.Contains(t, text, fmt.Sprintf("%d. **%s.** ", i+1, c.Name))
	}
	assert.NotContains(t, text, "Reviews of this project")
	// Item 4 points one-off "nothing found" shell checks at the command
	// that proves its detector on a control first.
	assert.Contains(t, text, "`auto verify absent --detector")
	text = ChecklistText([]Candidate{
		{Pattern: reviewAreaPrefix + "pkg/store", State: StateApproved, Evidence: []Hit{{}, {}}, Lesson: "Lock before\n writing."},
		{Pattern: reviewAreaPrefix + "pkg/old", State: StateRejected, Evidence: []Hit{{}, {}}},
		{Pattern: "slow-build", State: StateApproved, Lesson: "not a review area"},
	})
	assert.Contains(t, text, "- pkg/store: review findings in 2 sessions. Lock before writing.")
	assert.NotContains(t, text, "pkg/old")
	assert.NotContains(t, text, "not a review area")
}

// The checklist reaches every work tree without lessons, is rewritten in
// place, and never replaces a file a person edited.
func TestSyncChecklist_WritesOwnedRule(t *testing.T) {
	dir := gitTree(t)
	require.NoError(t, SyncChecklist(dir, dir))
	data, err := os.ReadFile(filepath.Join(dir, ChecklistFiles[0]))
	require.NoError(t, err)
	assert.Contains(t, string(data), "Vacuous checks")
	assert.True(t, Marked(string(data)))
	_, err = os.Stat(filepath.Join(dir, ChecklistFiles[1]))
	assert.True(t, os.IsNotExist(err), "no .omp/: no omp rule")

	require.NoError(t, os.WriteFile(filepath.Join(dir, ChecklistFiles[0]), []byte("mine\n"), 0o644))
	err = SyncChecklist(dir, dir)
	require.ErrorIs(t, err, ErrNotOwned, "init and update report a person's file they would not replace")
	data, _ = os.ReadFile(filepath.Join(dir, ChecklistFiles[0]))
	assert.Equal(t, "mine\n", string(data))
}

// C4, C5: omp loads the checklist rule (alwaysApply); Codex, OpenCode and
// Antigravity read it from the adapter-managed root documents, whose
// person-written parts and mode are kept; a document no adapter manages is
// left alone.
func TestSyncChecklist_OtherPlatforms(t *testing.T) {
	dir := gitTree(t)
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".omp"), 0o755))
	managed := "# Mine\n\n<!-- AUTOPUS:BEGIN -->\nadapter\n<!-- AUTOPUS:END -->\n\nmore of mine\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(managed), 0o640))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "GEMINI.md"), []byte("# A person's notes\n"), 0o644))
	require.NoError(t, SyncChecklist(dir, dir))

	omp, err := os.ReadFile(filepath.Join(dir, ChecklistFiles[1]))
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(omp), "---\ndescription:"))
	assert.Contains(t, string(omp), "alwaysApply: true")
	agents, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	assert.Contains(t, string(agents), "<!-- AUTOPUS:CHECKLIST:BEGIN -->")
	assert.Contains(t, string(agents), "Vacuous checks")
	assert.True(t, strings.HasPrefix(string(agents), "# Mine\n"))
	assert.Contains(t, string(agents), "more of mine")
	info, _ := os.Stat(filepath.Join(dir, "AGENTS.md"))
	assert.Equal(t, os.FileMode(0o640), info.Mode().Perm())
	gemini, _ := os.ReadFile(filepath.Join(dir, "GEMINI.md"))
	assert.Equal(t, "# A person's notes\n", string(gemini))

	require.NoError(t, SyncChecklist(dir, dir))
	again, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	assert.Equal(t, string(agents), string(again), "a second sync changes nothing")
}

// C11: a tracked file in another case is tracked; a symlinked parent is
// refused as a symlink.
func TestWriteOwned_CaseAndParentLinks(t *testing.T) {
	dir := gitTree(t)
	require.NoError(t, WriteOwned(dir, "Gen/Out.md", "ours\n"))
	out, err := exec.Command("git", "-C", dir, "add", "Gen/Out.md").CombinedOutput()
	require.NoError(t, err, string(out))
	assert.True(t, tracked(dir, "gen/out.md"))
	assert.False(t, tracked(dir, "gen/other.md"))

	outside := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(dir, "linked")))
	err = WriteOwned(dir, "linked/new.md", "x\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "symlink")
	_, statErr := os.Stat(filepath.Join(outside, "new.md"))
	assert.True(t, os.IsNotExist(statErr))
}

// AC-4, AC-5: the safe write refuses a symlink, a tracked file and a
// person's file, leaving each as it was; it writes a new file and its own.
func TestWriteOwned_RefusesWhatItDoesNotOwn(t *testing.T) {
	dir := gitTree(t)
	require.NoError(t, WriteOwned(dir, "gen/out.md", "one\n"))
	require.NoError(t, WriteOwned(dir, "gen/out.md", "two\n"), "its own file is rewritten")
	data, _ := os.ReadFile(filepath.Join(dir, "gen/out.md"))
	assert.Contains(t, string(data), "two\n")

	outside := filepath.Join(t.TempDir(), "target.md")
	require.NoError(t, os.WriteFile(outside, []byte("keep\n"), 0o644))
	require.NoError(t, os.Symlink(outside, filepath.Join(dir, "gen/link.md")))
	err := WriteOwned(dir, "gen/link.md", "x\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "symlink")
	data, _ = os.ReadFile(outside)
	assert.Equal(t, "keep\n", string(data))

	require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.md"), []byte("by hand\n"), 0o644))
	err = WriteOwned(dir, "notes.md", "x\n")
	require.ErrorIs(t, err, ErrNotOwned)
	assert.Contains(t, err.Error(), "not overwriting")
	data, _ = os.ReadFile(filepath.Join(dir, "notes.md"))
	assert.Equal(t, "by hand\n", string(data))

	require.NoError(t, WriteOwned(dir, "gen/tracked.md", "ours\n"))
	out, err := exec.Command("git", "-C", dir, "add", "gen/tracked.md").CombinedOutput()
	require.NoError(t, err, string(out))
	err = WriteOwned(dir, "gen/tracked.md", "changed\n")
	require.ErrorIs(t, err, ErrNotOwned)
	assert.Contains(t, err.Error(), "git tracks")
}
