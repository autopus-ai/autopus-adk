package uxfirst

import (
	"bytes"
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

// ScreenEvidence is advisory. Nothing here changes the approval fingerprint.
type ScreenEvidence struct {
	Screen  string   `json:"screen"`
	State   string   `json:"state"`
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

// A visual observation is self-reported. A file alone cannot establish what
// was seen, and repeating a source never upgrades its evidence.
func (r Ref) evidence(root, id string) (string, string) {
	detail := strings.Join([]string{r.URL, r.description(), "pattern=" + r.Pattern, "why=" + r.Why}, " · ")
	if r.Screenshot != "" && !readableImage(root, id, r.Screenshot) {
		return "incomplete", detail + " · unreadable screenshot: " + r.Screenshot
	}
	if (r.Kind != "product" && r.Kind != "docs-ui") || strings.TrimSpace(r.Unavailable) != "" {
		return "text-only", detail
	}
	if strings.TrimSpace(r.Observed) == "" || strings.TrimSpace(r.Adaptation) == "" || checkRef(r) != nil {
		return "incomplete", detail + " · check observation and adaptation"
	}
	return "observed", detail
}

func screenEvidence(root string, rec Record, refs []Ref) []ScreenEvidence {
	var out []ScreenEvidence
	for _, screen := range rec.Screens {
		out = append(out, ScreenEvidence{Screen: screen, State: "missing"})
	}
	// Old records have no screen association. Do not infer one from URL
	// keywords or order when a record spans several tasks.
	unassigned := ScreenEvidence{Screen: "unassigned", State: "text-only"}
	for _, r := range refs {
		state, detail := r.evidence(root, rec.ID)
		matched := false
		for i := range out {
			if !slices.Contains(r.Screens, out[i].Screen) {
				continue
			}
			matched = true
			e := &out[i]
			e.Details = append(e.Details, detail)
			if e.State == "missing" || state == "observed" || e.State == "text-only" {
				e.State = state
			}
		}
		if !matched {
			if state != "text-only" {
				unassigned.State = "incomplete"
			}
			unassigned.Details = append(unassigned.Details, detail+" · specify --screen")
		}
	}
	if len(unassigned.Details) > 0 {
		out = append(out, unassigned)
	}
	return out
}

// Bound both compressed bytes and decoded pixels before decoding an
// untrusted capture in full. A header alone may belong to a truncated file.
func readableImage(root, id, name string) bool {
	if !fs.ValidPath(name) || strings.Contains(name, "\\") {
		return false
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return false
	}
	defer func() { _ = r.Close() }()
	file := rel(id, refsDir, name)
	if realDir(r, path.Dir(file)) != nil {
		return false
	}
	info, err := r.Lstat(file)
	const maxBytes = 16 << 20
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxBytes {
		return false
	}
	f, err := r.Open(file)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil || len(data) > maxBytes {
		return false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16_000_000/cfg.Height {
		return false
	}
	_, _, err = image.Decode(bytes.NewReader(data))
	return err == nil
}
