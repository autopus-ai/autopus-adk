package uxfirst

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// shot saves a distinct readable screenshot under the record's refs/.
func shot(t *testing.T, root, id, name string, shade uint8) {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 5, 5))
	img.SetGray(1, 1, color.Gray{Y: shade})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	writeRel(t, root, rel(id, refsDir, name), buf.String())
}

func product(url, screenshot string, screens ...string) Ref {
	return Ref{URL: url, Kind: "product", Screenshot: screenshot, Observed: "roles list", Pattern: "two columns",
		Why: "compare roles", Adaptation: "our table", Screens: screens, At: t0}
}

// research records the two references every screen of the record needs.
func research(t *testing.T, root, id string, screens ...string) {
	t.Helper()
	_, _, err := Start(root, id, "flow", screens, t0)
	require.NoError(t, err)
	for i, name := range []string{"a.png", "b.png"} {
		shot(t, root, id, name, uint8(10+i))
		_, err := AddRef(root, id, product("https://example.com/"+name, name, screens...))
		require.NoError(t, err)
	}
}

func productCount(t *testing.T, root, id string) []int {
	t.Helper()
	rec, err := Load(root, id)
	require.NoError(t, err)
	var out []int
	for _, e := range StatusOf(root, rec).Evidence {
		out = append(out, e.Product)
	}
	return out
}

func TestProductRefs_NeedDistinctPagesAndImages(t *testing.T) {
	root := t.TempDir()
	_, _, err := Start(root, "team", "Roles", []string{"members/**", "billing/**"}, t0)
	require.NoError(t, err)
	shot(t, root, "team", "a.png", 1)
	shot(t, root, "team", "same-as-a.png", 1)
	shot(t, root, "team", "b.png", 2)
	add := func(r Ref) {
		t.Helper()
		_, err := AddRef(root, "team", r)
		require.NoError(t, err)
	}
	add(Ref{URL: "https://example.com/guide", Pattern: "p", Why: "w", Screens: []string{"members/**"}})
	assert.Equal(t, []int{0, 0}, productCount(t, root, "team"), "text does not count")
	add(product("https://example.com/1", "a.png", "members/**", "billing/**"))
	add(product("https://example.com/2", "same-as-a.png", "members/**"))
	assert.Equal(t, []int{1, 1}, productCount(t, root, "team"), "the same image again is no second reference")
	add(product("https://example.com/1", "b.png", "members/**"))
	assert.Equal(t, []int{2, 1}, productCount(t, root, "team"), "page 1 with image b and page 2 with image a differ in both, in any order")
	add(product("https://example.com/3", "a.png", "members/**"))
	assert.Equal(t, []int{2, 1}, productCount(t, root, "team"), "a third page with a known image adds nothing")
}

func TestAddRef_ProductNeedsAReadableScreenshotAndNotes(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	_, _, err := Start(root, "team", "Roles", []string{"members/**"}, t0)
	require.NoError(t, err)
	shot(t, root, "team", "ok.png", 1)
	whole := readRel(t, root, rel("team", refsDir, "ok.png"))
	writeRel(t, root, rel("team", refsDir, "cut.png"), whole[:35])
	writeRel(t, outside, "ok.png", whole)
	require.NoError(t, os.Symlink(filepath.Join(outside, "ok.png"), filepath.Join(root, rel("team", refsDir, "link.png"))))

	for name, change := range map[string]func(*Ref){
		"missing":       func(r *Ref) { r.Screenshot = "none.png" },
		"truncated":     func(r *Ref) { r.Screenshot = "cut.png" },
		"link":          func(r *Ref) { r.Screenshot = "link.png" },
		"none":          func(r *Ref) { r.Screenshot = "" },
		"no notes":      func(r *Ref) { r.Observed = " " },
		"no adaptation": func(r *Ref) { r.Adaptation = "" },
		"unseen":        func(r *Ref) { r.Unavailable = "sign-in" },
	} {
		r := product("https://example.com/x", "ok.png")
		change(&r)
		_, err := AddRef(root, "team", r)
		assert.Error(t, err, name)
	}
	refs, err := Refs(root, "team")
	require.NoError(t, err)
	assert.Empty(t, refs, "a refused reference is not saved")
	_, err = AddRef(root, "team", product("https://example.com/x", "ok.png"))
	require.NoError(t, err, "positive control")
	assert.Equal(t, []int{1}, productCount(t, root, "team"))
}

func TestAddRef_ProductNamesItsScreens(t *testing.T) {
	root := t.TempDir()
	_, _, err := Start(root, "shop", "cart to payment", []string{"cart/**", "pay/**"}, t0)
	require.NoError(t, err)
	shot(t, root, "shop", "a.png", 1)
	_, err = AddRef(root, "shop", product("https://example.com/1", "a.png"))
	assert.ErrorContains(t, err, "pay/**", "an unassigned reference would count for no screen")
	_, err = AddRef(root, "shop", product("https://example.com/1", "a.png", "cart/**", "pay/**"))
	require.NoError(t, err)
	assert.Equal(t, []int{1, 1}, productCount(t, root, "shop"))
}

// Text references that fill the record never lock a screen out of its two.
func TestAddRef_LimitLeavesRoomForAMissingProductReference(t *testing.T) {
	root := t.TempDir()
	_, _, err := Start(root, "team", "Roles", []string{"members/**"}, t0)
	require.NoError(t, err)
	text := Ref{URL: "https://example.com/guide", Pattern: "p", Why: "w"}
	for range MaxRefs {
		_, err := AddRef(root, "team", text)
		require.NoError(t, err)
	}
	_, err = AddRef(root, "team", text)
	assert.ErrorIs(t, err, ErrRefLimit)
	for i, name := range []string{"a.png", "b.png"} {
		shot(t, root, "team", name, uint8(i+1))
		_, err = AddRef(root, "team", product("https://example.com/"+name, name))
		require.NoError(t, err)
	}
	shot(t, root, "team", "c.png", 9)
	_, err = AddRef(root, "team", product("https://example.com/c", "c.png"))
	assert.ErrorIs(t, err, ErrRefLimit, "a researched screen gets no more")
}

func TestStatusOf_States(t *testing.T) {
	root := t.TempDir()
	state := func() string {
		rec, err := Load(root, "checkout")
		require.NoError(t, err)
		return StatusOf(root, rec).State
	}
	_, _, err := Start(root, "checkout", "flow", []string{"./app/checkout/**"}, t0)
	require.NoError(t, err)
	assert.Equal(t, StateStarted, state())
	_, err = AddRef(root, "checkout", Ref{URL: "https://example.com", Pattern: "p", Why: "w"})
	require.NoError(t, err)
	assert.Equal(t, StateReferences, state())
	research(t, root, "checkout", "app/checkout/**")
	assert.Equal(t, StateResearched, state())
	_, err = Waive(root, "checkout", "ship as is", []string{"app/**"}, t0)
	require.NoError(t, err)
	assert.Equal(t, StateWaived, state())
}
