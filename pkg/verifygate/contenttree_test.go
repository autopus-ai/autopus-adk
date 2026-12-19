package verifygate

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The content tree of an edited work tree is the tree git commits for the
// same work: a modified, a deleted and an untracked file, with untracked
// harness state left out. The repository's own index is not touched.
func TestContentTree_IsTheTreeOfCommittingTheWork(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root := redRepo(t, map[string]string{"go.mod": redModule, "add.go": redAddBase, "gone.go": "package redgate\n"}, nil)
	head := strings.TrimSpace(gitRun(t, root, "rev-parse", "HEAD^{tree}"))
	require.Equal(t, head, ContentTree(ctx, root), "an unedited tree is HEAD's tree")

	writeFiles(t, root, map[string]string{"add.go": redAddFix, "new.go": "package redgate\n\nconst N = 1\n",
		".autopus/qa/state.json": "{}\n"})
	require.NoError(t, os.Remove(filepath.Join(root, "gone.go")))
	objects := gitRun(t, root, "count-objects")
	got := ContentTree(ctx, root)
	require.NotEqual(t, head, got, "edits change the content tree")
	assert.Empty(t, gitRun(t, root, "diff", "--cached", "--name-only"), "the real index is untouched")
	assert.Equal(t, objects, gitRun(t, root, "count-objects"), "the real object store is untouched")

	gitRun(t, root, "add", "-A", "--", ".", ":(exclude).autopus")
	gitRun(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "work")
	assert.Equal(t, strings.TrimSpace(gitRun(t, root, "rev-parse", "HEAD^{tree}")), got)
}

// BehaviorBetween counts two commits the way BehaviorChange counts the same
// edit uncommitted.
func TestBehaviorBetween_CountsACommitLikeTheWorkTree(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	edit := map[string]string{"add.go": redAddFix, "more.go": "package redgate\n\n// Two is two.\nfunc Two() int { return 2 }\n"}
	root := behaviorRepo(t, nil, edit)
	want := BehaviorChange(ctx, root)
	require.Positive(t, want.Lines)
	base := strings.TrimSpace(gitRun(t, root, "rev-parse", "HEAD"))
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "edit")

	got := BehaviorBetween(ctx, root, base, "HEAD")
	assert.Equal(t, want.Lines, got.Lines)
	assert.Equal(t, want.NewFiles, got.NewFiles)
	assert.False(t, got.Unmeasured)
	assert.True(t, BehaviorBetween(ctx, root, base, "no-such-rev").Unmeasured, "a diff git refuses is not 'nothing changed'")
}

// A test renamed into a product path is new behavior between commits too.
func TestBehaviorBetween_ATestMovedIntoProductIsNewBehavior(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	body := "package redgate\n\nfunc Moved() int { return 1 }\n\nfunc Moved2() int { return 2 }\n"
	root := behaviorRepo(t, map[string]string{"helper_test.go": body}, nil)
	base := strings.TrimSpace(gitRun(t, root, "rev-parse", "HEAD"))
	gitRun(t, root, "mv", "helper_test.go", "helper.go")
	gitRun(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "move")
	got := BehaviorBetween(ctx, root, base, "HEAD")
	assert.Positive(t, got.Lines)
	assert.Equal(t, []string{"helper.go"}, got.NewFiles)
}

// Simulate a filesystem where the index and both versions of a file
// share a timestamp tick. Git must rehash this same-size edit.
func TestContentTree_RacyIndex(t *testing.T) {
	root := redRepo(t, map[string]string{"go.mod": redModule}, nil)
	gitRun(t, root, "config", "core.trustctime", "false")
	gitRun(t, root, "config", "core.checkStat", "minimal")
	tick := time.Now().Add(-time.Hour).Truncate(time.Second)
	write := func(body string) {
		writeFiles(t, root, map[string]string{"add.go": body})
		require.NoError(t, os.Chtimes(filepath.Join(root, "add.go"), tick, tick))
	}
	write(redAddBase)
	gitRun(t, root, "add", "add.go")
	before := strings.TrimSpace(gitRun(t, root, "write-tree"))
	require.NoError(t, os.Chtimes(filepath.Join(root, ".git", "index"), tick, tick))
	write(redAddFix)
	got := ContentTree(t.Context(), root)
	gitRun(t, root, "add", "add.go")
	want := strings.TrimSpace(gitRun(t, root, "write-tree"))
	require.NotEqual(t, before, want)
	require.Equal(t, want, got)
}
