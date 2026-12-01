package harnessfb

import (
	"os"
	"os/exec"
	"path/filepath"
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

// AC-1, AC-9: with no lessons the checklist names the four built-in defect
// classes; a project's repeated review area is added with its lesson.
func TestChecklistText_BuiltinsAndProjectLessons(t *testing.T) {
	text := ChecklistText(nil)
	for _, name := range []string{"Writes that follow symbolic links", "Overwriting tracked or human-written files",
		"Misreading external formats", "Vacuous checks"} {
		assert.Contains(t, text, name)
	}
	assert.NotContains(t, text, "Reviews of this project")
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
	require.NoError(t, SyncChecklist(dir, dir))
	data, _ = os.ReadFile(filepath.Join(dir, ChecklistFiles[0]))
	assert.Equal(t, "mine\n", string(data))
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
