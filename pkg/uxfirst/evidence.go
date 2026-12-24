package uxfirst

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
)

// ScreenEvidence is what the research has for one of the record's screens.
type ScreenEvidence struct {
	Screen string `json:"screen"`
	// Product counts the references to product UI, by distinct URL and image.
	Product int      `json:"product_references"`
	Details []string `json:"details,omitempty"`
}

func (r Ref) description() string {
	kind := r.Kind
	if kind == "" {
		kind = "text"
	}
	parts := []string{kind}
	for _, field := range []struct{ label, value string }{
		{"seen", r.Observed}, {"adaptation", r.Adaptation}, {"unavailable", r.Unavailable},
	} {
		if field.value != "" {
			parts = append(parts, field.label+"="+field.value)
		}
	}
	return strings.Join(parts, " · ")
}

// visual reports a reference to product UI, seen live or in the docs.
func (r Ref) visual() bool { return r.Kind == "product" || r.Kind == "docs-ui" }

// productRefs counts the references to product UI recorded for a screen. The
// same page or the same image recorded twice is one reference, so the count is
// the largest set in which every page and every image is different, whatever
// order they were recorded in (a bipartite matching of pages to images).
func productRefs(refs []Ref, screen string) int {
	images := map[string][]string{} // page URL -> its images
	for _, r := range refs {
		if r.visual() && r.ImageSHA != "" && slices.Contains(r.Screens, screen) {
			images[r.URL] = append(images[r.URL], r.ImageSHA)
		}
	}
	page := map[string]string{} // image -> the page it counts for
	var place func(url string, tried map[string]bool) bool
	place = func(url string, tried map[string]bool) bool {
		for _, img := range images[url] {
			if tried[img] {
				continue
			}
			tried[img] = true
			if other, taken := page[img]; !taken || place(other, tried) {
				page[img] = url
				return true
			}
		}
		return false
	}
	n := 0
	for url := range images {
		if place(url, map[string]bool{}) {
			n++
		}
	}
	return n
}

// Researched lists the record's screens that have their MinRefs product
// references.
func Researched(rec Record, refs []Ref) []string {
	var out []string
	for _, screen := range rec.Screens {
		if productRefs(refs, screen) >= MinRefs {
			out = append(out, screen)
		}
	}
	return out
}

// fillsGap reports whether ref gives a screen that still lacks product
// references one more.
func fillsGap(rec Record, refs []Ref, ref Ref) bool {
	with := append(slices.Clone(refs), ref)
	return slices.ContainsFunc(rec.Screens, func(screen string) bool {
		n := productRefs(refs, screen)
		return n < MinRefs && productRefs(with, screen) > n
	})
}

func screenEvidence(rec Record, refs []Ref) []ScreenEvidence {
	var out []ScreenEvidence
	for _, screen := range rec.Screens {
		e := ScreenEvidence{Screen: screen, Product: productRefs(refs, screen)}
		for _, r := range refs {
			if slices.Contains(r.Screens, screen) {
				e.Details = append(e.Details, strings.Join([]string{r.URL, r.description(), "pattern=" + r.Pattern, "why=" + r.Why}, " · "))
			}
		}
		out = append(out, e)
	}
	return out
}

// imageSHA opens the screenshot under refs/ and returns its sha256. Both
// compressed bytes and decoded pixels are bounded before decoding an
// untrusted capture in full; a header alone may belong to a truncated file.
func imageSHA(root, id, name string) (string, error) {
	const maxBytes = 16 << 20
	file := rel(id, refsDir, name)
	bad := func(why string) (string, error) {
		return "", fmt.Errorf("screenshot %s: %s (save a PNG, JPEG or GIF of the product screen there first)", file, why)
	}
	if !fs.ValidPath(name) || strings.Contains(name, "\\") {
		return bad("not a file name under refs/")
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer func() { _ = r.Close() }()
	if err := realDir(r, path.Dir(file)); err != nil {
		return bad(err.Error())
	}
	info, err := r.Lstat(file)
	if err != nil {
		return bad("no such file")
	}
	if !info.Mode().IsRegular() || info.Size() > maxBytes {
		return bad("not a regular file of at most 16 MiB")
	}
	f, err := r.Open(file)
	if err != nil {
		return bad(err.Error())
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil || len(data) > maxBytes {
		return bad("cannot be read within 16 MiB")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return bad("not a readable image")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16_000_000/cfg.Height {
		return bad("larger than 16 million pixels")
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return bad("not a readable image")
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
