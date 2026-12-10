package debt

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// read parses `git log -p -U0`. A hunk header gives its counts of removed
// and added lines, so a content line starting with "---" or "+++" is never
// taken for a file header.
func (st *churnState) read(r *bufio.Reader) error {
	var file, renameFrom string
	for {
		line, err := r.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if line == "" && err != nil {
			return nil
		}
		line = strings.TrimSuffix(line, "\n")
		switch {
		case strings.HasPrefix(line, "diff --git "):
			file, renameFrom = "", ""
		case strings.HasPrefix(line, "rename from "):
			renameFrom = unquotePath(strings.TrimPrefix(line, "rename from "))
		case strings.HasPrefix(line, "rename to "):
			st.rename(renameFrom, unquotePath(strings.TrimPrefix(line, "rename to ")))
		case strings.HasPrefix(line, "+++ "):
			file = strings.TrimPrefix(unquotePath(strings.TrimPrefix(line, "+++ ")), "b/")
			if line == "+++ /dev/null" || !verifygate.IsTest(file) || strings.Contains("/"+file, "/testdata/") {
				file = ""
			}
		case strings.HasPrefix(line, "@@ "):
			minus, plus, ok := hunkCounts(line)
			if !ok {
				continue
			}
			old, added, rerr := readHunk(r, minus, plus)
			if rerr != nil {
				return rerr
			}
			if file != "" {
				st.hunk(file, old, added)
			}
		}
		if err != nil {
			return nil
		}
	}
}

// readHunk reads a hunk's removed and added lines, skipping git's
// "\ No newline at end of file" notes.
func readHunk(r *bufio.Reader, minus, plus int) (old, added []string, err error) {
	for len(old) < minus || len(added) < plus {
		line, rerr := r.ReadString('\n')
		if line == "" && rerr != nil {
			return old, added, nil // a truncated stream: keep what was read
		}
		line = strings.TrimSuffix(line, "\n")
		switch {
		case strings.HasPrefix(line, "-") && len(old) < minus:
			old = append(old, line[1:])
		case strings.HasPrefix(line, "+") && len(added) < plus:
			added = append(added, line[1:])
		}
		if rerr != nil {
			return old, added, nil
		}
	}
	return old, added, nil
}

// hunkCounts reads "@@ -a[,b] +c[,d] @@": b and d (1 when left out).
func hunkCounts(h string) (minus, plus int, ok bool) {
	f := strings.Fields(h)
	if len(f) < 3 || !strings.HasPrefix(f[1], "-") || !strings.HasPrefix(f[2], "+") {
		return 0, 0, false
	}
	count := func(r string) int {
		if _, n, found := strings.Cut(r, ","); found {
			v, err := strconv.Atoi(n)
			if err != nil {
				return -1
			}
			return v
		}
		return 1
	}
	minus, plus = count(f[1][1:]), count(f[2][1:])
	return minus, plus, minus >= 0 && plus >= 0
}

// unquotePath reads a path git printed in C quotes (core.quotepath=false
// still quotes control characters and quotes themselves).
func unquotePath(p string) string {
	if strings.HasPrefix(p, `"`) {
		if s, err := strconv.Unquote(p); err == nil {
			return s
		}
	}
	return p
}
