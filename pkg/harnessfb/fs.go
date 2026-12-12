package harnessfb

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/insajin/autopus-adk/pkg/checklist"
)

// autopus:safe-write-helper: the project's writes go through this file's
// functions; raw file calls belong here and nowhere else.
// The loop writes from a background process nobody watches, so every write
// goes through an os.Root and refuses a symlink or non-directory on its
// path: a link committed in place of a directory or file must not send the
// write outside the project.
var errUnsafePath = checklist.ErrUnsafePath

func openRoot(root string) (*os.Root, error) { return os.OpenRoot(root) }

// checkTarget refuses a target that exists and is not a regular file.
func checkTarget(r *os.Root, rel string) error {
	info, err := r.Lstat(rel)
	if err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", errUnsafePath, rel)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// writeFile replaces rel inside root through a temporary file and a
// rename, so a reader never sees half of it. A file that exists keeps its
// permission bits; a new one is 0644.
func writeFile(root, rel string, data []byte) error {
	return writeFileMode(root, rel, data, 0o644, true)
}

// writeFileMode is writeFile with the mode of a new file; keep false gives an
// existing file that mode too, for state that must stay owner-only.
func writeFileMode(root, rel string, data []byte, perm os.FileMode, keep bool) error {
	r, err := openRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	if err := checklist.EnsureDirs(r, path.Dir(rel)); err != nil {
		return err
	}
	if err := checkTarget(r, rel); err != nil {
		return err
	}
	if info, err := r.Lstat(rel); err == nil && keep {
		perm = info.Mode().Perm()
	}
	tmp := path.Join(path.Dir(rel), "."+path.Base(rel)+"."+strconv.FormatInt(time.Now().UnixNano(), 36)+".tmp")
	f, err := r.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	if werr == nil {
		werr = r.Chmod(tmp, perm) // the umask must not narrow a kept mode
	}
	if err := errors.Join(werr, f.Close()); err != nil {
		_ = r.Remove(tmp)
		return err
	}
	if err := r.Rename(tmp, rel); err != nil {
		_ = r.Remove(tmp)
		return err
	}
	return nil
}

// appendFile appends data to rel inside root with the same checks.
func appendFile(root, rel string, data []byte) error {
	r, err := openRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	if err := checklist.EnsureDirs(r, path.Dir(rel)); err != nil {
		return err
	}
	if err := checkTarget(r, rel); err != nil {
		return err
	}
	f, err := r.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	return errors.Join(werr, f.Close())
}

// readFile reads rel inside root, refusing anything but a regular file.
func readFile(root, rel string) ([]byte, error) {
	r, err := openRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	info, err := r.Lstat(rel)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s", errUnsafePath, rel)
	}
	return r.ReadFile(rel)
}

// removeFile removes rel inside root; a missing file is not an error.
func removeFile(root, rel string) error {
	r, err := openRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	if err := checkTarget(r, rel); err != nil {
		return err
	}
	if err := r.Remove(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// prepareDir makes rel's directories inside root safely, for a lock file
// that filelock then opens by absolute path.
func prepareDir(root, rel string) error {
	r, err := openRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	return checklist.EnsureDirs(r, rel)
}

// WriteFile, ReadFile and RemoveFile expose the safe file helpers to other
// packages that keep project state the same way (pkg/projctx).
func WriteFile(root, rel string, data []byte) error { return writeFile(root, rel, data) }

// ReadFile reads rel inside root, refusing anything but a regular file.
func ReadFile(root, rel string) ([]byte, error) { return readFile(root, rel) }

// RemoveFile removes rel inside root; a missing file is not an error.
func RemoveFile(root, rel string) error { return removeFile(root, rel) }

// WritePrivateFile replaces rel inside root atomically with mode 0600,
// whatever mode an earlier file had.
func WritePrivateFile(root, rel string, data []byte) error {
	return writeFileMode(root, rel, data, 0o600, false)
}

// AppendFile appends data to rel inside root with the same checks.
func AppendFile(root, rel string, data []byte) error { return appendFile(root, rel, data) }
