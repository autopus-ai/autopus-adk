package harnessfb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// generatedMarker ends every rule file this package writes. It carries the
// hash of everything before it, so a file is ours only while its content
// is exactly what we wrote: a person's file, or ours after a person edited
// it, does not match and is never replaced or removed.
const generatedMarker = "<!-- auto:generated sha256="

// withMarker appends the ownership marker to generated content.
func withMarker(content string) string {
	sum := sha256.Sum256([]byte(content))
	return content + generatedMarker + hex.EncodeToString(sum[:]) + " -->\n"
}

// Mark appends the ownership marker to generated content, for a generated
// block kept inside another file.
func Mark(content string) string { return withMarker(content) }

// Marked reports whether data is generated content with an intact marker.
func Marked(data string) bool { return markedOurs(data) }

// markedOurs reports whether data ends with a marker whose hash matches the
// content before it.
func markedOurs(data string) bool {
	i := strings.LastIndex(data, generatedMarker)
	if i < 0 {
		return false
	}
	sum := sha256.Sum256([]byte(data[:i]))
	return data[i:] == generatedMarker+hex.EncodeToString(sum[:])+" -->\n"
}

// ownRule reports whether the rule file rel in worktree may be changed:
// absent, or untracked and carrying an intact marker. legacy, when not
// empty, is the whole generated header an older version wrote without a
// marker; a file starting with all of it is ours too. A file git tracks (a
// team committed it) or one a person wrote is left alone.
func ownRule(worktree, rel, legacy string) bool {
	data, err := readFile(worktree, rel)
	if err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	if !markedOurs(string(data)) && (legacy == "" || !strings.HasPrefix(string(data), legacy)) {
		return false
	}
	return !tracked(worktree, rel)
}

// ErrNotOwned refuses to overwrite or remove a file ADK did not generate:
// one git tracks, or one without an intact ownership marker (a person's).
var ErrNotOwned = errors.New("not overwriting an existing file ADK did not generate")

// WriteOwned writes content (with the ownership marker) to rel in worktree,
// or removes rel when content is empty, like SyncOwnedRule, but says why
// it refuses: the path is a symbolic link or not a regular file
// (checklist.ErrUnsafePath), or the existing file is tracked by git or
// written by a person (ErrNotOwned); the existing file is left as it is.
func WriteOwned(worktree, rel, content string) error {
	if err := linkedParent(worktree, rel); err != nil {
		return err
	}
	data, err := readFile(worktree, rel)
	switch {
	case err == nil && !markedOurs(string(data)):
		return fmt.Errorf("%w: %s has no ADK ownership marker (a person's file)", ErrNotOwned, rel)
	case err == nil && tracked(worktree, rel):
		return fmt.Errorf("%w: git tracks %s", ErrNotOwned, rel)
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return err
	}
	return syncOwned(worktree, rel, content)
}

// tracked reports whether git tracks rel, compared without case: on a
// case-insensitive file system gen/out.md is the tracked Gen/Out.md.
func tracked(worktree, rel string) bool {
	return exec.CommandContext(context.Background(), "git", "-C", worktree, "ls-files", "--error-unmatch", "--",
		":(icase,literal)"+rel).Run() == nil
}

// SyncOwnedRule writes content (with the ownership marker) to the generated
// rule file rel in worktree, or removes it when content is empty. It acts
// only on a file ownRule says is ours; legacy is as there.
func SyncOwnedRule(worktree, rel, legacy, content string) error {
	if !ownRule(worktree, rel, legacy) {
		return nil
	}
	return syncOwned(worktree, rel, content)
}

func syncOwned(worktree, rel, content string) error {
	if content == "" {
		return removeFile(worktree, rel)
	}
	content = withMarker(content)
	if old, err := readFile(worktree, rel); err == nil && string(old) == content {
		return nil
	}
	return writeFile(worktree, rel, []byte(content))
}

// Worktrees lists the checked-out work trees of root's repository (a bare
// entry has no files to write into); root alone when git cannot say.
func Worktrees(root string) []string { return worktrees(root) }

func worktrees(root string) []string {
	out, err := exec.CommandContext(context.Background(), "git", "-C", root, "worktree", "list", "--porcelain").Output()
	if err != nil {
		return []string{root}
	}
	var list []string
	for _, block := range strings.Split(string(out), "\n\n") {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		p, ok := strings.CutPrefix(lines[0], "worktree ")
		if ok && !strings.Contains("\n"+block+"\n", "\nbare\n") {
			list = append(list, p)
		}
	}
	if len(list) == 0 {
		return []string{root}
	}
	return list
}

// linkedParent refuses rel when a directory on its way is a symbolic link,
// naming it, before os.Root would refuse it as an escape.
func linkedParent(worktree, rel string) error {
	parts := strings.Split(filepath.ToSlash(filepath.Clean(rel)), "/")
	for i := 1; i < len(parts); i++ {
		dir := filepath.Join(append([]string{worktree}, parts[:i]...)...)
		if info, err := os.Lstat(dir); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s", errUnsafePath, filepath.ToSlash(filepath.Join(parts[:i]...)))
		}
	}
	return nil
}
