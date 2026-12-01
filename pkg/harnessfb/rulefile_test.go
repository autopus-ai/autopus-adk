package harnessfb

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A hand-written rule file with the same frontmatter as ours is a person's
// file: it is neither replaced nor removed. Ours is updated and removed;
// ours after a person edited it is left alone.
func TestSyncOwnedRule_OnlyTouchesItsOwnFile(t *testing.T) {
	wt := t.TempDir()
	out, err := exec.Command("git", "init", "-q", wt).CombinedOutput()
	require.NoError(t, err, string(out))
	rel := ".claude/rules/x.md"
	path := filepath.Join(wt, rel)
	header := "---\nname: x\ndescription: generated\n---\n\n# X\n\nWritten by a tool.\n\n"
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	hand := "---\nname: x\ndescription: my own notes\n---\n\nkeep me\n"
	require.NoError(t, os.WriteFile(path, []byte(hand), 0o644))

	require.NoError(t, SyncOwnedRule(wt, rel, header, header+"- one\n"))
	require.NoError(t, SyncOwnedRule(wt, rel, header, ""))
	data, _ := os.ReadFile(path)
	assert.Equal(t, hand, string(data), "a person's file stays")

	require.NoError(t, os.Remove(path))
	require.NoError(t, SyncOwnedRule(wt, rel, "", header+"- one\n"))
	data, _ = os.ReadFile(path)
	assert.True(t, markedOurs(string(data)))
	require.NoError(t, SyncOwnedRule(wt, rel, "", header+"- two\n"))
	data, _ = os.ReadFile(path)
	assert.Contains(t, string(data), "- two")

	edited := string(data) + "a person's line\n"
	require.NoError(t, os.WriteFile(path, []byte(edited), 0o644))
	require.NoError(t, SyncOwnedRule(wt, rel, "", ""))
	data, _ = os.ReadFile(path)
	assert.Equal(t, edited, string(data), "ours after an edit is the person's")

	require.NoError(t, os.WriteFile(path, []byte(header+"- legacy\n"), 0o644))
	require.NoError(t, SyncOwnedRule(wt, rel, header, ""))
	assert.NoFileExists(t, path, "a file with the whole legacy header is ours")
}

func TestWorktrees_SkipsBare(t *testing.T) {
	dir := t.TempDir()
	bare := filepath.Join(dir, "repo.git")
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	run("init", "-q", "--bare", bare)
	src := filepath.Join(dir, "src")
	run("init", "-q", src)
	run("-C", src, "commit", "-q", "--allow-empty", "-m", "init")
	run("-C", src, "push", "-q", bare, "HEAD:main")
	wt := filepath.Join(dir, "wt")
	run("-C", bare, "worktree", "add", "-q", wt, "main")
	got := Worktrees(bare)
	require.Len(t, got, 1)
	assert.Equal(t, filepath.Base(wt), filepath.Base(got[0]))
}

// A rewritten file keeps its permission bits.
func TestWriteFile_KeepsMode(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "doc.md")
	require.NoError(t, os.WriteFile(p, []byte("a"), 0o600))
	require.NoError(t, os.Chmod(p, 0o664))
	require.NoError(t, WriteFile(dir, "doc.md", []byte("b")))
	info, err := os.Stat(p)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o664), info.Mode().Perm())
	require.NoError(t, WriteFile(dir, "new.md", []byte("c")))
	info, err = os.Stat(filepath.Join(dir, "new.md"))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), info.Mode().Perm())
}
