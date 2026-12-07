package sessionlog

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Query selects entries. Every term must appear in an entry, matched as a
// case-insensitive substring.
type Query struct {
	Terms []string
	// Sources limits the search to these sources; empty means all.
	Sources []Source
	// Session keeps only sessions whose id starts with it; NotSession drops
	// them.
	Session, NotSession string
	// CwdPrefix keeps sessions that ran in this directory or below it.
	CwdPrefix string
	// Since keeps entries at or after this RFC 3339 time.
	Since string
	Kinds []string
	Limit int
}

// SessionHit is one matching entry.
type SessionHit struct {
	Source  Source `json:"source"`
	Session string `json:"session"`
	Cwd     string `json:"cwd,omitempty"`
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	TS      string `json:"ts"`
	Snippet string `json:"snippet"`
}

// minTrigram is the shortest term the trigram index can match; shorter
// terms are matched with LIKE over the candidates.
const minTrigram = 3

// Search returns the newest matching entries first.
func (ix *SessionIndex) Search(q Query) ([]SessionHit, error) {
	var where []string
	var args []any
	var match []string
	for _, t := range q.Terms {
		if utf8.RuneCountInString(t) >= minTrigram {
			match = append(match, `"`+strings.ReplaceAll(t, `"`, `""`)+`"`)
			continue
		}
		where = append(where, `e.text LIKE ? ESCAPE '\'`)
		args = append(args, "%"+likeEscape(t)+"%")
	}
	if len(match) > 0 {
		where = append([]string{`e.id IN (SELECT rowid FROM entries_fts WHERE entries_fts MATCH ?)`}, where...)
		args = append([]any{strings.Join(match, " AND ")}, args...)
	}
	if len(q.Sources) > 0 {
		marks := make([]string, len(q.Sources))
		for i, s := range q.Sources {
			marks[i] = "?"
			args = append(args, string(s))
		}
		where = append(where, "f.source IN ("+strings.Join(marks, ",")+")")
	}
	if len(q.Kinds) > 0 {
		marks := make([]string, len(q.Kinds))
		for i, k := range q.Kinds {
			marks[i] = "?"
			args = append(args, k)
		}
		where = append(where, "e.kind IN ("+strings.Join(marks, ",")+")")
	}
	if q.Session != "" {
		where = append(where, `f.session LIKE ? ESCAPE '\'`)
		args = append(args, likeEscape(q.Session)+"%")
	}
	if q.NotSession != "" {
		where = append(where, `f.session NOT LIKE ? ESCAPE '\'`)
		args = append(args, likeEscape(q.NotSession)+"%")
	}
	if q.CwdPrefix != "" {
		where = append(where, `(f.cwd = ? OR f.cwd LIKE ? ESCAPE '\')`)
		args = append(args, q.CwdPrefix, likeEscape(strings.TrimSuffix(q.CwdPrefix, "/"))+"/%")
	}
	if q.Since != "" {
		where = append(where, "e.ts >= ?")
		args = append(args, q.Since)
	}
	if len(where) == 0 {
		return nil, fmt.Errorf("a search needs at least one term")
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	args = append(args, limit)
	rows, err := ix.db.Query(`SELECT f.source, f.session, f.cwd, e.path, e.line, e.kind, e.ts, e.text
		FROM entries e JOIN files f ON f.path = e.path
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY e.ts DESC, e.line DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []SessionHit
	for rows.Next() {
		var h SessionHit
		var text string
		if err := rows.Scan(&h.Source, &h.Session, &h.Cwd, &h.Path, &h.Line, &h.Kind, &h.TS, &text); err != nil {
			return nil, err
		}
		h.Snippet = snippet(text, q.Terms, 120)
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// snippet returns up to width runes on each side of the first term found in
// text, on one line.
func snippet(text string, terms []string, width int) string {
	flat := strings.Join(strings.Fields(text), " ")
	runes := []rune(flat)
	lower := []rune(strings.ToLower(flat))
	at := 0
	for _, t := range terms {
		if i := runeIndex(lower, []rune(strings.ToLower(t))); i >= 0 {
			at = i
			break
		}
	}
	start, end := max(at-width, 0), min(at+width, len(runes))
	out := string(runes[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(runes) {
		out += "…"
	}
	return out
}

func runeIndex(hay, needle []rune) int {
	if len(needle) == 0 {
		return -1
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		if string(hay[i:i+len(needle)]) == string(needle) {
			return i
		}
	}
	return -1
}

// Around returns the entries of one transcript from line-n to line+n.
func (ix *SessionIndex) Around(session string, line, n int) ([]SessionHit, error) {
	rows, err := ix.db.Query(`SELECT f.source, f.session, f.cwd, e.path, e.line, e.kind, e.ts, e.text
		FROM files f JOIN entries e ON e.path = f.path
		WHERE f.session LIKE ? ESCAPE '\' AND e.line BETWEEN ? AND ?
		ORDER BY e.path, e.line, e.id`, likeEscape(session)+"%", line-n, line+n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []SessionHit
	paths := map[string]bool{}
	for rows.Next() {
		var h SessionHit
		if err := rows.Scan(&h.Source, &h.Session, &h.Cwd, &h.Path, &h.Line, &h.Kind, &h.TS, &h.Snippet); err != nil {
			return nil, err
		}
		paths[h.Path] = true
		hits = append(hits, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(paths) > 1 {
		return nil, fmt.Errorf("session prefix %q matches %d transcripts; give more of the id", session, len(paths))
	}
	return hits, nil
}
