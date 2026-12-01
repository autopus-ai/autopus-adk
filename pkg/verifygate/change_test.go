package verifygate

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const movedSrc = "package m\n\nfunc A(x int) bool { return x > 1 }\n\nfunc B(x int) bool { return x < 9 }\n\nfunc C(x int) int { return x + 1 }\n"

func changeOf(t *testing.T, root, base string) TreeChange {
	t.Helper()
	c, err := ChangeSince(context.Background(), root, base)
	require.NoError(t, err)
	return c
}

func addedLines(a Added, file string) []int {
	var lines []int
	for l := range a.Lines[file] {
		lines = append(lines, l)
	}
	slices.Sort(lines)
	return lines
}

// A file moved with git mv and edited on one line contributes that line
// only; AddedLinesSince (--no-renames) counts the whole file.
func TestChangeSince_GitMvKeepsOnlyTheEditedLine(t *testing.T) {
	root := redRepo(t, map[string]string{"old.go": movedSrc}, nil)
	gitRun(t, root, "mv", "old.go", "new.go")
	writeFiles(t, root, map[string]string{"new.go": strings.Replace(movedSrc, "x < 9", "x < 8", 1)})
	c := changeOf(t, root, "HEAD")
	assert.Equal(t, []int{5}, addedLines(c.Added, "new.go"))
	assert.False(t, c.Added.Whole["new.go"])
	assert.Empty(t, c.DeletedOnly)
	// The old reading, for contrast: every line of the moved file.
	assert.Len(t, addedLines(AddedLinesSince(context.Background(), root, "HEAD"), "new.go"), 7)
}

// Moved by hand (old deleted, new untracked) is matched by content.
func TestChangeSince_HandMoveKeepsOnlyTheEditedLine(t *testing.T) {
	root := redRepo(t, map[string]string{"old.go": movedSrc}, nil)
	require.NoError(t, os.Remove(filepath.Join(root, "old.go")))
	writeFiles(t, root, map[string]string{"sub/new.go": strings.Replace(movedSrc, "x + 1", "x + 2", 1)})
	c := changeOf(t, root, "HEAD")
	assert.Equal(t, []int{7}, addedLines(c.Added, "sub/new.go"))
	assert.False(t, c.Added.Whole["sub/new.go"])
	assert.Empty(t, c.DeletedOnly, "the moved file is not a deletion")

	// Positive control: an unrelated new file is whole.
	writeFiles(t, root, map[string]string{"other.go": "package m\n\nfunc Z() {}\n"})
	assert.True(t, changeOf(t, root, "HEAD").Added.Whole["other.go"])
}

func TestChangeSince_DeletionOnlyIsNamed(t *testing.T) {
	root := redRepo(t, map[string]string{"a.go": movedSrc, "gone.go": "package m\n"},
		map[string]string{"a.go": strings.Replace(movedSrc, "func B(x int) bool { return x < 9 }\n", "", 1)})
	require.NoError(t, os.Remove(filepath.Join(root, "gone.go")))
	c := changeOf(t, root, "HEAD")
	assert.Equal(t, []string{"a.go", "gone.go"}, c.DeletedOnly)
	assert.Empty(t, c.Added.Lines)
}

func TestChangeSince_UnknownBaseIsAnError(t *testing.T) {
	root := redRepo(t, map[string]string{"a.go": movedSrc}, nil)
	_, err := ChangeSince(context.Background(), root, "no-such-ref")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a commit in this clone")

	// A shallow clone's parent commit is not there either.
	writeFiles(t, root, map[string]string{"a.go": movedSrc + "\nfunc D() {}\n"})
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "second")
	parent := strings.TrimSpace(gitRun(t, root, "rev-parse", "HEAD^"))
	shallow := filepath.Join(t.TempDir(), "shallow")
	gitRun(t, root, "clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(root), shallow)
	_, err = ChangeSince(context.Background(), shallow, parent)
	require.Error(t, err)
	_, err = ChangeSince(context.Background(), shallow, "HEAD")
	require.NoError(t, err, "positive control: HEAD is there")
}

func TestFirstLine(t *testing.T) {
	assert.Equal(t, "a", FirstLine("a\nb"))
	assert.Equal(t, "", FirstLine(""))
}
