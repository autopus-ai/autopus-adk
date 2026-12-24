package testgate

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/insajin/autopus-adk/pkg/diskgate"
)

// embedded are the commands looked for in the arguments of a wrapper script
// such as `heavy-lock.sh label go test ./...`.
var embedded = []string{"go", "cargo", "npm", "pnpm", "yarn", "bun", "npx", "bunx", "pytest", "python", "python3",
	"vitest", "jest", "playwright", "make", "sh", "bash", "zsh", "env", "nice", "time", "auto"}

func isEmbedded(word string) bool { return slices.Contains(embedded, filepath.Base(word)) }

// exec handles a command whose wrappers and assignments are gone.
func (w *walker) exec(words []string) {
	name, args := filepath.Base(words[0]), words[1:]
	if strings.HasPrefix(strings.ToLower(name), "mut") {
		w.out.mutantCalls++
	}
	w.noteEdit(name, args)
	switch name {
	case "cd", "pushd":
		w.chdir(args)
	case "auto":
		if len(args) > 2 && args[0] == "disk" && args[1] == "lease" {
			if sep := slices.Index(args, "--"); sep >= 0 && sep+1 < len(args) {
				w.command(args[sep+1:])
			}
		}
	case "go":
		w.goRun(args)
	case "gotestsum":
		if sep := slices.Index(args, "--"); sep >= 0 {
			w.goRun(append([]string{"test"}, args[sep+1:]...))
		}
	case "cargo":
		w.cargoRun(args)
	case "npm", "pnpm", "yarn", "bun":
		w.nodeRun(name, args)
	case "npx", "bunx":
		if tool, rest := firstArg(args, "-p", "--package"); tool != "" {
			w.command(append([]string{tool}, rest...))
		}
	case "vitest", "jest", "playwright":
		w.nodeTool(name, args)
	case "pytest":
		w.pytestRun(args)
	case "python", "python3":
		if len(args) >= 2 && args[0] == "-m" && args[1] == "pytest" {
			w.pytestRun(args[2:])
		}
	case "uv", "poetry":
		if sub, rest := firstArg(args); sub == "run" {
			if i := slices.IndexFunc(rest, isEmbedded); i >= 0 {
				w.command(rest[i:])
			}
		}
	case "corepack":
		if len(args) > 0 {
			w.command(args)
		}
	case "make", "gmake":
		w.makeRun(args)
	default:
		w.script(name, words)
	}
}

func (w *walker) chdir(args []string) {
	target := "~"
	for _, a := range args {
		if a == "--" || (strings.HasPrefix(a, "-") && a != "-") {
			continue
		}
		target = a
		break
	}
	// `cd -` and a directory that is not there leave the place unknown.
	if target == "-" {
		w.dir = ""
	} else {
		w.dir = w.path(target)
	}
	w.env["PWD"] = w.dir
}

// script follows `sh -c text`, `sh file`, `./file.sh` and the command handed
// to a wrapper script.
func (w *walker) script(name string, words []string) {
	args, file := words[1:], ""
	if diskgate.IsShell(name) {
		if text, ok := diskgate.ShellScript(args); ok {
			w.nested(func(in *walker) { in.line(text) })
			return
		}
		if slices.ContainsFunc(args[:max(slices.IndexFunc(args, func(a string) bool { return !strings.HasPrefix(a, "-") }), 0)], noExec) {
			return
		}
		if file, args = firstArg(args, "-o", "-O", "--rcfile", "--init-file"); file == "" {
			return
		}
	} else if strings.ContainsRune(words[0], '/') || strings.HasSuffix(name, ".sh") {
		file = words[0]
	} else {
		return
	}
	if path := w.path(file); path != "" && !w.out.active[path] && (w.ci || RepoRoot(filepath.Dir(path)) == "") {
		if text, ok := readScript(path); ok && looksLikeShell(path, text) {
			w.out.Text += "\n" + filepath.Base(path) + "\n" + text
			w.nested(func(in *walker) {
				if in.out.active == nil {
					in.out.active = map[string]bool{}
				}
				in.out.active[path] = true
				defer delete(in.out.active, path)
				in.env["0"] = path
				for n := 1; n <= 9; n++ {
					value, ok := "", true
					if n <= len(args) {
						value, ok = w.expand(args[n-1])
					}
					if !ok {
						value = unknownWord
					}
					in.env[strconv.Itoa(n)] = value
				}
				in.line(scriptPlaces(text, path))
			})
		}
	}
	if i := slices.IndexFunc(args, isEmbedded); i >= 0 {
		w.command(args[i:])
	}
}

