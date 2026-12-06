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
	"strings"
	"unicode"
)

// uiDeps are package.json dependencies that make a package a web UI.
var uiDeps = []string{"react", "react-dom", "next", "vue", "nuxt", "svelte", "@sveltejs/kit", "@angular/core",
	"solid-js", "preact", "react-native", "expo", "astro", "@remix-run/react", "react-router", "react-router-dom",
	"@tanstack/react-router", "lit", "@builder.io/qwik"}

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
