package testgate

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var goValued = []string{"-run", "-skip", "-bench", "-count", "-timeout", "-tags", "-p", "-parallel", "-cpu", "-coverprofile",
	"-covermode", "-coverpkg", "-o", "-exec", "-list", "-fuzz", "-fuzztime", "-benchtime", "-shuffle", "-vet", "-mod",
	"-modfile", "-overlay", "-ldflags", "-gcflags", "-asmflags", "-cpuprofile", "-memprofile", "-blockprofile",
	"-mutexprofile", "-trace", "-outputdir", "-C"}

// matchAll are -run values that select every test.
var matchAll = []string{"", ".", ".*", "Test", "^Test", "Test.*", "^Test.*"}

func (w *walker) goRun(args []string) {
	dir := w.dir
	if len(args) >= 2 && args[0] == "-C" {
		dir, args = w.path(args[1]), args[2:]
	}
	if len(args) == 0 || args[0] != "test" {
		return
	}
	r := Run{Tool: "go", Match: display(append([]string{"go"}, args...)...), Dir: dir}
	in := *w
	in.dir = dir
	for _, name := range []string{"GOOS", "GOARCH"} {
		if _, set := w.lookup(name); set {
			r.Special = true // another platform's tests
		}
	}
	// GOFLAGS come before the command's own flags.
	if flags, set := w.lookup("GOFLAGS"); set {
		if strings.Contains(flags, unknownWord) {
			r.Special = true
		}
		args = slices.Concat(args[:1], strings.Fields(flags), args[1:])
	}
	for i := 1; i < len(args); i++ {
		a := args[i]
		if a == "-args" || a == "--args" {
			break
		}
		if !strings.HasPrefix(a, "-") {
			if strings.HasSuffix(a, ".go") {
				r.Filtered = true
				continue
			}
			r.Targets = append(r.Targets, in.goTarget(a))
			continue
		}
		name, value, used := option("-"+strings.TrimPrefix(strings.TrimLeft(a, "-"), "test."), at(args, i+1), goValued)
		if used {
			i++
		}
		switch name {
		case "-c", "-list", "-n", "-h", "-help":
			return // builds or lists; no test runs
		case "-C":
			dir = w.path(value)
			r.Dir, in.dir = dir, dir
		case "-run":
			r.Filtered = r.Filtered || !slices.Contains(matchAll, value)
		case "-skip":
			if value != "" && slices.Contains(matchAll, value) {
				return
			}
		case "-overlay":
			r.Special, r.overlay = true, true
		case "-fuzz", "-bench", "-exec", "-coverprofile":
			r.Special = true
		case "-count":
			n, err := strconv.Atoi(value)
			r.Special = r.Special || err != nil || n > 1
		case "-race":
			r.Race = value != "false"
		case "-short":
			r.Short = value != "false"
		case "-tags":
			if tags, ok := w.expand(value); ok {
				r.Tags = strings.FieldsFunc(tags, func(c rune) bool { return c == ',' || c == ' ' })
			} else {
				r.Special = true
			}
		}
	}
	if len(r.Targets) == 0 {
		r.Targets = []Target{{Dir: dir}}
	}
	w.add(r)
}

// goTarget resolves a package pattern: ./dir, ./dir/..., an absolute
// directory, or an import path of the module.
func (w *walker) goTarget(word string) Target {
	pattern, ok := w.expand(word)
	if !ok || w.dir == "" || pattern == "all" {
		return Target{Unknown: true}
	}
	trimmed, recursive := strings.CutSuffix(pattern, "...")
	if strings.Contains(trimmed, "...") {
		return Target{Unknown: true}
	}
	switch {
	case filepath.IsAbs(trimmed):
		return Target{Dir: filepath.Clean(trimmed), Recursive: recursive}
	case strings.HasPrefix(pattern, "."):
		return Target{Dir: filepath.Join(w.dir, trimmed), Recursive: recursive}
	}
	root := moduleRoot(w.dir)
	module := modulePath(root)
	if module == "" || !under(strings.TrimSuffix(trimmed, "/"), module) {
		return Target{Unknown: true}
	}
	return Target{Dir: filepath.Join(root, strings.TrimPrefix(trimmed, module)), Recursive: recursive}
}

var moduleLine = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`)

func modulePath(root string) string {
	if root == "" {
		return ""
	}
	text, _ := readScript(filepath.Join(root, "go.mod"))
	if m := moduleLine.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}