// noExec matches the options that make a shell only check a script's syntax.
func noExec(a string) bool { return !strings.HasPrefix(a, "--") && strings.ContainsRune(a, 'n') }

var (
	scriptDir = regexp.MustCompile(`\$\(dirname (?:--  *)?"?\$(?:\{?0\}?|\{BASH_SOURCE(?:\[0\])?(?::-\$0)?\})"?\)`)
	cdPwd     = regexp.MustCompile(`\$\(cd (?:-- )?"?([^"$()]+)"? (?:>/dev/null (?:2>&1 )?)?&& pwd(?: -P)?\)`)
	topLevel  = regexp.MustCompile(`\$\(git rev-parse --show-toplevel\)`)
)

// scriptPlaces writes out the usual ways a script finds its own directory
// and its repository.
func scriptPlaces(text, path string) string {
	text = scriptDir.ReplaceAllLiteralString(text, filepath.Dir(path))
	if root := RepoRoot(filepath.Dir(path)); root != "" {
		text = topLevel.ReplaceAllLiteralString(text, root)
	}
	return cdPwd.ReplaceAllString(text, "$1")
}

// noteEdit counts a command that may change a source file.
func (w *walker) noteEdit(name string, args []string) {
	namesGo := slices.ContainsFunc(args, goSource)
	inPlace := slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, "-") && strings.Contains(a, "i") })
	sub, _ := firstArg(args, "-C")
	edits := false
	switch name {
	case "cp", "mv", "tee", "install":
		edits = namesGo
	case "sed", "gsed", "perl":
		edits = inPlace
	case "git":
		edits = slices.Contains([]string{"checkout", "restore", "apply", "stash"}, sub)
	case "python", "python3":
		edits = len(args) > 0 && args[0] != "-m"
	case "patch":
		edits = true
	}
	if !edits {
		return
	}
	w.out.edits++
	if w.loops > 0 {
		w.out.loopEdits++
		if namesGo {
			w.out.loopGoEdits++
		}
	}
}

func looksLikeShell(path, text string) bool {
	first, _, _ := strings.Cut(text, "\n")
	if strings.HasPrefix(first, "#!") {
		return strings.Contains(first, "sh")
	}
	return strings.HasSuffix(path, ".sh") || strings.HasSuffix(path, ".bash") || strings.HasSuffix(path, ".zsh")
}

func (w *walker) add(r Run) {
	r.InLoop = w.loops > 0
	r.uncertain = w.conds > 0 || slices.Contains(w.braces, true)
	slices.Sort(r.Variant)
	w.out.Runs = append(w.out.Runs, r)
}

// firstArg returns the first operand, skipping options and the value of each
// option in valued, and what follows it.
func firstArg(args []string, valued ...string) (string, []string) {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case slices.Contains(valued, a):
			i++
		case a == "--":
		case strings.HasPrefix(a, "-"), strings.HasPrefix(a, "+"):
		default:
			return a, args[i+1:]
		}
	}
	return "", nil
}

// option splits `--name=value`; with a separate value in next it reports
// that next was used, when name is in valued.
func option(arg, next string, valued []string) (name, value string, usedNext bool) {
	if name, value, ok := strings.Cut(arg, "="); ok {
		return name, value, false
	}
	if slices.Contains(valued, arg) {
		return arg, next, true
	}
	return arg, "", false
}

func at(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

func display(words ...string) string {
	text := strings.Join(words, " ")
	if r := []rune(text); len(r) > 100 {
		return string(r[:100]) + "…"
	}
	return text
}
