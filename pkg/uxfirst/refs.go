package uxfirst

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Ref is one reference the research recorded.
type Ref struct {
	Screens     []string `json:"screens,omitempty"`
	Kind        string   `json:"kind,omitempty"`
	Observed    string   `json:"observed,omitempty"`
	Adaptation  string   `json:"adaptation,omitempty"`
	Unavailable string   `json:"unavailable,omitempty"`
	URL         string   `json:"url"`
	Pattern     string   `json:"pattern"`
	Why         string   `json:"why"`
	Screenshot  string   `json:"screenshot,omitempty"`
	// ImageSHA is the screenshot's sha256, written by AddRef once it has
	// decoded the image. The image itself stays local, so this is what a
	// fresh clone still has.
	ImageSHA string    `json:"image_sha256,omitempty"`
	Source   string    `json:"source,omitempty"`
	At       time.Time `json:"at"`
}

// The CLI owns only the block between these markers in brief.md.
const (
	refsStart = "<!-- auto:ux-refs:start -->"
	refsEnd   = "<!-- auto:ux-refs:end -->"
)

// ErrRefLimit is returned when a record already has MaxRefs references.
var ErrRefLimit = fmt.Errorf("the reference limit of %d is reached: only a product reference for a screen that still lacks its %d is accepted", MaxRefs, MinRefs)

// AddRef validates and appends a reference, then renders the references
// block of brief.md. A product reference needs a screenshot that opens. At
// MaxRefs only a reference that brings a screen closer to MinRefs is taken,
// so text references never use up the room the gate's own need requires.
func AddRef(root, id string, ref Ref) (int, error) {
	rec, err := Load(root, id)
	if err != nil {
		return 0, err
	}
	// Bind an implicit single target now so later scope edits cannot move it.
	if len(ref.Screens) == 0 && len(rec.Screens) == 1 {
		ref.Screens = rec.Screens
	}
	ref.Screens, err = NormalizeGlobs(ref.Screens)
	if err != nil {
		return 0, err
	}
	for _, screen := range ref.Screens {
		if !slices.Contains(rec.Screens, screen) {
			return 0, fmt.Errorf("unknown --screen %q: use a glob from ux start", screen)
		}
	}
	if err := checkRef(ref); err != nil {
		return 0, err
	}
	if ref.visual() && len(ref.Screens) == 0 {
		if len(rec.Screens) == 0 {
			return 0, fmt.Errorf("the record names no screens yet: run `auto ux start %s --screen <glob>` first", id)
		}
		return 0, fmt.Errorf("say which screens this reference is for: --screen with one or more of %s", strings.Join(rec.Screens, ", "))
	}
	ref.ImageSHA = ""
	if ref.Screenshot != "" {
		if ref.ImageSHA, err = imageSHA(root, id, ref.Screenshot); err != nil {
			return 0, err
		}
	}
	refs, err := Refs(root, id)
	if err != nil {
		return 0, err
	}
	if len(refs) >= MaxRefs && !fillsGap(rec, refs, ref) {
		return len(refs), ErrRefLimit
	}
	data, err := json.Marshal(ref)
	if err != nil {
		return 0, err
	}
	if err := harnessfb.AppendFile(root, rel(id, refsFile), append(data, '\n')); err != nil {
		return 0, err
	}
	before := len(Researched(rec, refs))
	refs = append(refs, ref)
	if done := len(Researched(rec, refs)); done > before && done == len(rec.Screens) {
		record(root, event(KindResearched, id, id+":"+strings.Join(rec.Screens, "\x00"), ref.At))
	}
	return len(refs), renderBrief(root, id, refs)
}

func checkRef(ref Ref) error {
	switch ref.Kind {
	case "", "text", "product", "docs-ui":
	default:
		return errors.New("--kind must be text, product or docs-ui")
	}
	u, err := url.Parse(ref.URL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("reference URL %q must be an absolute http(s) URL", ref.URL)
	}
	if strings.TrimSpace(ref.Pattern) == "" || strings.TrimSpace(ref.Why) == "" {
		return errors.New("a reference needs --pattern (what we take from it) and --why (why it fits this flow)")
	}
	if ref.visual() {
		var missing []string
		for _, f := range []struct{ value, flag string }{
			{ref.Screenshot, "--screenshot (saved under refs/)"},
			{ref.Observed, "--observed (the screen and state seen)"},
			{ref.Adaptation, "--adaptation (how it fits our design system)"},
		} {
			if strings.TrimSpace(f.value) == "" {
				missing = append(missing, f.flag)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("a %s reference also needs %s", ref.Kind, strings.Join(missing, ", "))
		}
		if strings.TrimSpace(ref.Unavailable) != "" {
			return errors.New("--unavailable means the product UI was not seen: record it with --kind text")
		}
	}
	if ref.Screenshot != "" && (strings.Contains(ref.Screenshot, "..") || strings.HasPrefix(ref.Screenshot, "/")) {
		return fmt.Errorf("screenshot %q must be a file name under refs/", ref.Screenshot)
	}
	return nil
}

// Refs reads a record's references; none is an empty list.
func Refs(root, id string) ([]Ref, error) {
	data, err := harnessfb.ReadFile(root, rel(id, refsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Ref
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var r Ref
		if json.Unmarshal(sc.Bytes(), &r) == nil && r.URL != "" {
			out = append(out, r)
		}
	}
	return out, nil
}

// refsBlock renders the references table between its markers.
func refsBlock(refs []Ref) string {
	var b strings.Builder
	b.WriteString(refsStart + "\n| # | Source | Pattern we take | Why | Screenshot | Screens | Evidence |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	for i, r := range refs {
		shot := r.Screenshot
		if shot != "" {
			shot = "refs/" + shot + " (local)"
		}
		fmt.Fprintf(&b, "| %d | %s | %s | %s | %s | %s | %s |\n", i+1, cell(r.URL), cell(r.Pattern), cell(r.Why), cell(shot), cell(strings.Join(r.Screens, ", ")), cell(r.description()))
	}
	b.WriteString(refsEnd + "\n")
	return b.String()
}

func cell(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), "|", "\\|")
	return strings.TrimSpace(s)
}

// renderBrief replaces the marked block of brief.md, or appends one when a
// person removed the markers; text outside the block is kept as written.
func renderBrief(root, id string, refs []Ref) error {
	data, err := harnessfb.ReadFile(root, rel(id, briefFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	text := string(data)
	block := refsBlock(refs)
	start, end := strings.Index(text, refsStart), strings.Index(text, refsEnd)
	if start >= 0 && end > start {
		text = text[:start] + block + strings.TrimPrefix(text[end+len(refsEnd):], "\n")
	} else {
		text = strings.TrimRight(text, "\n") + "\n\n## References\n\n" + block
	}
	return harnessfb.WriteFile(root, rel(id, briefFile), []byte(text))
}
