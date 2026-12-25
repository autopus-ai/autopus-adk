package changecheck

import (
	"context"
	"os/exec"
	"slices"
	"strings"
)

// moves finds the old text of a file the change moved. git pairs only files
// it tracks, and a move in the work tree is a deletion and an untracked file.
type moves struct {
	root, base string
	gone       []string // the text of each deleted source file not yet paired
	read       bool
}

// from is the deleted file src came from: the one that shares the most lines
// with it, at least half of the longer one. Each stands for one move, so a
// file copied twice and deleted is still one new file.
func (m *moves) from(ctx context.Context, src string) string {
	if !m.read {
		m.read = true
		cmd := exec.CommandContext(ctx, "git", "diff", "--name-only", "-z", "--no-renames", "--diff-filter=D", "--relative", m.base, "--")
		cmd.Dir = m.root
		out, _ := cmd.Output()
		for _, f := range strings.Split(string(out), "\x00") {
			if uiSource.MatchString(f) {
				m.gone = append(m.gone, show(ctx, m.root, m.base, f))
			}
		}
	}
	best, most := -1, 0
	for i, old := range m.gone {
		if n := sharedLines(old, src); n > most {
			best, most = i, n
		}
	}
	if best < 0 {
		return ""
	}
	old := m.gone[best]
	m.gone = slices.Delete(m.gone, best, best+1)
	return old
}

// sharedLines counts the lines two texts share, or 0 when that is less than
// half of the longer one.
func sharedLines(a, b string) int {
	count := map[string]int{}
	lines := [2]int{}
	n := 0
	for i, text := range []string{a, b} {
		for _, l := range strings.Split(text, "\n") {
			if l = strings.TrimSpace(l); l == "" {
				continue
			}
			lines[i]++
			if i == 0 {
				count[l]++
			} else if count[l] > 0 {
				count[l]--
				n++
			}
		}
	}
	if 2*n < max(lines[0], lines[1]) {
		return 0
	}
	return n
}
