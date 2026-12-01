package projctx

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/diskgate"
)

// shellScripts are the repository shell scripts a shell line runs, as
// paths relative to the root: `bash path.sh`, `sh -e path.sh`, `./path.sh`,
// or a path with a shebang at the start of a command. dir is the directory
// the line runs in. A script is read, never run.
func (r *Repo) shellScripts(text, dir string) []string {
	words := shellWords(text)
	var out []string
	for i := 0; i < len(words); i++ {
		if i > 0 && !isOperator(words[i-1]) {
			continue // only a command's first word starts a script
		}
		cand := words[i]
		if diskgate.IsShell(path.Base(cand)) {
			j := i + 1
			for j < len(words) && strings.HasPrefix(words[j], "-") {
				j++ // shell options such as -e or -eux
			}
			if j >= len(words) || isOperator(words[j]) {
				continue
			}
			cand = words[j]
		}
		if p, ok := r.scriptPath(cand, dir, diskgate.IsShell(path.Base(words[i]))); ok && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// scriptPath resolves word to a script file inside the repository: a
// relative path (no variables, not leaving the root) to a file that a shell
// is told to run, that ends in .sh, or that starts with a shebang.
func (r *Repo) scriptPath(word, dir string, viaShell bool) (string, bool) {
	if word == "" || strings.ContainsAny(word, "$`*?") || path.IsAbs(word) {
		return "", false
	}
	if !viaShell && !strings.Contains(word, "/") && !strings.HasSuffix(word, ".sh") {
		return "", false // a bare name is a command on PATH
	}
	p := path.Join(dir, word)
	if p == ".." || strings.HasPrefix(p, "../") {
		return "", false
	}
	text, ok := r.Read(p)
	if !ok {
		return "", false
	}
	return p, viaShell || strings.HasSuffix(p, ".sh") || strings.HasPrefix(text, "#!")
}

var (
	arrayAssign = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=\((.*)\)$`)
	arrayGoRun  = regexp.MustCompile(`\bgo\s+"?\$\{([A-Za-z_][A-Za-z0-9_]*)\[@\]\}"?`)
)

// scriptLines are a script's logical lines with their line numbers,
// continuations joined and comments dropped. A go command built in an array
// (`args=(test -tags=x ...)` then `go "${args[@]}"`) is read as the go
// command it runs, at the line that builds it.
func (r *Repo) scriptLines(p string) []numberedLine {
	text, _ := r.Read(p)
	lines := shellLines(text, 1) // the shebang is a comment like any other
	ran := map[string]bool{}
	for _, l := range lines {
		for _, m := range arrayGoRun.FindAllStringSubmatch(l.text, -1) {
			ran[m[1]] = true
		}
	}
	for i, l := range lines {
		if m := arrayAssign.FindStringSubmatch(l.text); m != nil && ran[m[1]] {
			lines[i].text = "go " + m[2]
		}
	}
	return lines
}
