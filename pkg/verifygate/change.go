package verifygate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// TreeChange is a work tree's change against a base, for checks that must tell
// moved code from changed code and must not mistake an unreadable base for
// an empty change.
type TreeChange struct {
	Added Added
	// DeletedOnly are files the change removed lines from without adding
	// any (deleted files included): nothing in them is left to examine.
	DeletedOnly []string
}

// ChangeSince reads root's change against base with rename detection: a
// file moved with `git mv`, or moved by hand (deleted, and an untracked
// file holding at least half of its lines), contributes only the lines
// that differ from its old content. An error says why the change could not
// be read, such as a base this clone does not have (a shallow clone).
func ChangeSince(ctx context.Context, root, base string) (TreeChange, error) {
	c := TreeChange{Added: Added{Lines: map[string]map[int]bool{}, Whole: map[string]bool{}}}
	if _, err := gitOutput(ctx, root, "rev-parse", "--verify", "--quiet", base+"^{commit}"); err != nil {
		return c, fmt.Errorf("base %q is not a commit in this clone (a shallow clone lacks older commits)", base)
	}
	diff, err := gitOutput(ctx, root, "-c", "core.quotePath=false", "diff", "--unified=0", "--no-color",
		"--no-ext-diff", "-M", base, "--")
	if err != nil {
		return c, fmt.Errorf("git diff %s: %w", base, err)
	}
	walkAdded(diff, int(^uint(0)>>1), c.Added.mark)
	stat, err := gitOutput(ctx, root, "-c", "core.quotePath=false", "diff", "--numstat", "-z", "-M", base, "--")
	if err != nil {
		return c, fmt.Errorf("git diff --numstat %s: %w", base, err)
	}
	removedOnly := parseNumstatZ(stat)
	out, err := gitOutput(ctx, root, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return c, fmt.Errorf("git ls-files: %w", err)
	}
	for _, f := range withoutHarnessPaths(strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")) {
		if f == "" {
			continue
		}
		if old := movedFrom(ctx, root, base, f, removedOnly); old != "" {
			removedOnly = slices.DeleteFunc(removedOnly, func(d string) bool { return d == old })
			if err := c.addMoved(ctx, root, base, old, f); err == nil {
				continue
			}
		}
		c.Added.Whole[f] = true
	}
	c.DeletedOnly = withoutHarnessPaths(removedOnly)
	slices.Sort(c.DeletedOnly)
	return c, nil
}

func (a Added) mark(file string, line int, _ string) {
	if a.Lines[file] == nil {
		a.Lines[file] = map[int]bool{}
	}
	a.Lines[file][line] = true
}

// parseNumstatZ reads `git diff --numstat -z -M`: the files with removed
// lines and none added, deleted files included. A rename entry is
// "add\tdel\t" NUL old NUL new; a binary file shows "-".
func parseNumstatZ(out []byte) (removedOnly []string) {
	fields := strings.Split(string(out), "\x00")
	for i := 0; i < len(fields); i++ {
		parts := strings.SplitN(fields[i], "\t", 3)
		if len(parts) < 3 {
			continue
		}
		path := parts[2]
		if path == "" && i+2 < len(fields) {
			path = fields[i+2] // a rename: the new path
			i += 2
		}
		if parts[0] == "0" && parts[1] != "0" && parts[1] != "-" {
			removedOnly = append(removedOnly, path)
		}
	}
	return removedOnly
}

// movedFrom returns the deleted file whose content at base shares at
// least half of its lines with the untracked file f, if any.
func movedFrom(ctx context.Context, root, base, f string, deleted []string) string {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
	if err != nil {
		return ""
	}
	have := map[string]int{}
	for _, l := range strings.Split(string(data), "\n") {
		if t := strings.TrimSpace(l); t != "" {
			have[t]++
		}
	}
	best, bestShare := "", 0.5
	for _, d := range deleted {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(d))); err == nil {
			continue // still present: lines were removed, the file was not
		}
		old, err := gitOutput(ctx, root, "show", base+":"+d)
		if err != nil {
			continue
		}
		total, shared := 0, 0
		seen := map[string]int{}
		for _, l := range strings.Split(string(old), "\n") {
			t := strings.TrimSpace(l)
			if t == "" {
				continue
			}
			total++
			if seen[t] < have[t] {
				shared++
			}
			seen[t]++
		}
		if total > 0 && float64(shared)/float64(total) >= bestShare {
			best, bestShare = d, float64(shared)/float64(total)
		}
	}
	return best
}

// addMoved marks the lines of f that differ from old's content at base.
func (c TreeChange) addMoved(ctx context.Context, root, base, old, f string) error {
	blob, err := gitOutput(ctx, root, "show", base+":"+old)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp("", "autopus-moved-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(blob); err != nil {
		_ = tmp.Close()
		return err
	}
	_ = tmp.Close()
	cmd := exec.CommandContext(ctx, "git", "diff", "--no-index", "--unified=0", "--no-color", "--no-ext-diff", tmp.Name(), f)
	cmd.Dir = root
	diff, err := cmd.Output()
	var exitErr *exec.ExitError
	if err != nil && !(errors.As(err, &exitErr) && exitErr.ExitCode() == 1) {
		return err // exit 1 only says the files differ
	}
	// Every hunk belongs to f, whatever path the header shows.
	walkAdded(diff, int(^uint(0)>>1), func(_ string, line int, text string) { c.Added.mark(f, line, text) })
	return nil
}

// FirstLine is the first line of s.
func FirstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
