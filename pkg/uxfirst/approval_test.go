package uxfirst

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApprove_HashesEveryFileAndRefusesTooManyVariants(t *testing.T) {
	root := t.TempDir()
	_, _, err := Start(root, "checkout", "flow", []string{"app/checkout/**"}, t0)
	require.NoError(t, err)
	_, err = Approve(root, "checkout", "test", t0)
	assert.ErrorContains(t, err, "index.html is missing")

	proto := ".autopus/ux/checkout/proto/"
	writeRel(t, root, proto+"index.html", "<p>a</p>")
	writeRel(t, root, proto+"styles/tokens.css", ":root{--c:#000}")
	writeRel(t, root, proto+"b.html", "<p>b</p>")
	writeRel(t, root, proto+"c.html", "<p>c</p>")
	writeRel(t, root, proto+"d.html", "<p>d</p>")
	_, err = Approve(root, "checkout", "test", t0)
	assert.ErrorContains(t, err, "3 variants")
	_, ok := LoadApproval(root, "checkout")
	assert.False(t, ok, "a refused approval writes nothing")

	require.NoError(t, os.Remove(filepath.Join(root, proto+"d.html")))
	a, err := Approve(root, "checkout", "test", t0)
	require.NoError(t, err)
	assert.Len(t, a.Files, 4)
	assert.Equal(t, []string{"app/checkout/**"}, a.Screens)
	assert.Equal(t, 2, a.Variants)
	assert.Empty(t, a.Stale(ReadProto(root, "checkout")))

	writeRel(t, root, proto+"styles/tokens.css", ":root{--c:#111}")
	assert.Contains(t, a.Stale(ReadProto(root, "checkout")), "styles/tokens.css")
	writeRel(t, root, proto+"styles/tokens.css", ":root{--c:#000}")
	assert.Empty(t, a.Stale(ReadProto(root, "checkout")), "restored content is the approved state again")
	require.NoError(t, os.Remove(filepath.Join(root, proto+"c.html")))
	assert.Contains(t, a.Stale(ReadProto(root, "checkout")), "c.html (removed)")
	writeRel(t, root, proto+"extra.js", "x")
	assert.Contains(t, a.Stale(ReadProto(root, "checkout")), "extra.js")
}

func TestReadProto_RefusesALink(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	_, _, err := Start(root, "checkout", "flow", nil, t0)
	require.NoError(t, err)
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "<p>a</p>")
	assert.Empty(t, ReadProto(root, "checkout").Problem, "positive control")
	require.NoError(t, os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("s"), 0o644))
	require.NoError(t, os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, ".autopus/ux/checkout/proto/leak.txt")))
	p := ReadProto(root, "checkout")
	assert.Contains(t, p.Problem, "leak.txt")
	assert.NotEmpty(t, p.Approvable())
}

func TestStatusOf_States(t *testing.T) {
	root := t.TempDir()
	rec, _, err := Start(root, "checkout", "flow", []string{"./app/checkout/**"}, t0)
	require.NoError(t, err)
	assert.Equal(t, StateStarted, StatusOf(root, rec, t0).State)
	_, err = AddRef(root, "checkout", Ref{URL: "https://example.com", Pattern: "p", Why: "w"})
	require.NoError(t, err)
	assert.Equal(t, StateReferences, StatusOf(root, rec, t0).State)
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "<p>a</p>")
	assert.Equal(t, StatePrototype, StatusOf(root, rec, t0).State)
	_, err = AddNote(root, "checkout", Note{Selector: "p", Text: "bigger"}, t0)
	require.NoError(t, err)
	s := StatusOf(root, rec, t0)
	assert.Equal(t, StateNotesOpen, s.State)
	assert.Equal(t, 1, s.OpenNotes)
	_, err = Approve(root, "checkout", "test", t0)
	require.NoError(t, err, "approval is allowed with open notes")
	assert.Equal(t, StateApproved, StatusOf(root, rec, t0).State)
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "<p>b</p>")
	assert.Equal(t, StateStale, StatusOf(root, rec, t0).State)
	_, err = Waive(root, "checkout", "ship as is", []string{"app/**"}, t0)
	require.NoError(t, err)
	s = StatusOf(root, rec, t0)
	assert.Equal(t, StateWaived, s.State)
	assert.Equal(t, "ship as is", s.Waiver)
}
