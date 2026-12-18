// Package uxfirst keeps the UX-first records of a project: a flow's brief and
// references, its HTML prototype, the notes a person left on it, and the
// approval that lets a new screen be implemented. Records live under
// .autopus/ux/<id>/ and every write goes through the project's safe file
// helpers, which refuse a symlink on the path.
package uxfirst

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Dir holds every record, relative to the project root.
const Dir = ".autopus/ux"

// Bounds the user set for one feature's research and prototype.
const (
	MaxRefs     = 8
	MaxVariants = 2
)

// File names inside a record.
const (
	recordFile   = "record.json"
	briefFile    = "brief.md"
	refsFile     = "refs.jsonl"
	notesFile    = "notes.jsonl"
	approvalFile = "approval.json"
	waiverFile   = "waiver.json"
	protoDir     = "proto"
	refsDir      = "refs"
)

// refsIgnore keeps reference screenshots out of git: they are third-party
// products' copyrighted work, and the brief keeps the URL instead.
const refsIgnore = "# Reference screenshots stay local: they are other products' copyrighted work.\n*\n!.gitignore\n"

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// ErrNoRecord is returned for an id with no record.
var ErrNoRecord = errors.New("no UX record with this id")

// Record is one flow's UX work.
type Record struct {
	ID      string    `json:"id"`
	Flow    string    `json:"flow"`
	Choice  string    `json:"choice,omitempty"`
	Screens []string  `json:"screens,omitempty"`
	Created time.Time `json:"created_at"`
}

// ValidID reports whether id can name a record directory.
func ValidID(id string) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("invalid UX id %q: use lowercase letters, digits and dashes (at most 64)", id)
	}
	return nil
}

// NormalizeGlobs makes screen globs comparable with git's project-relative
// paths: a leading "./" is dropped, and an empty, absolute or ".." glob,
// which could never match, is refused.
func NormalizeGlobs(globs []string) ([]string, error) {
	out := make([]string, 0, len(globs))
	for _, g := range globs {
		g = strings.TrimSpace(g)
		for strings.HasPrefix(g, "./") {
			g = strings.TrimPrefix(g, "./")
		}
		if g == "" || strings.HasPrefix(g, "/") || slices.Contains(strings.Split(g, "/"), "..") {
			return nil, fmt.Errorf("screen glob %q must be a project-relative path such as app/checkout/**", g)
		}
		out = append(out, g)
	}
	return out, nil
}

func rel(id string, parts ...string) string {
	return path.Join(append([]string{Dir, id}, parts...)...)
}

// Start creates the record, or updates its flow and screens when it exists.
// brief.md is written only when absent: once written it is a document people
// edit. refs/ gets its own .gitignore and proto/ is created empty.
func Start(root, id, flow string, screens []string, now time.Time) (Record, bool, error) {
	return StartWithChoice(root, id, flow, screens, now, nil)
}

// StartWithChoice updates the proposed selection without granting approval.
// A nil choice preserves it. An empty string restores page-by-page selection.
func StartWithChoice(root, id, flow string, screens []string, now time.Time, choice *string) (Record, bool, error) {
	if err := ValidID(id); err != nil {
		return Record{}, false, err
	}
	screens, err := NormalizeGlobs(screens)
	if err != nil {
		return Record{}, false, err
	}
	rec, err := Load(root, id)
	created := errors.Is(err, ErrNoRecord)
	if err != nil && !created {
		return Record{}, false, err
	}
	if created {
		rec = Record{ID: id, Created: now.UTC()}
	}
	if choice != nil {
		rec.Choice = strings.TrimSpace(*choice)
		if len(rec.Choice) > 1000 || strings.IndexFunc(rec.Choice, unicode.IsControl) >= 0 {
			return Record{}, false, errors.New("choice must be a single line of at most 1000 bytes")
		}
	}
	if flow != "" {
		rec.Flow = flow
	}
	if len(screens) > 0 {
		rec.Screens = screens
	}
	if rec.Flow == "" {
		return Record{}, false, errors.New("a new UX record needs --flow describing the user flow")
	}
	if err := writeJSON(root, rel(id, recordFile), rec); err != nil {
		return Record{}, false, err
	}
	if _, err := harnessfb.ReadFile(root, rel(id, briefFile)); errors.Is(err, fs.ErrNotExist) {
		if err := harnessfb.WriteFile(root, rel(id, briefFile), []byte(newBrief(rec))); err != nil {
			return Record{}, false, err
		}
	}
	if _, err := harnessfb.ReadFile(root, rel(id, refsDir, ".gitignore")); errors.Is(err, fs.ErrNotExist) {
		if err := harnessfb.WriteFile(root, rel(id, refsDir, ".gitignore"), []byte(refsIgnore)); err != nil {
			return Record{}, false, err
		}
	}
	return rec, created, ensureDir(root, rel(id, protoDir))
}

// Load reads one record.
func Load(root, id string) (Record, error) {
	if err := ValidID(id); err != nil {
		return Record{}, err
	}
	var rec Record
	if err := readJSON(root, rel(id, recordFile), &rec); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Record{}, fmt.Errorf("%w: %s (run `auto ux start %s --flow ...`)", ErrNoRecord, id, id)
		}
		return Record{}, err
	}
	return rec, nil
}

// List reads every record, sorted by id; a directory without a readable
// record.json is skipped.
func List(root string) []Record {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil
	}
	defer func() { _ = r.Close() }()
	entries, err := fs.ReadDir(r.FS(), Dir)
	if err != nil {
		return nil
	}
	var out []Record
	for _, e := range entries {
		if !e.IsDir() || ValidID(e.Name()) != nil {
			continue
		}
		if rec, err := Load(root, e.Name()); err == nil {
			out = append(out, rec)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func newBrief(rec Record) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# UX brief: %s\n\n## Flow\n\n%s\n\n", rec.ID, rec.Flow)
	b.WriteString("## Design tokens\n\nThe prototype uses the project's tokens: run `auto design context` (DESIGN.md) and " +
		"declare them as CSS custom properties in proto/index.html.\n\n")
	b.WriteString("## References\n\n" + refsBlock(nil) + "\n")
	b.WriteString("## Decisions\n\n- \n")
	return b.String()
}

func writeJSON(root, rel string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return harnessfb.WriteFile(root, rel, append(data, '\n'))
}

func readJSON(root, rel string, v any) error {
	data, err := harnessfb.ReadFile(root, rel)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// ensureDir creates dir inside root without following a symlink.
func ensureDir(root, dir string) error {
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	return checklist.EnsureDirs(r, dir)
}
