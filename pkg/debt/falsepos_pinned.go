package debt

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// A mirror row's reason `pinned-by: <test> [why]` says a parity test keeps a
// real mirror in step. It tells a reviewer "pinned" apart from "not a
// mirror", and a row whose test no test file declares any more is reported,
// so deleting the parity test brings the mirror back. The test is a Go test
// name (TestUserParity, matched as a whole word) or a quoted test title
// (`pinned-by: "user parity"`, matched with the quotes a test file writes
// around it).
var (
	pinnedByPrefix = regexp.MustCompile(`(?i)^\s*pinned[- ]by\s*:`)
	pinnedQuoted   = regexp.MustCompile(`^\s*["'` + "`" + `]([^"'` + "`" + `]+)["'` + "`" + `]`)
)

// pinnedTest returns how a test file must mention the named test; ok is
// false for a reason without the prefix, and the pattern is nil when the
// prefix names nothing.
func pinnedTest(reason string) (name string, pattern *regexp.Regexp, ok bool) {
	loc := pinnedByPrefix.FindStringIndex(reason)
	if loc == nil {
		return "", nil, false
	}
	rest := reason[loc[1]:]
	if m := pinnedQuoted.FindStringSubmatch(rest); m != nil && strings.TrimSpace(m[1]) != "" {
		title := m[1]
		return `"` + title + `"`, regexp.MustCompile(`["'` + "`" + `]` + regexp.QuoteMeta(title) + `["'` + "`" + `]`), true
	}
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return "", nil, true
	}
	return fields[0], regexp.MustCompile(`(?:^|[^A-Za-z0-9_])` + regexp.QuoteMeta(fields[0]) + `(?:[^A-Za-z0-9_]|$)`), true
}

// checkPinned moves each mirror row whose pinned-by test is missing, or that
// names none, from the valid rows to the bad ones. Only mirror rows are
// checked: other kinds keep any reason, and orphan and churned-pin rows are
// judged where those are measured. files are the scanned files, relative to
// root; only test files among them are read, and only while a named test is
// still unfound.
func (fp *falsePositives) checkPinned(root string, files []string) {
	isMirror := func(r falsePositive) bool { return strings.HasPrefix(r.key, string(KindMirror)+"\x00") }
	want := map[string]*regexp.Regexp{}
	found := map[string]bool{}
	for _, r := range fp.rows {
		if name, pattern, ok := pinnedTest(r.reason); ok && pattern != nil && isMirror(r) {
			want[name] = pattern
		}
	}
	for _, f := range files {
		if len(found) == len(want) {
			break
		}
		if !verifygate.IsTest(f) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		for name, pattern := range want {
			if !found[name] && pattern.Match(data) {
				found[name] = true
			}
		}
	}
	kept := fp.rows[:0:0]
	for _, r := range fp.rows {
		name, pattern, ok := pinnedTest(r.reason)
		switch {
		case !ok || !isMirror(r):
			kept = append(kept, r)
		case pattern == nil:
			fp.bad = append(fp.bad, badRow(r.line, fmt.Sprintf("%s says pinned-by but names no test", EscapeKey(r.key))))
		case !found[name]:
			fp.bad = append(fp.bad, badRow(r.line, fmt.Sprintf("%s is pinned by %s, which no test file declares; "+
				"name the test that keeps the mirror in step, or give another reason", EscapeKey(r.key), name)))
		default:
			kept = append(kept, r)
		}
	}
	fp.rows = kept
}
