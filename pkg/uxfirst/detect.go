package uxfirst

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/insajin/autopus-adk/pkg/detect"
)

// uiDeps are package.json dependencies that make a package a web UI: the
// registry's packages that render screens.
var uiDeps = detect.WebPackageNames(func(p detect.WebPackage) bool { return p.RendersUI })

// maxManifestBytes bounds a package.json read by the Stop hook.
const maxManifestBytes = 1 << 20

// WebUI returns a function answering whether a file's nearest package.json
// (up to root) declares a UI framework; answers are cached per directory.
func WebUI(root string) func(string) bool {
	cache := map[string]bool{}
	return func(file string) bool {
		for dir := path.Dir(file); ; dir = path.Dir(dir) {
			if v, ok := cache[dir]; ok {
				return v
			}
			if ui, found := manifestUI(root, path.Join(dir, "package.json")); found {
				cache[dir] = ui
				return ui
			}
			if dir == "." || dir == "/" {
				cache[dir] = false
				return false
			}
		}
	}
}

func manifestUI(root, rel string) (ui, found bool) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return false, false
	}
	defer func() { _ = r.Close() }()
	info, err := r.Lstat(rel)
	if err != nil || !info.Mode().IsRegular() {
		return false, false
	}
	if info.Size() > maxManifestBytes {
		return false, true
	}
	data, err := r.ReadFile(rel)
	if err != nil {
		return false, true
	}
	var pkg map[string]json.RawMessage
	if json.Unmarshal(data, &pkg) != nil {
		return false, true
	}
	for _, field := range []string{"dependencies", "devDependencies", "peerDependencies"} {
		var deps map[string]any
		if json.Unmarshal(pkg[field], &deps) != nil {
			continue
		}
		for _, d := range uiDeps {
			if _, ok := deps[d]; ok {
				return true, true
			}
		}
	}
	return false, true
}

// NewFiles lists the changed files that HEAD does not have: added to the
// index or untracked (not ignored). A staged rename of an existing screen
// (moving a page into a route group) is not new. Without a HEAD every
// changed file is new.
func NewFiles(ctx context.Context, root string, changed []string) []string {
	if exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--verify", "--quiet", "HEAD").Run() != nil {
		return changed
	}
	added := map[string]bool{}
	if out, err := exec.CommandContext(ctx, "git", "-C", root, "diff", "--name-only", "--diff-filter=A", "--find-renames",
		"-z", "HEAD", "--").Output(); err == nil {
		for _, f := range bytes.Split(out, []byte{0}) {
			added[string(f)] = true
		}
	}
	if out, err := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "--others", "--exclude-standard", "-z").Output(); err == nil {
		for _, f := range bytes.Split(out, []byte{0}) {
			added[string(f)] = true
		}
	}
	var out []string
	for _, f := range changed {
		if added[f] {
			out = append(out, f)
		}
	}
	return out
}

// A rewrite is an existing file that gained at least minRewriteLines lines
// making up at least half of what it is now: a redesign, not a small edit.
const minRewriteLines = 60

// Rewritten lists the changed files that HEAD has and this change largely
// rewrote. Whitespace does not count, so wrapping markup in a new parent is
// no rewrite, and a renamed file is compared with what it was.
func Rewritten(ctx context.Context, root string, changed []string) []string {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "diff", "--numstat", "--no-ext-diff", "--ignore-all-space",
		"--ignore-blank-lines",
		"--diff-filter=MR", "--find-renames", "-z", "HEAD", "--").Output()
	if err != nil {
		return nil
	}
	added := map[string]int{}
	fields := strings.Split(string(out), "\x00")
	for i := 0; i < len(fields); i++ {
		stat := strings.SplitN(fields[i], "\t", 3)
		if len(stat) != 3 {
			continue
		}
		name := stat[2]
		if name == "" { // a rename: "added TAB deleted TAB NUL old NUL new"
			if i+2 >= len(fields) {
				break
			}
			name = fields[i+2]
			i += 2
		}
		if n, err := strconv.Atoi(stat[0]); err == nil { // "-" for a binary file
			added[name] = n
		}
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil
	}
	defer func() { _ = r.Close() }()
	var files []string
	for _, f := range changed {
		if added[f] < minRewriteLines {
			continue
		}
		data, err := r.ReadFile(f)
		if err != nil {
			continue
		}
		lines := bytes.Count(data, []byte{'\n'})
		if !bytes.HasSuffix(data, []byte{'\n'}) {
			lines++ // git counts an unterminated last line
		}
		if added[f]*2 >= lines {
			files = append(files, f)
		}
	}
	return files
}

// exemptMark is `autopus:ux-exempt <reason>` at the start of a comment.
var exemptMark = regexp.MustCompile(`autopus:ux-exempt\b[ \t:]*([^\n]*)`)

// maxExemptScan bounds how much of a file the marker search reads.
const maxExemptScan = 64 << 10

// Exemption reads the file's exemption marker: found when the marker is
// present, reason empty when it gives none (which exempts nothing).
func Exemption(root, file string) (reason string, found bool) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return "", false
	}
	defer func() { _ = r.Close() }()
	f, err := r.Open(file)
	if err != nil {
		return "", false
	}
	defer func() { _ = f.Close() }()
	head, _ := io.ReadAll(io.LimitReader(f, maxExemptScan))
	m := exemptMark.FindSubmatch(head)
	if m == nil {
		return "", false
	}
	return exemptReason(string(m[1])), true
}

// commentClosers end the comment the marker sits in: `*/` (JSX, CSS, C-like),
// `-->` (HTML), `--}}` and `}}` (Handlebars, Blade), `%>` (ERB, JSP), `#}`
// (Jinja), `{%` (Liquid's endcomment).
var commentClosers = []string{"*/", "-->", "--}}", "}}", "--%>", "%>", "#}", "{%"}

// exemptReason is the marker's text up to the comment's end; text without a
// letter or digit (a bare marker, stray punctuation) is no reason.
func exemptReason(rest string) string {
	cut := len(rest)
	for _, closer := range commentClosers {
		if i := strings.Index(rest, closer); i >= 0 && i < cut {
			cut = i
		}
	}
	reason := strings.TrimSpace(rest[:cut])
	if !strings.ContainsFunc(reason, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return ""
	}
	return reason
}
