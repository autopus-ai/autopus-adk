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

// identifiers calls f with each identifier of a code line outside its
// string literals and comments; inBlock carries a block comment across
// lines.
func identifiers(line string, inBlock *bool, f func(string)) {
	for i := 0; i < len(line); {
		c := line[i]
		switch {
		case *inBlock:
			if j := strings.Index(line[i:], "*/"); j >= 0 {
				*inBlock, i = false, i+j+2
				continue
			}
			return
		case c == '/' && i+1 < len(line) && line[i+1] == '/':
			return
		case c == '/' && i+1 < len(line) && line[i+1] == '*':
			*inBlock, i = true, i+2
		case c == '"' || c == '\'' || c == '`':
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
