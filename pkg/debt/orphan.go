package debt

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// KindOrphan is a half-wired implementation: a function nothing in the
// product calls, a route no client requests, a table nothing reads or
// writes. It is a report for the cleanup and never blocks (an
// implementation wired in steps is half-wired on purpose for a while).
const KindOrphan Kind = "orphan"

// The sorts of orphan, the first word of an orphan item's text.
const (
	OrphanCode  = "uncalled-code"
	OrphanRoute = "uncalled-route"
	OrphanTable = "unused-table"
)

// srcFile is one file the orphan measure reads.
type srcFile struct {
	path    string // relative to its root; under an extra root, prefixed with it
	lines   []string
	product bool // project code that is not a test or generated
	test    bool
}

// codeExts are the languages whose string literals may call a route.
var codeExts = map[string]bool{".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
	".rs": true, ".swift": true, ".kt": true, ".py": true, ".dart": true, ".java": true, ".rb": true, ".php": true, ".cs": true,
	".vue": true, ".svelte": true, ".sql": true}

// readTree reads root's code files (git's view, third-party skipped). An
// extra root is read as callers only: its files are marked not product.
func readTree(ctx context.Context, root, prefix string, own bool) ([]srcFile, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("debt: git ls-files %s: %w", root, err)
	}
	var files []srcFile
	for _, f := range strings.Split(string(out), "\x00") {
		if f == "" || !codeExts[strings.ToLower(path.Ext(f))] || isThirdParty(f) {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(f))
		fi, err := os.Lstat(full)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxBytes(f) {
			continue
		}
		data, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		sf := srcFile{path: path.Join(prefix, f), lines: strings.Split(string(data), "\n"), test: verifygate.IsTest(f)}
		sf.product = own && !sf.test && (verifygate.IsProductSource(root, f) || verifygate.IsMaintainedCode(root, f))
		files = append(files, sf)
	}
	return files, nil
}

// Orphans measures the half-wired implementations of root. Callers in the
// registry's extra caller roots count as calls of root's routes. It reads
// every code file, so it runs in a report, not in the Stop hook.
func Orphans(ctx context.Context, root string, extraCallers []string) (items []Item, warnings []string, err error) {
	files, err := readTree(ctx, root, "", true)
	if err != nil {
		return nil, nil, err
	}
	reg, err := LoadConcepts(root)
	if err != nil {
		return nil, nil, err
	}
	var callers []srcFile
	for _, c := range append(append([]string(nil), reg.Callers...), extraCallers...) {
		dir := c
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(root, filepath.FromSlash(c))
		}
		if _, err := os.Stat(dir); err != nil {
			warnings = append(warnings, fmt.Sprintf("caller root %s is not on this machine; routes it calls count as uncalled", c))
			continue
		}
		more, err := readTree(ctx, dir, c, false)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("caller root %s could not be read (%v); routes it calls count as uncalled", c, err))
			continue
		}
		callers = append(callers, more...)
	}
	items = append(items, uncalledCode(files)...)
	items = append(items, uncalledRoutes(files, callers)...)
	items = append(items, unusedTables(files)...)
	fp := loadFalsePositives(root)
	items = append(fp.apply(items, true), fp.badOrphan...)
	sort.SliceStable(items, func(a, b int) bool {
		if items[a].File != items[b].File {
			return items[a].File < items[b].File
		}
		return items[a].Line < items[b].Line
	})
	return items, warnings, nil
}

func orphanItem(what, file string, line int, name, text string) Item {
	return Item{Kind: KindOrphan, Key: string(KindOrphan) + "\x00" + what + "\x00" + file + "\x00" + name,
		File: file, Line: line, Lines: 1, Text: what + " " + text}
}

// OrphanSort is an orphan item's sort (OrphanCode, OrphanRoute, OrphanTable).
func OrphanSort(it Item) string {
	s, _, _ := strings.Cut(it.Text, " ")
	return s
}

// scanState is what a code scan carries from one line to the next: a
// block comment, or a backtick string (a Go raw string or a JavaScript
// template literal) that spans lines.
type scanState struct {
	block bool
	raw   bool // inside a backtick string's text
	tmpl  bool // backtick strings interpolate ${...} (JavaScript)
	// interp holds the brace depth of each open ${...}, outermost first:
	// its code may open a nested template, whose text ends at its own
	// backtick and returns to the interpolation around it.
	interp []int
}

// identifiers calls f with each identifier of a code line outside its
// string literals and comments; st carries comment and raw-string state
// across lines, so a line that starts inside a raw string reads its text
// as text and the code after the closing backtick as code.
func identifiers(line string, st *scanState, f func(string)) {
	for i := 0; i < len(line); {
		c := line[i]
		switch {
		case st.block:
			if j := strings.Index(line[i:], "*/"); j >= 0 {
				st.block, i = false, i+j+2
				continue
			}
			return
		case st.raw:
			j := i
			for j < len(line) && line[j] != '`' && !(st.tmpl && line[j] == '$' && j+1 < len(line) && line[j+1] == '{') {
				if st.tmpl && line[j] == '\\' { // a Go raw string has no escapes
					j++
				}
				j++
			}
			switch {
			case j >= len(line):
				return
			case line[j] == '`':
				st.raw, i = false, j+1
			default:
				st.raw, st.interp, i = false, append(st.interp, 1), j+2
			}
		case len(st.interp) > 0 && (c == '{' || c == '}'):
			top := len(st.interp) - 1
			if c == '{' {
				st.interp[top]++
			} else if st.interp[top]--; st.interp[top] == 0 {
				st.raw, st.interp = true, st.interp[:top] // back in the template's text
			}
			i++
		case c == '/' && i+1 < len(line) && line[i+1] == '/':
			return
		case c == '/' && i+1 < len(line) && line[i+1] == '*':
			st.block, i = true, i+2
		case st.tmpl && c == '/' && regexStart(line[:i]):
			i = regexEnd(line, i)
		case c == '`':
			st.raw, i = true, i+1
		case c == '"' || c == '\'':
			j := i + 1
			for j < len(line) && line[j] != c {
				if line[j] == '\\' {
					j++
				}
				j++
			}
			i = j + 1
		case c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			j := i + 1
			for j < len(line) && (line[j] == '_' || line[j] >= 'a' && line[j] <= 'z' || line[j] >= 'A' && line[j] <= 'Z' || line[j] >= '0' && line[j] <= '9') {
				j++
			}
			f(line[i:j])
			i = j
		default:
			i++
		}
	}
}

// regexStart reports whether a JavaScript "/" after before opens a regex
// literal: nothing but an operator or an opening bracket comes before it.
func regexStart(before string) bool {
	b := strings.TrimRight(before, " \t")
	if b == "" || strings.HasSuffix(b, "return") {
		return true
	}
	return strings.ContainsRune("(,=:[!&|?{};+-*%>~^", rune(b[len(b)-1])) // not "<": a JSX closing tag
}

// regexEnd is the index after the regex literal that opens at line[i],
// its flags included: a "/" inside a character class does not close it.
func regexEnd(line string, i int) int {
	class := false
	for j := i + 1; j < len(line); j++ {
		switch c := line[j]; {
		case c == '\\':
			j++
		case c == '[':
			class = true
		case c == ']':
			class = false
		case c == '/' && !class:
			for j++; j < len(line) && line[j] >= 'a' && line[j] <= 'z'; j++ {
			}
			return j
		}
	}
	return len(line)
}
