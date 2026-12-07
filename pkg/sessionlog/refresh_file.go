package sessionlog

import (
	"bufio"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/secretscan"
)

type fileRow struct {
	session, name, cwd, cwdReal string
	offset                      int64
	line                        int
	mtime                       int64
	tail                        string
}

// tailLen is how much of what was last read is remembered, to tell an
// append from a rewrite.
const tailLen = 256

// tailOf returns a hash of the tailLen bytes before offset.
func tailOf(f *os.File, offset int64) string {
	start := max(offset-tailLen, 0)
	buf := make([]byte, offset-start)
	if _, err := f.ReadAt(buf, start); err != nil {
		return ""
	}
	sum := sha256.Sum256(buf)
	return hex.EncodeToString(sum[:8])
}

// refreshFile indexes the complete lines a transcript gained since its
// recorded offset, in one transaction, and returns how many entries it added.
// A file that shrank, or kept its size but changed, is read again from the
// start.
func (ix *SessionIndex) refreshFile(src Source, path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, nil // removed or unreadable since the walk
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return 0, nil
	}
	mtime := info.ModTime().UnixNano()
	row := fileRow{name: sessionFromName(path)}
	err = ix.db.QueryRow(`SELECT session, cwd, cwd_real, offset, line, mtime, tail FROM files WHERE path = ?`, path).
		Scan(&row.session, &row.cwd, &row.cwdReal, &row.offset, &row.line, &row.mtime, &row.tail)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if info.Size() == row.offset && mtime == row.mtime {
		return 0, nil
	}
	// Anything but an append (shorter, or different where reading stopped)
	// is read again from the start, as a new file.
	rewritten := info.Size() < row.offset || (row.offset > 0 && tailOf(f, row.offset) != row.tail)
	if !rewritten && info.Size() == row.offset {
		_, err := ix.db.Exec(`UPDATE files SET mtime = ? WHERE path = ?`, mtime, path)
		return 0, err
	}
	tx, err := ix.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if rewritten {
		if err := clearFile(tx, path); err != nil {
			return 0, err
		}
		row = fileRow{name: row.name}
	}
	added, err := indexFrom(tx, src, path, f, &row)
	if err != nil {
		return 0, err
	}
	if row.session == "" {
		row.session = row.name
	}
	row.mtime = mtime
	row.tail = tailOf(f, row.offset)
	if _, err := tx.Exec(`INSERT INTO files (path, source, session, name, cwd, cwd_real, offset, line, mtime, tail)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET session = excluded.session, name = excluded.name, cwd = excluded.cwd,
		cwd_real = excluded.cwd_real, offset = excluded.offset, line = excluded.line, mtime = excluded.mtime,
		tail = excluded.tail`,
		path, string(src), row.session, row.name, row.cwd, row.cwdReal, row.offset, row.line, row.mtime, row.tail); err != nil {
		return 0, err
	}
	return added, tx.Commit()
}

// indexFrom reads complete lines from row.offset and inserts their redacted
// entries. A last line without its newline is left for the next refresh: the
// agent may still be writing it.
func indexFrom(tx *sql.Tx, src Source, path string, f *os.File, row *fileRow) (int, error) {
	if _, err := f.Seek(row.offset, io.SeekStart); err != nil {
		return 0, err
	}
	stmt, err := tx.Prepare(`INSERT INTO entries (text, path, line, kind, ts) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return 0, err
	}
	defer func() { _ = stmt.Close() }()
	fts, err := tx.Prepare(`INSERT INTO entries_fts (rowid, text) VALUES (?, ?)`)
	if err != nil {
		return 0, err
	}
	defer func() { _ = fts.Close() }()
	r := bufio.NewReaderSize(f, 1<<20)
	added := 0
	for {
		line, err := r.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return added, nil // a partial line stays unread
		}
		if err != nil {
			return added, err
		}
		row.offset += int64(len(line))
		row.line++
		entries, meta := parseLine(src, line)
		row.note(meta)
		for _, e := range entries {
			text := redactEntry(e)
			if text == "" {
				continue
			}
			res, err := stmt.Exec(text, path, row.line, e.Kind, e.TS)
			if err != nil {
				return added, err
			}
			id, err := res.LastInsertId()
			if err != nil {
				return added, err
			}
			if _, err := fts.Exec(id, text); err != nil {
				return added, err
			}
			added++
		}
	}
}

// note keeps the first session id and directory a transcript records.
func (row *fileRow) note(meta lineMeta) {
	if row.session == "" && meta.SessionID != "" {
		row.session = meta.SessionID
	}
	if row.cwd == "" && meta.Cwd != "" {
		row.cwd = meta.Cwd
		row.cwdReal = meta.Cwd
		if real, err := filepath.EvalSymlinks(meta.Cwd); err == nil {
			row.cwdReal = real
		}
	}
}

// redactEntry redacts an entry's text and only then cuts a tool part to
// maxPart, so a credential is recognized whole before any cut.
func redactEntry(e Entry) string {
	text, _ := secretscan.Redact(strings.TrimSpace(e.Text))
	if e.Kind == KindTool || e.Kind == KindToolResult {
		text = finalClip(text)
	}
	return text
}
