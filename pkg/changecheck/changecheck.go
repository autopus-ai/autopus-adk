// Package changecheck judges the lines a change adds for faults that only
// show against the rest of the code: a copy that drops a field of its type
// and a test that always skips itself. Nothing here is recorded in the debt
// baseline; code the change left alone is not judged.
package changecheck

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/jstext"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Check returns the blocking items of the change since base. Its error says
// what could not be judged; the items found by then are still returned.
func Check(ctx context.Context, root, base string) ([]debt.Item, error) {
	added := verifygate.AddedLinesSince(ctx, root, base)
	items := alwaysSkipped(root, added)
	copies, err := partialCopies(ctx, root, base, added)
	return append(items, copies...), err
}

func alwaysSkipped(root string, added verifygate.Added) []debt.Item {
	var out []debt.Item
	for _, t := range verifygate.ChangedTests(root, added) {
		if t.Always && !t.Allowed {
			out = append(out, item(debt.KindSkippedTest, t.File, t.Skips, t.Name+" always skips itself, so it proves nothing", t.Name))
		}
	}
	for _, f := range added.Files() {
		if jsTest.MatchString(f) {
			out = append(out, skippedJS(root, f, added)...)
		}
	}
	return out
}

// MaySkip lists the changed Go tests that skip under a condition, for a
// reader: only a run tells whether they proved anything.
func MaySkip(ctx context.Context, root, base string) []string {
	var out []string
	for _, t := range verifygate.ChangedTests(root, verifygate.AddedLinesSince(ctx, root, base)) {
		if t.Skips > 0 && !t.Always && !t.Allowed {
			out = append(out, fmt.Sprintf("%s:%d %s", t.File, t.Skips, t.Name))
		}
	}
	return out
}

var (
	jsTest = regexp.MustCompile(`\.(?:test|spec)\.[cm]?[jt]sx?$`)
	// A title argument tells a skipped case from Playwright's conditional
	// test.skip(condition, reason) inside one. It is matched on text whose
	// comments and strings are blanked, so only code counts.
	jsSkip = regexp.MustCompile("(?:^|[^\\w.$])(?:(?:it|test|describe)(?:\\.(?:describe|concurrent|serial|parallel|only))*\\.(?:skip|fixme)|x(?:it|test|describe))" +
		"(?:(\\.each)\\b|\\s*(?:<[^()]*>)?\\s*\\(\\s*([\"'`]))")
	jsAllowSkip = regexp.MustCompile(`^[\s/*]*autopus:allow\s+skipped-test\s+\S`)
)

func skippedJS(root, file string, added verifygate.Added) []debt.Item {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return nil
	}
	var out []debt.Item
	src := string(data)
	lines := strings.Split(src, "\n")
	code := jstext.Mask(src, true)
	for _, m := range jsSkip.FindAllStringSubmatchIndex(code, -1) {
		start := m[0]
		for !strings.ContainsRune("itdx", rune(code[start])) { // the character before the call
			start++
		}
		from, to := 1+strings.Count(code[:start], "\n"), 1+strings.Count(code[:m[1]], "\n")
		if !added.Touches(file, from, to) || from > 1 && jsAllowSkip.MatchString(lines[from-2]) {
			continue
		}
		title := "a table of cases"
		if m[4] >= 0 {
			rest := src[m[5]:]
			if end := strings.IndexByte(rest, src[m[4]]); end >= 0 {
				rest = rest[:end]
			}
			title, _, _ = strings.Cut(rest, "\n")
		}
		out = append(out, item(debt.KindSkippedTest, file, from, title+": always skipped, so it proves nothing", title))
	}
	return out
}

func item(kind debt.Kind, file string, line int, text, key string) debt.Item {
	return debt.Item{Kind: kind, Key: string(kind) + "\x00" + file + "\x00" + key, File: file, Line: line, Lines: 1, Text: text}
}
