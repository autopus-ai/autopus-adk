package diskspace

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const five = "one\ntwo\nthree\nfour\nfive\n"

// plainMergeTree is what a merge-tree without the squash test's guards
// answers: whether merging head into base yields base's tree.
func plainMergeTree(t *testing.T, repo, base, head string, env ...string) bool {
	t.Helper()
	out, err := hermeticRunner(context.Background(), repo, env, "git", "merge-tree", "--write-tree", base, head)
	tree, _, _ := strings.Cut(string(out), "\n")
	return err == nil && tree == strings.TrimSpace(gitT(t, repo, "rev-parse", base+"^{tree}"))
}

// driverRepo builds branches whose changes a merge driver resolves away:
// union-del (merge=union in .gitattributes), drv-ours (a configured driver
// that logs it ran), and dflt (merge.default=union), each against a main that
// rewrote the line the branch deleted or changed. real is squash-merged.
func driverRepo(t *testing.T) (repo, driverLog string) {
	t.Helper()
	repo = filepath.Join(canonicalTempDir(t), "repo")
	driverLog = filepath.Join(filepath.Dir(repo), "driver.log")
	require.NoError(t, os.MkdirAll(repo, 0o755))
	gitT(t, repo, "init", "--initial-branch=main")
	for _, f := range []string{"u.txt", "db.xml", "m.txt", "r.txt"} {
		writeFile(t, filepath.Join(repo, f), five)
	}
	writeFile(t, filepath.Join(repo, ".gitattributes"), "u.txt merge=union\ndb.xml merge=logged\n")
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-m", "seed")
	gitT(t, repo, "config", "merge.logged.driver", "echo ran >> '"+driverLog+"'")
	for _, b := range []struct{ name, file, text string }{
		{"union-del", "u.txt", "one\ntwo\nfour\nfive\n"}, {"drv-ours", "db.xml", "one\nTWO\nthree\nfour\nfive\n"},
		{"dflt", "m.txt", "one\ntwo\nfour\nfive\n"}, {"real", "r.txt", "one\nTWO\nthree\nfour\nfive\n"},
	} {
		gitT(t, repo, "checkout", "-q", "-b", b.name, "main")
		writeFile(t, filepath.Join(repo, b.file), b.text)
		gitT(t, repo, "commit", "-q", "-am", b.name)
		gitT(t, repo, "checkout", "-q", "main")
	}
	gitT(t, repo, "merge", "-q", "--squash", "real")
	gitT(t, repo, "commit", "-q", "-m", "squash real")
	for _, f := range []string{"u.txt", "db.xml", "m.txt"} {
		writeFile(t, filepath.Join(repo, f), "one\ntwo\nBASE3\nfour\nfive\n")
	}
	gitT(t, repo, "commit", "-q", "-am", "main rewrites")
	return repo, driverLog
}

func TestSquashMerged_IgnoresMergeDrivers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, driverLog := driverRepo(t)
	assert.True(t, squashMerged(ctx, hermeticRunner, repo, "real", "main"), "the guards keep a real squash merge")
	for _, name := range []string{"union-del", "drv-ours"} {
		assert.False(t, squashMerged(ctx, hermeticRunner, repo, name, "main"), name)
	}
	assert.NoFileExists(t, driverLog, "a scan never runs a configured merge driver")
	gitT(t, repo, "config", "merge.default", "union")
	assert.False(t, squashMerged(ctx, hermeticRunner, repo, "dflt", "main"), "merge.default is not used")

	// Positive controls: without the guards each driver resolves the branch
	// away, and the configured one runs.
	for _, name := range []string{"union-del", "drv-ours", "dflt"} {
		assert.True(t, plainMergeTree(t, repo, "main", name), name)
	}
	assert.FileExists(t, driverLog)
}

func TestSquashMerged_InfoAttributesNeverQualify(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo, _ := driverRepo(t)
	require.True(t, squashMerged(ctx, hermeticRunner, repo, "real", "main"))
	writeFile(t, filepath.Join(repo, ".git", "info", "attributes"), "u.txt merge=union\n")
	assert.False(t, squashMerged(ctx, hermeticRunner, repo, "real", "main"))
}

func TestSquashMerged_PartialCloneDoesNotFetch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := canonicalTempDir(t)
	src, clone := filepath.Join(base, "src"), filepath.Join(base, "clone")
	require.NoError(t, os.MkdirAll(src, 0o755))
	gitT(t, src, "init", "--initial-branch=main")
	writeFile(t, filepath.Join(src, "f.txt"), five)
	gitT(t, src, "add", "-A")
	gitT(t, src, "commit", "-m", "seed")
	gitT(t, src, "config", "uploadpack.allowFilter", "true")
	gitT(t, src, "config", "uploadpack.allowAnySHA1InWant", "true")
	gitT(t, base, "-c", "protocol.file.allow=always", "clone", "-q", "--filter=blob:none", "file://"+src, clone)
	gitT(t, clone, "config", "protocol.file.allow", "always")
	gitT(t, src, "checkout", "-q", "-b", "feat")
	writeFile(t, filepath.Join(src, "f.txt"), "one\nTWO\nthree\nfour\nfive\n")
	gitT(t, src, "commit", "-q", "-am", "feat")
	gitT(t, src, "checkout", "-q", "main")
	gitT(t, src, "merge", "-q", "--squash", "feat")
	gitT(t, src, "commit", "-q", "-m", "squash feat")
	writeFile(t, filepath.Join(src, "f.txt"), "one\nTWO\nthree\nfour\nFIVE\n")
	gitT(t, src, "commit", "-q", "-am", "later")
	gitT(t, clone, "fetch", "-q", "origin")
	gitT(t, clone, "branch", "-q", "--no-track", "feat-local", "origin/feat")

	trace := filepath.Join(base, "trace.json")
	traced := func(ctx context.Context, dir string, env []string, name string, args ...string) ([]byte, error) {
		return hermeticRunner(ctx, dir, append(env, "GIT_TRACE2_EVENT="+trace), name, args...)
	}
	assert.False(t, squashMerged(ctx, traced, clone, "feat-local", "origin/main"), "missing blobs keep the branch")
	log, _ := os.ReadFile(trace)
	assert.NotContains(t, string(log), `"fetch"`, "no lazy fetch")

	// Positive control: an unguarded merge-tree fetches the missing blobs.
	require.NoError(t, os.Remove(trace))
	plainMergeTree(t, clone, "origin/main", "feat-local", "GIT_TRACE2_EVENT="+trace)
	log, _ = os.ReadFile(trace)
	assert.Contains(t, string(log), `"fetch"`)
}
