package uxfirst

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var t0 = time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)

func writeRel(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte(body), 0o644))
}

func readRel(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	require.NoError(t, err)
	return string(data)
}

func TestStart_CreatesBriefRefsIgnoreAndProto(t *testing.T) {
	root := t.TempDir()
	_, created, err := Start(root, "checkout", "guest checkout from cart to confirmation", nil, t0)
	require.NoError(t, err)
	assert.True(t, created)
	assert.Contains(t, readRel(t, root, ".autopus/ux/checkout/brief.md"), "guest checkout from cart to confirmation")
	assert.DirExists(t, filepath.Join(root, ".autopus/ux/checkout/proto"))
	assert.Contains(t, readRel(t, root, ".autopus/ux/checkout/refs/.gitignore"), "*\n!.gitignore")

	// A second start updates the record but never rewrites the brief.
	writeRel(t, root, ".autopus/ux/checkout/brief.md", "# edited by a person\n")
	rec, created, err := Start(root, "checkout", "", []string{"app/checkout/**"}, t0)
	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, []string{"app/checkout/**"}, rec.Screens)
	assert.Equal(t, "guest checkout from cart to confirmation", rec.Flow)
	assert.Equal(t, "# edited by a person\n", readRel(t, root, ".autopus/ux/checkout/brief.md"))

	_, _, err = Start(root, "Bad/Id", "x", nil, t0)
	assert.Error(t, err)
	_, _, err = Start(root, "noflow", "", nil, t0)
	assert.ErrorContains(t, err, "--flow")
}

// Reference screenshots stay out of git: the record's own .gitignore keeps
// them untracked, checked with the real git.
func TestStart_RefsScreenshotsAreIgnoredByGit(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	run("init", "-q")
	_, _, err := Start(root, "checkout", "flow", nil, t0)
	require.NoError(t, err)
	writeRel(t, root, ".autopus/ux/checkout/refs/competitor.png", "png")
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "<p>x</p>")
	status := run("status", "--porcelain", "--untracked-files=all")
	assert.Contains(t, status, ".autopus/ux/checkout/proto/index.html", "positive control: the prototype is listed")
	assert.NotContains(t, status, "competitor.png")
}

func TestAddRef_RendersBriefBlockAndEnforcesTheLimit(t *testing.T) {
	root := t.TempDir()
	_, _, err := Start(root, "checkout", "flow", nil, t0)
	require.NoError(t, err)
	brief := ".autopus/ux/checkout/brief.md"
	writeRel(t, root, brief, readRel(t, root, brief)+"\nA person's note below the table.\n")
	for i := 0; i < MaxRefs; i++ {
		n, err := AddRef(root, "checkout", Ref{URL: "https://example.com/" + string(rune('a'+i)), Pattern: "one-page | form", Why: "fewer steps", At: t0})
		require.NoError(t, err)
		assert.Equal(t, i+1, n)
	}
	text := readRel(t, root, brief)
	assert.Contains(t, text, "| 8 | https://example.com/h | one-page \\| form | fewer steps |")
	assert.Contains(t, text, "A person's note below the table.")
	assert.Equal(t, 1, strings.Count(text, refsStart))

	_, err = AddRef(root, "checkout", Ref{URL: "https://example.com/z", Pattern: "p", Why: "w"})
	assert.ErrorIs(t, err, ErrRefLimit)
	refs, _ := Refs(root, "checkout")
	assert.Len(t, refs, MaxRefs)
	assert.Equal(t, text, readRel(t, root, brief), "a refused reference leaves the brief as it was")

	for _, bad := range []Ref{{URL: "javascript:alert(1)", Pattern: "p", Why: "w"}, {URL: "https://x.test", Why: "w"},
		{URL: "https://x.test", Pattern: "p", Why: "w", Screenshot: "../../etc/passwd"}} {
		_, err := AddRef(root, "checkout", bad)
		assert.Error(t, err, bad.URL)
	}
}

func TestNotes_OpenResolveAndUnknownIDs(t *testing.T) {
	root := t.TempDir()
	_, _, err := Start(root, "checkout", "flow", nil, t0)
	require.NoError(t, err)
	a, err := AddNote(root, "checkout", Note{Selector: "#pay", Snippet: "  Pay\n now ", Text: "make it primary"}, t0)
	require.NoError(t, err)
	assert.Equal(t, "Pay now", a.Snippet)
	b, err := AddNote(root, "checkout", Note{Selector: "main > p:nth-of-type(2)", Text: "too long"}, t0)
	require.NoError(t, err)
	c, err := AddNote(root, "checkout", Note{Selector: "h1", Text: "rename"}, t0)
	require.NoError(t, err)
	_, err = AddNote(root, "checkout", Note{Selector: "", Text: "x"}, t0)
	assert.Error(t, err)

	n, err := Resolve(root, "checkout", []string{c.ID}, t0)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	open, err := OpenNotes(root, "checkout")
	require.NoError(t, err)
	require.Len(t, open, 2)
	assert.Equal(t, []string{a.ID, b.ID}, []string{open[0].ID, open[1].ID})

	_, err = Resolve(root, "checkout", []string{a.ID, "nope"}, t0)
	assert.ErrorContains(t, err, "nope")
	open, _ = OpenNotes(root, "checkout")
	assert.Len(t, open, 2, "an unknown id resolves nothing")
}

// Writes go through the safe helpers: a symlinked record directory or file
// is refused instead of followed out of the project.
func TestWrites_RefuseSymlinks(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".autopus"), 0o755))
	require.NoError(t, os.Symlink(outside, filepath.Join(root, ".autopus/ux")))
	_, _, err := Start(root, "checkout", "flow", nil, t0)
	assert.Error(t, err, "symlinked parent directory")
	entries, _ := os.ReadDir(outside)
	assert.Empty(t, entries)

	root2 := t.TempDir()
	_, _, err = Start(root2, "checkout", "flow", nil, t0)
	require.NoError(t, err, "positive control: a real directory works")
	target := filepath.Join(outside, "notes.jsonl")
	require.NoError(t, os.Symlink(target, filepath.Join(root2, ".autopus/ux/checkout/notes.jsonl")))
	_, err = AddNote(root2, "checkout", Note{Selector: "h1", Text: "x"}, t0)
	assert.Error(t, err, "symlinked target file")
	assert.NoFileExists(t, target)
}
