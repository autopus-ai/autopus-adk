package debt

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// pinnedByPrefix starts the reason of a row that declares a real mirror
// kept in step by a parity test: `pinned-by: <test name> [why]`. It tells a
// reviewer "pinned" apart from "not a mirror", and a row whose test no test
// file mentions any more is reported, so a removed test cannot leave its
// mirror declared.
const pinnedByPrefix = "pinned-by:"

// pinnedTest returns the test a reason names after pinnedByPrefix; ok is
// false for any other reason, and name is "" when the prefix names nothing.
func pinnedTest(reason string) (name string, ok bool) {
	rest, ok := strings.CutPrefix(reason, pinnedByPrefix)
	if !ok {
		return "", false
	}
	if fields := strings.Fields(rest); len(fields) > 0 {
		return fields[0], true
	}
	return "", true
}

// isTestFile reports a test file of the languages the scan reads.
func isTestFile(f string) bool {
	base := path.Base(f)
	for _, suffix := range []string{"_test.go", "_test.py"} {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	if strings.HasPrefix(base, "test_") && strings.HasSuffix(base, ".py") {
		return true
	}
	for _, infix := range []string{".test.", ".spec."} {
		if strings.Contains(base, infix) {
			return true
		}
	}
	return false
}

// checkPinned moves each row whose pinned-by test is missing, or that names
// none, from the valid rows to the bad ones. files are the scanned files,
// relative to root; only test files among them are read, and only while a
// named test is still unfound.
func (fp *falsePositives) checkPinned(root string, files []string) {
	want := map[string]bool{}
	for _, r := range fp.rows {
		if name, ok := pinnedTest(r.reason); ok && name != "" {
			want[name] = false
		}
	}
	missing := len(want)
	for _, f := range files {
		if missing == 0 {
			break
		}
		if !isTestFile(f) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		for name, found := range want {
			if !found && bytes.Contains(data, []byte(name)) {
				want[name] = true
				missing--
			}
		}
	}
	kept := fp.rows[:0:0]
	for _, r := range fp.rows {
		name, ok := pinnedTest(r.reason)
		switch {
		case ok && name == "":
			fp.bad = append(fp.bad, badRow(r.line, fmt.Sprintf("%s says %q but names no test", EscapeKey(r.key), pinnedByPrefix)))
		case ok && !want[name]:
			fp.bad = append(fp.bad, badRow(r.line, fmt.Sprintf("%s is pinned by %s, which no test file mentions; "+
				"name the test that keeps the mirror in step, or give another reason", EscapeKey(r.key), name)))
		default:
			kept = append(kept, r)
		}
	}
	fp.rows = kept
}
