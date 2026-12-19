package uxfirst

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"sort"
	"strings"
	"time"
)

// Bounds on what the approval hashes, so the Stop hook stays cheap.
const (
	maxProtoFiles = 200
	maxProtoBytes = 32 << 20
)

// Approval is what a person approved: every prototype file with its
// sha256, and the screen globs the approval covers.
type Approval struct {
	ID       string            `json:"id"`
	At       time.Time         `json:"approved_at"`
	Via      string            `json:"via"`
	Choice   string            `json:"choice,omitempty"`
	Page     string            `json:"page,omitempty"`
	Review   string            `json:"review,omitempty"`
	Files    map[string]string `json:"files"`
	Screens  []string          `json:"screens,omitempty"`
	Variants int               `json:"variants"`
}

// Proto is the prototype as it is on disk now.
type Proto struct {
	Files    map[string]string // proto-relative path -> sha256
	Variants []string          // top-level *.html beside index.html
	HasIndex bool
	Problem  string // why it cannot be hashed (too large, a link)
}

// ReadProto hashes every regular file under proto/. A symlink or a
// prototype past the bounds is named in Problem and never approvable.
func ReadProto(root, id string) Proto {
	p := Proto{Files: map[string]string{}}
	r, err := os.OpenRoot(root)
	if err != nil {
		p.Problem = err.Error()
		return p
	}
	defer func() { _ = r.Close() }()
	base := rel(id, protoDir)
	if err := realDir(r, base); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			p.Problem = err.Error()
		}
		return p
	}
	total := int64(0)
	walkErr := fs.WalkDir(r.FS(), base, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return fs.SkipAll
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		relName := strings.TrimPrefix(name, base+"/")
		if !d.Type().IsRegular() {
			return fmt.Errorf("proto/%s is not a regular file", relName)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		if len(p.Files) >= maxProtoFiles || total > maxProtoBytes {
			return fmt.Errorf("the prototype is larger than %d files or %d MB", maxProtoFiles, maxProtoBytes>>20)
		}
		data, err := r.ReadFile(name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		p.Files[relName] = hex.EncodeToString(sum[:])
		return nil
	})
	if walkErr != nil {
		p.Problem = walkErr.Error()
	}
	for name := range p.Files {
		switch {
		case name == "index.html":
			p.HasIndex = true
		case !strings.Contains(name, "/") && isHTML(name):
			p.Variants = append(p.Variants, name)
		}
	}
	sort.Strings(p.Variants)
	return p
}

// isHTML reports an HTML page by extension (.html or .htm).
func isHTML(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return ext == ".html" || ext == ".htm"
}

// Approvable says why the prototype cannot be approved, or "".
func (p Proto) Approvable() string {
	switch {
	case p.Problem != "":
		return p.Problem
	case !p.HasIndex:
		return "proto/index.html is missing"
	case len(p.Variants) > MaxVariants:
		return fmt.Sprintf("the prototype has %d variants (%s); at most %d are allowed: remove the weaker ones",
			len(p.Variants), strings.Join(p.Variants, ", "), MaxVariants)
	}
	return ""
}

// Approve records approval of the prototype as it is now.
func Approve(root, id, via string, now time.Time) (Approval, error) {
	return approve(root, id, via, now, "", "index.html")
}

// reviewID binds the proposal, scope and all prototype bytes to the version shown.
func reviewID(rec Record, p Proto) string {
	data, _ := json.Marshal([]any{rec.ID, rec.Flow, rec.Screens, rec.Choice, p.Files})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ApproveReview rejects an answer to a different (or missing) review.
func ApproveReview(root, id, via string, now time.Time, review, page string) (Approval, error) {
	if review == "" {
		return Approval{}, errors.New("missing review, reload the prototype")
	}
	return approve(root, id, via, now, review, page)
}

func approve(root, id, via string, now time.Time, review, page string) (Approval, error) {
	rec, err := Load(root, id)
	if err != nil {
		return Approval{}, err
	}
	if len(rec.Screens) == 0 {
		return Approval{}, fmt.Errorf("cannot approve: the record names no screens, so the approval would cover nothing; "+
			"run `auto ux start %s --screen <glob>` first", id)
	}
	ObserveRevision(root, id, now) // a revision made before approving still counts
	p := ReadProto(root, id)
	if why := p.Approvable(); why != "" {
		return Approval{}, errors.New("cannot approve: " + why)
	}
	current := reviewID(rec, p)
	if review != "" && current != review {
		return Approval{}, errors.New("review changed, reload the prototype")
	}
	if page == "" {
		page = "index.html"
	}
	if !isHTML(page) || p.Files[page] == "" {
		return Approval{}, errors.New("invalid prototype page")
	}
	if a, ok := LoadApproval(root, id); ok && a.staleFor(rec, p) == "" {
		return a, nil
	}
	choice := rec.Choice
	if choice == "" {
		choice = page
	}
	a := Approval{ID: id, Review: current, Page: page, Choice: choice, At: now.UTC(), Via: via, Files: p.Files, Screens: rec.Screens, Variants: len(p.Variants)}
	if err := writeJSON(root, rel(id, approvalFile), a); err != nil {
		return Approval{}, err
	}
	record(root, event(KindApproved, id, id+":"+current, now))
	return a, nil
}

// LoadApproval reads the approval; ok is false without one.
func LoadApproval(root, id string) (Approval, bool) {
	var a Approval
	if err := readJSON(root, rel(id, approvalFile), &a); err != nil {
		return Approval{}, false
	}
	return a, true
}

// staleFor is shared by status, browser, terminal and the Stop gate.
// Legacy approvals predate choice and review IDs and still bind files and scope.
func (a Approval) staleFor(rec Record, p Proto) string {
	if why := a.Stale(p); why != "" {
		return why
	}
	if len(a.Screens) == 0 || !slices.Equal(a.Screens, rec.Screens) {
		return "the record's screens changed, approve again"
	}
	if a.ID != rec.ID || (a.Review == "" && rec.Choice != "") || (a.Review != "" && a.Review != reviewID(rec, p)) {
		return "the flow or selection changed, approve again"
	}
	return ""
}

// Stale says why an approval no longer covers the prototype, or "".
func (a Approval) Stale(p Proto) string {
	if p.Problem != "" {
		return p.Problem
	}
	var changed []string
	for name, sum := range p.Files {
		if a.Files[name] != sum {
			changed = append(changed, name)
		}
	}
	for name := range a.Files {
		if _, ok := p.Files[name]; !ok {
			changed = append(changed, name+" (removed)")
		}
	}
	if len(changed) == 0 {
		return ""
	}
	sort.Strings(changed)
	return "the prototype changed after approval: " + strings.Join(changed, ", ")
}

// digest is one hash over a file map, for comparing prototype states.
func digest(files map[string]string) string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		fmt.Fprintf(h, "%s\x00%s\n", n, files[n])
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}
