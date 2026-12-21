package uxfirst

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScreenEvidenceIsAdvisory(t *testing.T) {
	root := t.TempDir()
	rec, _, err := Start(root, "team", "Roles and billing", []string{"src/members/**", "src/billing/**"}, t0)
	require.NoError(t, err)
	writeRel(t, root, rel(rec.ID, protoDir, "index.html"), "<h1>Members</h1>")
	doc := Ref{URL: "https://example.org/owner", Pattern: "Confirm owner", Why: "Preserve access"}
	add := func(r Ref) {
		t.Helper()
		_, err := AddRef(root, rec.ID, r)
		require.NoError(t, err)
	}
	add(doc)
	initial := StatusOf(root, rec, t0)
	require.Len(t, initial.Evidence, 3)
	assert.Equal(t, "missing", initial.Evidence[1].State)
	assert.Equal(t, "text-only", initial.Evidence[2].State)
	assert.Contains(t, initial.Evidence[2].Details[0], "Confirm owner")
	doc.Screens = []string{"./src/members/**"}
	doc.Unavailable = "Sign-in required; used the public guide"
	add(doc)
	add(doc)
	st := StatusOf(root, rec, t0)
	assert.Equal(t, "text-only", st.Evidence[0].State)
	assert.Contains(t, st.Evidence[0].Details[0], "Sign-in required")
	assert.Equal(t, "missing", st.Evidence[1].State)
	ui := Ref{URL: "https://example.org/teams", Pattern: "Two columns", Why: "Compare roles", Screens: rec.Screens, Kind: "docs-ui", Observed: "Roles selected", Adaptation: "Use our table", Screenshot: "ui.png"}
	add(ui)
	status := func() Status { return StatusOf(root, rec, t0) }
	assert.Contains(t, status().Evidence[1].Details[0], "unreadable")
	shot := rel(rec.ID, refsDir, "ui.png")
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 5, 5))))
	writeRel(t, root, shot, buf.String()[:35])
	assert.Equal(t, "incomplete", status().Evidence[1].State)
	writeRel(t, root, shot, buf.String())
	final := status()
	assert.Equal(t, "observed", final.Evidence[0].State)
	assert.Equal(t, "observed", final.Evidence[1].State)
	assert.Contains(t, final.Evidence[1].Details[0], "Use our table")
	assert.NotEmpty(t, initial.Review)
	assert.Equal(t, initial.Review, final.Review)
}
