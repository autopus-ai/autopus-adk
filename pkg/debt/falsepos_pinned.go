package debt

import (
	"bytes"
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
// so deleting the parity test brings the mirror back. An unquoted name is a
// Go test function (found as `func TestUserParity(`) or a one-word test title;
// a title of several words is quoted in the reason (`pinned-by: "user
// parity"`). A title counts only as the first argument of it/test/describe
// (it('user parity', ...)); a comment or another string naming it does not.
var (
	pinnedByPrefix = regexp.MustCompile(`(?i)^\s*pinned[- ]by\s*:`)
	pinnedQuoted   = regexp.MustCompile("^\\s*(?:\"([^\"]+)\"|'([^']+)'|`([^`]+)`)")
	goIdent        = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// pinnedRef is how a test file must name a pinned test: a cheap literal any
// matching file contains, then the exact pattern.
type pinnedRef struct {
	name    string
	literal []byte
	pattern *regexp.Regexp
	problem string // why the reason names no usable test
}

// pinnedTest reads a reason; ok is false for a reason without the prefix.
func pinnedTest(reason string) (ref pinnedRef, ok bool) {
	loc := pinnedByPrefix.FindStringIndex(reason)
	if loc == nil {
		return ref, false
	}
	rest := reason[loc[1]:]
	if m := pinnedQuoted.FindStringSubmatch(rest); m != nil {
		title := m[1] + m[2] + m[3]
		return pinnedRef{name: `"` + title + `"`, literal: []byte(title), pattern: titlePattern(title)}, true
	}
	fields := strings.Fields(rest)
	switch {
	case len(fields) == 0:
		return pinnedRef{problem: "names no test"}, true
	case !goIdent.MatchString(fields[0]):
		return pinnedRef{name: fields[0], problem: "names no Go test function or Rust test; quote a test title: pinned-by: \"<title>\""}, true
	}
	goFunc := `(?m)^func\s+(?:\([^)]*\)\s*)?` + regexp.QuoteMeta(fields[0]) + `\s*[\[(]`
	return pinnedRef{name: fields[0], literal: []byte(fields[0]),
		pattern: regexp.MustCompile(goFunc + "|" + titlePattern(fields[0]).String())}, true
}

// titlePattern finds a test whose title is exactly title: the first argument
// of it, test, describe or a sibling (it.each(...), test.skip), in a pair of
// quotes the title does not contain. Any other string holding the words, such
// as const role = 'user', is not a test.
func titlePattern(title string) *regexp.Regexp {
	var alts []string
	for _, q := range []string{`"`, `'`, "`"} {
		if !strings.Contains(title, q) {
			alts = append(alts, q+regexp.QuoteMeta(title)+q)
		}
	}
	return regexp.MustCompile(`\b(?:it|test|describe|suite|context|specify|bench)(?:\.\w+(?:\([^)]*\))?)*\s*\(\s*(?:` +
		strings.Join(alts, "|") + `)`)
}

// checkPinned moves each mirror row whose pinned-by test is missing, or that
// names none, from the valid rows to the bad ones. Only mirror rows are
// checked: other kinds keep any reason, and orphan and churned-pin rows are
// judged where those are measured. files are the scanned files, relative to
// root; only test files among them are read, and only while a named test is
// still unfound.
func (fp *falsePositives) checkPinned(root string, files []string, entries map[string]*fileEntry) {
	isMirror := func(r falsePositive) bool { return strings.HasPrefix(r.key, string(KindMirror)+"\x00") }
	want := map[string]pinnedRef{}
	found := map[string]bool{}
	for _, r := range fp.rows {
		if ref, ok := pinnedTest(r.reason); ok && ref.problem == "" && isMirror(r) {
			want[ref.name] = ref
		}
	}
	var parents map[string]string
	if len(want) > 0 {
		parents = rustTestParents(files, entries)
	}
	for _, f := range files {
		if len(found) == len(want) {
			break
		}
		if strings.HasSuffix(f, ".rs") {
			if c := entries[f].Circ; c != nil {
				for _, test := range c.Tests {
					if _, ok := want[test.Name]; ok && (test.RustInline || parents[f] != "") {
						found[test.Name] = true
					}
				}
			}
			continue
		}
		if !verifygate.IsTest(f) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		for name, ref := range want {
			// The literal filter keeps the pattern off nearly every file.
			if !found[name] && bytes.Contains(data, ref.literal) && ref.pattern.Match(data) {
				found[name] = true
			}
		}
	}
	kept := fp.rows[:0:0]
	for _, r := range fp.rows {
		ref, ok := pinnedTest(r.reason)
		switch {
		case !ok || !isMirror(r):
			kept = append(kept, r)
		case ref.problem != "":
			fp.bad = append(fp.bad, badRow(r.line, fmt.Sprintf("%s says pinned-by but %s", EscapeKey(r.key), ref.problem)))
		case !found[ref.name]:
			hint := ""
			if !strings.HasPrefix(ref.name, `"`) {
				hint = " (a test title goes in quotes: pinned-by: \"<title>\")"
			}
			fp.bad = append(fp.bad, badRow(r.line, fmt.Sprintf("%s is pinned by %s, which no test file declares%s; "+
				"name the test that keeps the mirror in step, or give another reason", EscapeKey(r.key), ref.name, hint)))
		default:
			kept = append(kept, r)
		}
	}
	fp.rows = kept
}

// markCircularPins notes on each circular-test candidate the mirror rows it
// pins: a parity test whose expected side is taken from the product pins
// nothing, so the row's mirror is not really kept in step (#483). It only
// adds to the report; the row stays valid.
func (fp *falsePositives) markCircularPins(items []Item) {
	pins := map[string][]string{}
	for _, r := range fp.rows {
		if ref, ok := pinnedTest(r.reason); ok && ref.problem == "" && strings.HasPrefix(r.key, string(KindMirror)+"\x00") {
			name := strings.Trim(ref.name, `"`)
			pins[name] = append(pins[name], fmt.Sprintf("%s:%d", FalsePositivesPath, r.line))
		}
	}
	for i, it := range items {
		if it.Kind != KindCircular {
			continue
		}
		name := it.Key[strings.LastIndex(it.Key, "\x00")+1:]
		if rows := pins[name]; len(rows) > 0 {
			items[i].Text += "; it is the pinned-by test of " + strings.Join(rows, ", ") +
				", check that it pins the contract with independent literals"
		}
	}
}
