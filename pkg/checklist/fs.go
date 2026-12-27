package checklist

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

// Project-relative locations. Hits live under the runtime directory because
// they are machine state, not reviewed content.
const (
	ChecksDir     = ".autopus/checklist"
	CandidatesDir = ".autopus/checklist/candidates"
	HitsFile      = ".autopus/runtime/checklist-hits.jsonl"
)

// ErrUnsafePath refuses a symlink or non-directory found on a write path.
// autopus:safe-write-helper: the project's writes go through this file's
// functions; raw file calls belong here and nowhere else.
var ErrUnsafePath = errors.New("refusing a symlink or non-directory on the write path")

// writeFile writes data at rel inside root. Every component is checked with
// Lstat through an os.Root, so a symlink a change committed in place of a
// directory or the file is refused instead of followed.
func writeFile(root, rel string, data []byte) error {
	return withSafeFile(root, rel, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, func(f *os.File) error {
		_, err := f.Write(data)
		return err
	})
}

// appendFile appends data to rel inside root with the same checks.
func appendFile(root, rel string, data []byte) error {
	return withSafeFile(root, rel, os.O_WRONLY|os.O_CREATE|os.O_APPEND, func(f *os.File) error {
		_, err := f.Write(data)
		return err
	})
}

func withSafeFile(root, rel string, flag int, use func(*os.File) error) error {
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	if err := EnsureDirs(r, path.Dir(rel)); err != nil {
		return err
	}
	if info, err := r.Lstat(rel); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", ErrUnsafePath, rel)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	f, err := r.OpenFile(rel, flag, 0o644)
	if err != nil {
		return err
	}
	if err := use(f); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// EnsureDirs creates each component of dir inside r, refusing one that is not
// a real directory, so a symlink is never followed.
func EnsureDirs(r *os.Root, dir string) error {
	cur := ""
	for _, part := range strings.Split(dir, "/") {
		if part == "" || part == "." {
			continue
		}
		cur = path.Join(cur, part)
		info, err := r.Lstat(cur)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if err := r.Mkdir(cur, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
		case err != nil:
			return err
		case !info.IsDir():
			return fmt.Errorf("%w: %s", ErrUnsafePath, cur)
		}
	}
	return nil
}

// readFile reads rel inside root, refusing a symlink at the file itself.
func readFile(root, rel string) ([]byte, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	info, err := r.Lstat(rel)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s", ErrUnsafePath, rel)
	}
	return r.ReadFile(rel)
}

// ListFiles names the regular files in rel inside root with the given suffix,
// sorted; a missing directory yields none.
func ListFiles(root, rel, suffix string) ([]string, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	entries, err := fs.ReadDir(r.FS(), rel)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.Type().IsRegular() && strings.HasSuffix(e.Name(), suffix) {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// readSmallFile reads a regular file at rel no larger than limit, checking the
// size before reading so a huge untracked file is never loaded.
func readSmallFile(root, rel string, limit int64) ([]byte, bool) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, false
	}
	defer func() { _ = r.Close() }()
	info, err := r.Lstat(rel)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, false
	}
	data, err := r.ReadFile(rel)
	return data, err == nil
}

// CreateFile writes a new project file exclusively. A competing creator,
// existing human-authored content or any symlink must never be replaced.
func CreateFile(root, rel string, data []byte) error {
	if info, err := os.Lstat(root); err != nil || !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrUnsafePath, root)
	}
	return withSafeFile(root, rel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, func(f *os.File) error {
		_, err := f.Write(data)
		return err
	})
}
