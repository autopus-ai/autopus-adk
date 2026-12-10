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
	var file, oldFile, renameFrom string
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
			file, oldFile, renameFrom = "", "", ""
		case strings.HasPrefix(line, "rename from "):
			renameFrom = unquotePath(strings.TrimPrefix(line, "rename from "))
		case strings.HasPrefix(line, "rename to "):
			st.rename(renameFrom, unquotePath(strings.TrimPrefix(line, "rename to ")))
		case strings.HasPrefix(line, "--- "):
			oldFile = diffPath(line, "a/")
		case strings.HasPrefix(line, "+++ "):
			file = diffPath(line, "b/")
			if file == "/dev/null" {
				st.drop(oldFile) // the file is deleted: its lines end
			}
			if !churnTestFile(file) {
				file = ""
			}
		case strings.HasPrefix(line, "@@ "):
			h, ok := hunkHeader(line)
			if !ok {
				continue
			}
			runs, rerr := readHunk(r, h)
			if rerr != nil {
				return rerr
			}
			for _, run := range runs {
				if file != "" {
					st.group(file, run)
				}
			}
		}
		if err != nil {
			return nil
		}
	}
}

// diffPath reads the path of a "--- " or "+++ " line: git ends a path
// holding a space with a tab, and quotes an unusual one.
func diffPath(line, prefix string) string {
	p := unquotePath(strings.TrimSuffix(line[4:], "\t"))
	if p == "/dev/null" {
		return p
	}
	return strings.TrimPrefix(p, prefix)
}

// churnTestFile is a test file whose lines are edited by hand: a test
// verifygate.IsTest knows, outside testdata and snapshots.
func churnTestFile(f string) bool {
	return f != "" && f != "/dev/null" && verifygate.IsTest(f) && !strings.Contains("/"+f, "/testdata/") &&
		!strings.Contains("/"+f, "/__snapshots__/") && !strings.HasSuffix(f, ".snap")
}

// hunkRun is a run of removed lines and the added lines that replace
// them, with the line number each side starts at.
type hunkRun struct {
	old, added   []string
	oldAt, newAt int
}

// readHunk reads a hunk's runs of removed and added lines: a context line
// (from a configured context or inter-hunk context) counts on both sides
// and ends a run. Git's "\ No newline at end of file" notes are skipped.
func readHunk(r *bufio.Reader, h hunkRun) (runs []hunkRun, err error) {
	minus, plus := len(h.old), len(h.added) // the header's counts
	oldAt, newAt := h.oldAt, h.newAt
	run := hunkRun{oldAt: oldAt, newAt: newAt}
	flush := func() {
		if len(run.old)+len(run.added) > 0 {
			runs = append(runs, run)
		}
		run = hunkRun{oldAt: oldAt, newAt: newAt}
	}
	for minus > 0 || plus > 0 {
		line, rerr := r.ReadString('\n')
		if line == "" && rerr != nil {
			break // a truncated stream: keep what was read
		}
		line = strings.TrimSuffix(line, "\n")
		switch {
		case strings.HasPrefix(line, "\\"):
		case strings.HasPrefix(line, "-") && minus > 0:
			run.old = append(run.old, line[1:])
			minus--
			oldAt++
		case strings.HasPrefix(line, "+") && plus > 0:
			run.added = append(run.added, line[1:])
			plus--
			newAt++
		default: // context: " text", or "" under diff.suppressBlankEmpty
			oldAt++
			newAt++
			flush()
			minus--
			plus--
		}
		if rerr != nil {
			break
		}
	}
	flush()
	return runs, nil
}

// hunkHeader reads "@@ -a[,b] +c[,d] @@" into a run of b removed and d
// added lines (1 when left out) starting at lines a and c; the line slices
// only carry the counts.
func hunkHeader(h string) (hunkRun, bool) {
	f := strings.Fields(h)
	if len(f) < 3 || !strings.HasPrefix(f[1], "-") || !strings.HasPrefix(f[2], "+") {
		return hunkRun{}, false
	}
	read := func(r string) (start, count int, ok bool) {
		a, n, found := strings.Cut(r, ",")
		start, err1 := strconv.Atoi(a)
		count, err2 := 1, error(nil)
		if found {
			count, err2 = strconv.Atoi(n)
		}
		return start, count, err1 == nil && err2 == nil && count >= 0
	}
	oa, oc, ok1 := read(f[1][1:])
	na, nc, ok2 := read(f[2][1:])
	if !ok1 || !ok2 {
		return hunkRun{}, false
	}
	return hunkRun{old: make([]string, oc), added: make([]string, nc), oldAt: oa, newAt: na}, true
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
