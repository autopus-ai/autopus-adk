package hostile

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// changes are the work tree's uncommitted paths, laid over every clone so
// a clone holds the same files as the checkout (ignored files aside).
type changes struct{ present, deleted []string }

func readChanges(ctx context.Context, root string) (changes, error) {
	present, deleted, err := verifygate.WorkTreeStatus(ctx, root)
	return changes{present, deleted}, err
}

// cloneWithChanges makes a private clone of root at dst (shallow: depth 1)
// and lays the uncommitted changes over it.
func cloneWithChanges(ctx context.Context, root, dst string, shallow bool, ch changes) error {
	args := []string{"clone", "-q"}
	if shallow {
		args = append(args, "--depth", "1")
	}
	if err := git(ctx, filepath.Dir(dst), append(args, fileURL(root), dst)...); err != nil {
		return err
	}
	return mirror(root, dst, ch)
}

// linkedWorktree makes a private clone under base and a linked worktree of
// it at dst, so the user's repository gets no worktree entry.
func linkedWorktree(ctx context.Context, root, base, dst string, ch changes) error {
	if err := git(ctx, filepath.Dir(base), "clone", "-q", fileURL(root), base); err != nil {
		return err
	}
	if err := git(ctx, base, "worktree", "add", "-q", "--detach", dst, "HEAD"); err != nil {
		return err
	}
	return mirror(root, dst, ch)
}

// resetCopy puts a clone back to HEAD plus the uncommitted changes, so
// what one run wrote cannot change the next.
func resetCopy(ctx context.Context, dir, root string, ch changes) error {
	if err := git(ctx, dir, "reset", "-q", "--hard", "HEAD"); err != nil {
		return err
	}
	if err := git(ctx, dir, "clean", "-q", "-f", "-d", "-x"); err != nil {
		return err
	}
	return mirror(root, dir, ch)
}

// freshDir empties dir, or makes it.
func freshDir(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o700)
}

// mirror copies the changed paths from root to dst and removes the
// deleted ones. A symlink is copied as a link, never followed.
func mirror(root, dst string, ch changes) error {
	for _, rel := range ch.deleted {
		if err := os.RemoveAll(filepath.Join(dst, filepath.FromSlash(rel))); err != nil {
			return err
		}
	}
	for _, rel := range ch.present {
		if strings.HasSuffix(rel, "/") {
			continue
		}
		if err := copyPath(filepath.Join(root, filepath.FromSlash(rel)), filepath.Join(dst, filepath.FromSlash(rel))); err != nil {
			return fmt.Errorf("copy %s: %w", rel, err)
		}
	}
	return nil
}

func copyPath(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil || info.IsDir() {
		return nil // gone since git listed it, or a nested repository
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	_ = os.Remove(dst)
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

func git(ctx context.Context, dir string, args ...string) error {
	res, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: "git", Argv: append([]string{"git"}, args...), Dir: dir}, nil, setupTimeout)
	if err == nil && (res.Exit != 0 || res.TimedOut) {
		err = fmt.Errorf("git %s: %s", args[0], verifygate.FirstLine(strings.TrimSpace(string(res.Output))))
	}
	return err
}

func fileURL(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // C:/x on Windows
	}
	return "file://" + p
}
