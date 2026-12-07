package sessionlog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/memindex/driver"
)

// filesSchema keeps one row per transcript file: its session (the id the
// transcript records, else the file name), the directory the session ran in
// as recorded and with links resolved, and how far the file was read.
// autopus:capability session-transcript-index new
const filesSchema = `
CREATE TABLE IF NOT EXISTS files (
	path TEXT PRIMARY KEY,
	source TEXT NOT NULL,
	session TEXT NOT NULL,
	name TEXT NOT NULL,
	cwd TEXT NOT NULL DEFAULT '',
	cwd_real TEXT NOT NULL DEFAULT '',
	offset INTEGER NOT NULL DEFAULT 0,
	line INTEGER NOT NULL DEFAULT 0,
	mtime INTEGER NOT NULL DEFAULT 0,
	tail TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS files_session ON files(session);
CREATE INDEX IF NOT EXISTS files_name ON files(name);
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

// lockWait bounds how long a search waits for another session's refresh.
const lockWait = 30 * time.Minute

// SessionIndex is an open session index.
type SessionIndex struct {
	db  *sql.DB
	dir string
}

// Open opens or creates the index in dir. The directory is created
// private to the user: the index holds redacted, but still private, work.
// Configuring and creating the schema happen under the refresh lock, so
// parallel first searches do not race on an empty file.
func Open(ctx context.Context, dir string) (*SessionIndex, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create index dir: %w", err)
	}
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("index dir %s is not a directory", dir)
	}
	lock, err := filelock.Acquire(ctx, filepath.Join(dir, "refresh.lock"), lockWait)
	if err != nil {
		return nil, fmt.Errorf("lock session index: %w", err)
	}
	defer func() { _ = lock.Unlock() }()
	// SQLite follows a link at the database path; refuse anything there but
	// a regular file, for the database and its side files.
	for _, name := range []string{"sessions.db", "sessions.db-wal", "sessions.db-shm"} {
		if info, err := os.Lstat(filepath.Join(dir, name)); err == nil && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("session index file %s is not a regular file", filepath.Join(dir, name))
		}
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

// RefreshStats reports what a refresh did. Missing lists sources none of
// whose directories exists or holds a transcript.
type RefreshStats struct {
	Files   int
	Entries int
	Missing []TranscriptDir
}

// Refresh reads what was added to every transcript under roots since the
// last refresh, rereads a file that shrank or was rewritten, and drops files
// that no longer exist. A root that is a symbolic link is followed; links
// inside it are not. Only one refresh runs at a time.
func (ix *SessionIndex) Refresh(ctx context.Context, roots []TranscriptDir) (RefreshStats, error) {
	lock, err := filelock.Acquire(ctx, filepath.Join(ix.dir, "refresh.lock"), lockWait)
	if err != nil {
		return RefreshStats{}, fmt.Errorf("lock session index: %w", err)
	}
	defer func() { _ = lock.Unlock() }()
	var st RefreshStats
	found := map[Source]int{}
	walked := map[string]bool{}
	for _, root := range roots {
		dir, err := filepath.EvalSymlinks(root.Dir)
		if err != nil || walked[dir] {
			continue
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		walked[dir] = true
		err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // an unreadable subdirectory is skipped, not fatal
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if d.IsDir() && sidechainDir(root.Source, dir, path, d.Name()) {
				return fs.SkipDir // sub-agent transcripts: most of the bytes, rarely searched
			}
			if !d.Type().IsRegular() || !strings.HasSuffix(path, ".jsonl") {
				return nil
			}
			found[root.Source]++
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
	}
	for _, root := range roots {
		if found[root.Source] == 0 && !hasSource(st.Missing, root.Source) {
			st.Missing = append(st.Missing, root)
		}
	}
	return st, ix.dropVanished()
}

// sidechainDir reports a directory of sub-agent transcripts: Claude Code's
// <project>/<session>/subagents, and omp's <project>/<session>/ task
// transcripts (a directory two levels below the root).
func sidechainDir(src Source, root, path, name string) bool {
	switch src {
	case Claude:
		return name == "subagents"
	case OMP:
		rel, err := filepath.Rel(root, path)
		return err == nil && strings.Count(rel, string(filepath.Separator)) == 1
	}
	return false
}

func hasSource(dirs []TranscriptDir, src Source) bool {
	for _, d := range dirs {
		if d.Source == src {
			return true
		}
	}
	return false
}

// dropVanished removes the rows of transcripts that no longer exist: a
// person who deletes a transcript deletes its copy here too.
func (ix *SessionIndex) dropVanished() error {
	rows, err := ix.db.Query(`SELECT path FROM files`)
	if err != nil {
		return err
	}
	var gone []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			_ = rows.Close()
			return err
		}
		if _, err := os.Lstat(p); errors.Is(err, fs.ErrNotExist) {
			gone = append(gone, p)
		}
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range gone {
		tx, err := ix.db.Begin()
		if err != nil {
			return err
		}
		if err := clearFile(tx, p); err != nil {
			_ = tx.Rollback()
			return err
		}
		if _, err := tx.Exec(`DELETE FROM files WHERE path = ?`, p); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// clearFile deletes a transcript's entries from both tables.
func clearFile(tx *sql.Tx, path string) error {
	if _, err := tx.Exec(`INSERT INTO entries_fts (entries_fts, rowid, text)
		SELECT 'delete', id, text FROM entries WHERE path = ?`, path); err != nil {
		return err
	}
	_, err := tx.Exec(`DELETE FROM entries WHERE path = ?`, path)
	return err
}

// sessionFromName is a transcript's file name without the extension
// (Claude: the session uuid; Codex: rollout-<time>-<uuid>; omp:
// <time>_<uuid>).
func sessionFromName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".jsonl")
}
