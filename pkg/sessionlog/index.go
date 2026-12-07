package sessionlog

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/memindex/driver"
	"github.com/insajin/autopus-adk/pkg/secretscan"
)

// filesSchema keeps one row per transcript file with how far it was read.
// autopus:capability session-transcript-index new
const filesSchema = `
CREATE TABLE IF NOT EXISTS files (
	path TEXT PRIMARY KEY,
	source TEXT NOT NULL,
	session TEXT NOT NULL,
	cwd TEXT NOT NULL DEFAULT '',
	offset INTEGER NOT NULL DEFAULT 0,
	line INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS files_session ON files(session);
`

// entriesSchema keeps the redacted text of every entry, searched through a
// trigram FTS5 table so a term matches anywhere inside a word, as grep would
// (Korean particles and identifiers included).
// autopus:capability session-transcript-index new
const entriesSchema = `
CREATE TABLE IF NOT EXISTS entries (
	id INTEGER PRIMARY KEY,
	path TEXT NOT NULL,
	line INTEGER NOT NULL,
	kind TEXT NOT NULL,
	ts TEXT NOT NULL,
	text TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS entries_path_line ON entries(path, line);
CREATE VIRTUAL TABLE IF NOT EXISTS entries_fts USING fts5(
	text, content = 'entries', content_rowid = 'id', tokenize = 'trigram'
);
`

// SessionIndex is an open session index.
type SessionIndex struct {
	db  *sql.DB
	dir string
}

// Open opens or creates the index in dir. The directory is created
// private to the user: the index holds redacted, but still private, work.
func Open(dir string) (*SessionIndex, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create index dir: %w", err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("index dir %s is not a directory", dir)
	}
	db, err := driver.Open(filepath.Join(dir, "sessions.db"))
	if err != nil {
		return nil, err
	}
	// The index can be rebuilt from the transcripts, so it trades crash
	// durability for fewer syncs.
	if _, err := db.Exec(`PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure session index: %w", err)
	}
	if _, err := db.Exec(filesSchema + entriesSchema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create session index: %w", err)
	}
	return &SessionIndex{db: db, dir: dir}, nil
}

// Empty reports whether no transcript has been indexed yet.
func (ix *SessionIndex) Empty() bool {
	var n int
	return ix.db.QueryRow(`SELECT count(*) FROM files`).Scan(&n) == nil && n == 0
}

// Close closes the index.
func (ix *SessionIndex) Close() error { return ix.db.Close() }

// TranscriptDir is a directory of one source's transcripts.
type TranscriptDir struct {
	Source Source
	Dir    string
}

// RefreshStats reports what a refresh did. Missing lists roots that do not
// exist or hold no transcript.
type RefreshStats struct {
	Files   int
	Entries int
	Missing []TranscriptDir
}

// Refresh reads what was added to every transcript under roots since the
// last refresh. A file that shrank is read again from the start. Only one
// refresh runs at a time; a second waits for the first.
func (ix *SessionIndex) Refresh(ctx context.Context, roots []TranscriptDir) (RefreshStats, error) {
	lock, err := filelock.Acquire(ctx, filepath.Join(ix.dir, "refresh.lock"), 10*time.Minute)
	if err != nil {
		return RefreshStats{}, fmt.Errorf("lock session index: %w", err)
	}
	defer func() { _ = lock.Unlock() }()
	var st RefreshStats
	for _, root := range roots {
		info, err := os.Stat(root.Dir)
		if err != nil || !info.IsDir() {
			st.Missing = append(st.Missing, root)
			continue
		}
		found := 0
		err = filepath.WalkDir(root.Dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // an unreadable subdirectory is skipped, not fatal
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if d.IsDir() && d.Name() == "subagents" && root.Source == Claude {
				return fs.SkipDir // sub-agent sidechains: most of the bytes, rarely searched
			}
			if !d.Type().IsRegular() || !strings.HasSuffix(path, ".jsonl") {
				return nil
			}
			found++
			n, err := ix.refreshFile(root.Source, path)
			if err != nil {
				return err
			}
			if n > 0 {
				st.Files++
				st.Entries += n
			}
			return nil
		})
		if err != nil {
			return st, err
		}
		if found == 0 {
			st.Missing = append(st.Missing, root)
		}
	}
	return st, nil
}

type fileRow struct {
	session, cwd string
	offset       int64
	line         int
}

// refreshFile indexes the complete lines a transcript gained since its
// recorded offset, in one transaction, and returns how many entries it added.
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
	var row fileRow
	err = ix.db.QueryRow(`SELECT session, cwd, offset, line FROM files WHERE path = ?`, path).
		Scan(&row.session, &row.cwd, &row.offset, &row.line)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		row.session = sessionFromName(path)
	case err != nil:
		return 0, err
	}
	if info.Size() == row.offset {
		return 0, nil
	}
	tx, err := ix.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if info.Size() < row.offset { // rewritten or truncated: start over
		if _, err := tx.Exec(`INSERT INTO entries_fts (entries_fts, rowid, text)
			SELECT 'delete', id, text FROM entries WHERE path = ?`, path); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(`DELETE FROM entries WHERE path = ?`, path); err != nil {
			return 0, err
		}
		row.offset, row.line = 0, 0
	}
	added, err := indexFrom(tx, src, path, f, &row)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`INSERT INTO files (path, source, session, cwd, offset, line) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET session = excluded.session, cwd = excluded.cwd,
		offset = excluded.offset, line = excluded.line`,
		path, string(src), row.session, row.cwd, row.offset, row.line); err != nil {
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
	defer stmt.Close()
	fts, err := tx.Prepare(`INSERT INTO entries_fts (rowid, text) VALUES (?, ?)`)
	if err != nil {
		return 0, err
	}
	defer fts.Close()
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
		if row.cwd == "" && meta.Cwd != "" {
			row.cwd = meta.Cwd
		}
		for _, e := range entries {
			text, _ := secretscan.Redact(strings.TrimSpace(e.Text))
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

// sessionFromName is a transcript's session id: its file name without the
// extension (Claude: the session uuid; Codex: rollout-<time>-<uuid>; omp:
// <time>_<uuid>).
func sessionFromName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".jsonl")
}
