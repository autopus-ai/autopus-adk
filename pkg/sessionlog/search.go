package sessionlog

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/insajin/autopus-adk/pkg/secretscan"
)

// Query selects entries. Every term must appear in an entry, matched as a
// case-insensitive substring.
type Query struct {
	Terms []string
	// Sources limits the search to these sources; empty means all.
	Sources []Source
	// Session keeps only sessions whose id or transcript file name starts
	// with it; NotSession drops them.
	Session, NotSession string
	// CwdPrefixes keeps sessions that ran in one of these directories or
	// below it, compared with the directory as recorded and as resolved.
	CwdPrefixes []string
	// Since keeps entries at or after this RFC 3339 UTC time.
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
// terms are matched with LIKE.
const minTrigram = 3

// sessionMatch matches a session by its recorded id or its file name.
const sessionMatch = `(f.session LIKE ? ESCAPE '\' OR f.name LIKE ? ESCAPE '\')`

// Search returns the newest matching entries first.
func (ix *SessionIndex) Search(q Query) ([]SessionHit, error) {
	terms := make([]string, len(q.Terms))
	for i, t := range q.Terms {
		terms[i] = indexedForm(t)
	}
	var where []string
	var args []any
	var match []string
	for _, t := range terms {
		if utf8.RuneCountInString(t) >= minTrigram {
			match = append(match, `"`+strings.ReplaceAll(t, `"`, `""`)+`"`)
			continue
		}
		variants := caseVariants(t)
		ors := make([]string, len(variants))
		for i, v := range variants {
			ors[i] = `e.text LIKE ? ESCAPE '\'`
			args = append(args, "%"+likeEscape(v)+"%")
		}
		where = append(where, "("+strings.Join(ors, " OR ")+")")
	}
	if len(match) > 0 {
		where = append([]string{`e.id IN (SELECT rowid FROM entries_fts WHERE entries_fts MATCH ?)`}, where...)
		args = append([]any{strings.Join(match, " AND ")}, args...)
	}
	if len(where) == 0 {
		return nil, fmt.Errorf("a search needs at least one term")
	}
	if len(q.Sources) > 0 {
		where = append(where, "f.source IN ("+marks(len(q.Sources))+")")
		for _, s := range q.Sources {
			args = append(args, string(s))
		}
	}
	if len(q.Kinds) > 0 {
		where = append(where, "e.kind IN ("+marks(len(q.Kinds))+")")
		for _, k := range q.Kinds {
			args = append(args, k)
		}
	}
	if q.Session != "" {
		where = append(where, sessionMatch)
		args = append(args, likeEscape(q.Session)+"%", likeEscape(q.Session)+"%")
	}
	if q.NotSession != "" {
		where = append(where, "NOT "+sessionMatch)
		args = append(args, likeEscape(q.NotSession)+"%", likeEscape(q.NotSession)+"%")
	}
	if len(q.CwdPrefixes) > 0 {
		var ors []string
		for _, dir := range q.CwdPrefixes {
			under := likeEscape(strings.TrimSuffix(dir, "/")) + "/%"
			ors = append(ors, `f.cwd = ? OR f.cwd_real = ? OR f.cwd LIKE ? ESCAPE '\' OR f.cwd_real LIKE ? ESCAPE '\'`)
			args = append(args, dir, dir, under, under)
		}
		where = append(where, "("+strings.Join(ors, " OR ")+")")
	}
	if q.Since != "" {
		// Timestamps are UTC RFC 3339 with optional fractions; without the
		// zone letter the bound sorts below every time in its second.
		where = append(where, "e.ts >= ?")
		args = append(args, strings.TrimSuffix(q.Since, "Z"))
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
	defer func() { _ = rows.Close() }()
	var hits []SessionHit
	for rows.Next() {
		var h SessionHit
		var text string
		if err := rows.Scan(&h.Source, &h.Session, &h.Cwd, &h.Path, &h.Line, &h.Kind, &h.TS, &text); err != nil {
			return nil, err
		}
		h.Snippet = snippet(text, terms, 120)
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

// indexedForm is a term as the index stores it: the redactor rewrites a
// home directory's user name, so a path term is rewritten the same way. A
// term that holds a credential is left as it is, so it matches nothing.
func indexedForm(term string) string {
	red, changed := secretscan.Redact(term)
	if !changed || strings.Contains(red, secretscan.PlaceholderSecret) || strings.Contains(red, secretscan.PlaceholderPrivateNote) {
		return term
	}
	return red
}

// caseVariants lists the case spellings of a short term: SQLite's LIKE
// folds ASCII only, so a one- or two-letter non-ASCII term is matched in
// each of its spellings.
func caseVariants(term string) []string {
	out := []string{""}
	for _, r := range term {
		forms := []rune{r}
		if r > unicode.MaxASCII {
			for _, f := range []rune{unicode.ToLower(r), unicode.ToUpper(r), unicode.ToTitle(r)} {
				if !containsRune(forms, f) {
					forms = append(forms, f)
				}
			}
		}
		var next []string
		for _, prefix := range out {
			for _, f := range forms {
				next = append(next, prefix+string(f))
			}
		}
		out = next
	}
	return out
}

func containsRune(rs []rune, r rune) bool {
	for _, x := range rs {
		if x == r {
			return true
		}
	}
	return false
}

func marks(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

// Around returns the entries of one transcript from line-n to line+n. The
// session prefix must name exactly one transcript.
func (ix *SessionIndex) Around(session string, line, n int) ([]SessionHit, error) {
	prefix := likeEscape(session) + "%"
	var paths []string
	rows, err := ix.db.Query(`SELECT f.path FROM files f WHERE `+sessionMatch, prefix, prefix)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			_ = rows.Close()
			return nil, err
		}
		paths = append(paths, p)
	}
	_ = rows.Close()
	switch {
	case len(paths) == 0:
		return nil, nil
	case len(paths) > 1:
		return nil, fmt.Errorf("session prefix %q matches %d transcripts; give more of the id", session, len(paths))
	}
	rows, err = ix.db.Query(`SELECT f.source, f.session, f.cwd, e.path, e.line, e.kind, e.ts, e.text
		FROM files f JOIN entries e ON e.path = f.path
		WHERE f.path = ? AND e.line BETWEEN ? AND ?
		ORDER BY e.line, e.id`, paths[0], line-n, line+n)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var hits []SessionHit
	for rows.Next() {
		var h SessionHit
		if err := rows.Scan(&h.Source, &h.Session, &h.Cwd, &h.Path, &h.Line, &h.Kind, &h.TS, &h.Snippet); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}
