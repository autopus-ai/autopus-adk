package uxfirst

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Limits on one note, so a page cannot fill the log.
const (
	maxNoteText     = 4000
	maxNoteSelector = 1000
	maxNoteSnippet  = 200
)

// Note is a person's comment on one element of the prototype. Selector
// finds the element; Snippet is its text, to find it again after the
// agent restructured the page.
type Note struct {
	ID       string    `json:"id"`
	Page     string    `json:"page,omitempty"`
	Selector string    `json:"selector"`
	Snippet  string    `json:"snippet,omitempty"`
	Text     string    `json:"text"`
	At       time.Time `json:"at"`
	// Resolves, on a resolution line, names the note it closes.
	Resolves string `json:"resolves,omitempty"`
}

// AddNote validates and appends a note, returning it with its id.
func AddNote(root, id string, n Note, now time.Time) (Note, error) {
	if _, err := Load(root, id); err != nil {
		return Note{}, err
	}
	n.Text, n.Selector = strings.TrimSpace(n.Text), strings.TrimSpace(n.Selector)
	if n.Text == "" || n.Selector == "" {
		return Note{}, errors.New("a note needs text and the element's selector")
	}
	if len(n.Text) > maxNoteText || len(n.Selector) > maxNoteSelector || len(n.Page) > 200 {
		return Note{}, errors.New("the note is too long")
	}
	n.Snippet = truncate(strings.Join(strings.Fields(n.Snippet), " "), maxNoteSnippet)
	n.ID, n.At, n.Resolves = newID(), now.UTC(), ""
	return n, appendJSON(root, rel(id, notesFile), n)
}

// Notes returns all notes and the ids that were resolved.
func Notes(root, id string) (notes []Note, resolved map[string]bool, err error) {
	resolved = map[string]bool{}
	data, err := harnessfb.ReadFile(root, rel(id, notesFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, resolved, nil
	}
	if err != nil {
		return nil, nil, err
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var n Note
		if json.Unmarshal(sc.Bytes(), &n) != nil {
			continue
		}
		if n.Resolves != "" {
			resolved[n.Resolves] = true
		} else if n.ID != "" {
			notes = append(notes, n)
		}
	}
	return notes, resolved, nil
}

// OpenNotes returns the notes not resolved yet, oldest first.
func OpenNotes(root, id string) ([]Note, error) {
	notes, resolved, err := Notes(root, id)
	if err != nil {
		return nil, err
	}
	open := notes[:0]
	for _, n := range notes {
		if !resolved[n.ID] {
			open = append(open, n)
		}
	}
	return open, nil
}

// Resolve closes the named open notes (all when ids is empty) and returns
// how many it closed.
func Resolve(root, id string, ids []string, now time.Time) (int, error) {
	open, err := OpenNotes(root, id)
	if err != nil {
		return 0, err
	}
	want := map[string]bool{}
	for _, i := range ids {
		want[i] = true
	}
	var closing []string
	for _, note := range open {
		if len(ids) == 0 || want[note.ID] {
			closing = append(closing, note.ID)
			delete(want, note.ID)
		}
	}
	if len(want) > 0 {
		unknown := make([]string, 0, len(want))
		for i := range want {
			unknown = append(unknown, i)
		}
		return 0, fmt.Errorf("no open note %s; nothing was resolved", strings.Join(unknown, ", "))
	}
	for i, noteID := range closing {
		if err := appendJSON(root, rel(id, notesFile), Note{Resolves: noteID, At: now.UTC()}); err != nil {
			return i, err
		}
	}
	return len(closing), nil
}

func appendJSON(root, rel string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return harnessfb.AppendFile(root, rel, append(data, '\n'))
}

func newID() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s + "…"
}
