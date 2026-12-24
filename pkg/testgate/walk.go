package testgate

import (
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/diskgate"
)

// ReasonVar carries the reason that lets a refused command run.
const ReasonVar = "AUTOPUS_TEST_REASON"

const (
	maxDepth       = 4 // nested sh -c, scripts and package scripts
	maxScriptBytes = 256 << 10
	maxNested      = 200  // of them in one command; past it nothing is decided
	unknownWord    = "$?" // stands for a command substitution's output
)

var assignWord = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=`)

// Command is what a shell command line would do, as far as tests go.
type Command struct {
	Runs []Run
	// Reason is the value of AUTOPUS_TEST_REASON, set anywhere on the line.
	Reason string
	// Text is the line and every script it runs that could be read.
	Text string
	// mutantCalls counts commands named mut..., the helper function of a
	// hand-written mutation check.
	mutantCalls int
	// edits, loopEdits and loopGoEdits count commands that may change a
	// source file: anywhere, inside a loop, and there naming a .go file.
	edits, loopEdits, loopGoEdits int
	// nested counts scripts and quoted commands read; active holds the
	// scripts being read now.
	nested int
	active map[string]bool
}

// walker reads one command line in order, following cd, variables, wrappers
// and scripts.
type walker struct {
	out    *Command
	env    map[string]string
	arrays map[string][]string
	dir    string // "" when a cd could not be resolved
	// ci reads a workflow step: scripts of the repository are followed and
	// this machine's environment is not consulted. Otherwise only scripts
	// outside a repository are, the ones an agent writes: a project's own
	// script decides for itself what to run.
	ci    bool
	depth int
	loops int
	// conds counts the open then and case branches. braces holds the open
	// { groups, true for a function's body; function says the next one is.
	conds    int
	braces   []bool
	function bool
}

// Parse reads a shell command line run in dir.
func Parse(line, dir string) Command {
	out := &Command{Text: line}
	w := &walker{out: out, env: map[string]string{"PWD": dir}, dir: dir}
	w.line(line)
	if out.nested > maxNested {
		out.Runs = nil
	}
	return *out
}

// coversNote is a comment in a workflow step that states a run the step
// builds in a way a reader cannot follow:
//
//	# autopus:covers go test -tags integration ./internal/store
var coversNote = regexp.MustCompile(`(?m)^[ \t]*#[ \t]*autopus:covers[ \t]+(.+)$`)

// parseCI reads a workflow step. Runs in a branch, in a function, or whose
// failure is ignored are left out: a reader cannot tell that they happen.
func parseCI(script, dir, root string, env map[string]string) []Run {
	out := &Command{}
	w := &walker{out: out, dir: dir, ci: true, env: map[string]string{}}
	maps.Copy(w.env, env)
	w.env["PWD"], w.env["GITHUB_WORKSPACE"] = dir, root
	w.line(script)
	if out.nested > maxNested {
		out.Runs = nil
	}
	out.Runs = slices.DeleteFunc(out.Runs, func(r Run) bool { return r.uncertain })
	for _, m := range coversNote.FindAllStringSubmatch(script, -1) {
		w.dir = dir
		w.line(m[1])
	}
	return out.Runs
}

// frame is a command interrupted by a $( ... ), or a ( ... ) subshell.
type frame struct {
	words []string
	dir   string
	sub   bool
	// array is the name of the NAME=( ... ) being read.
	array  string
	extend bool
}

func (w *walker) line(text string) {
	if w.depth > maxDepth {
		return
	}
	var words []string
	var stack []frame
	flush := func() {
		if len(words) > 0 {
			w.simple(words)
		}
		words = nil
	}
	tokens := diskgate.Lex(text)
	next := func(i int, op bool, texts ...string) bool {
		return i+1 < len(tokens) && tokens[i+1].Op == op && slices.Contains(texts, tokens[i+1].Text)
	}
	statement := len(w.out.Runs)
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		switch {
		case !t.Op:
			words = append(words, t.Text)
		case t.Text == "$(":
			stack = append(stack, frame{words: words, dir: w.dir, sub: true})
			words = nil
		case t.Text == "(" && len(words) > 0 && arrayStart.MatchString(words[len(words)-1]):
			m := arrayStart.FindStringSubmatch(words[len(words)-1])
			stack = append(stack, frame{dir: w.dir, array: m[1], extend: m[2] != ""})
			words = nil
		case t.Text == ")" && len(stack) > 0 && stack[len(stack)-1].array != "":
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			w.setArray(top.array, words, top.extend)
			words = nil
		case t.Text == "\n" && len(stack) > 0 && stack[len(stack)-1].array != "":
			// An array literal may span lines.
		case t.Text == "(" && len(words) > 0 && next(i, true, ")"):
			// NAME() defines a function.
			words, w.function = nil, true
			i++
		case t.Text == "(":
			flush()
			stack = append(stack, frame{dir: w.dir})
		case t.Text == ")" && len(stack) > 0:
			flush()
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			w.dir = top.dir
			if top.sub {
				words = withSubstitution(top.words)
			}
		default:
			flush()
			switch {
			case t.Text == "||" && next(i, false, "true", ":", "echo"):
				for k := statement; k < len(w.out.Runs); k++ {
					w.out.Runs[k].uncertain = true
				}
			case t.Text != "|":
				statement = len(w.out.Runs)
			}
		}
	}
	flush()
}

// withSubstitution puts the unknown output of a $( ... ) where it stood. A
// quoted substitution is already part of the word before it.
func withSubstitution(words []string) []string {
	if n := len(words); n > 0 {
		last := words[n-1]
		if strings.Contains(last, "$(") || strings.Contains(last, "`") {
			return words
		}
		if strings.HasSuffix(last, "=") {
			words[n-1] = last + unknownWord
			return words
		}
	}
	return append(words, unknownWord)
}

// simple handles one simple command.
func (w *walker) simple(words []string) {
	for len(words) > 0 {
		switch words[0] {
		case "do":
			w.loops++
		case "done":
			w.loops = max(w.loops-1, 0)
			return
		case "then":
			w.conds++
		case "fi", "esac":
			w.conds = max(w.conds-1, 0)
			return
		case "elif":
			w.conds = max(w.conds-1, 0)
		case "case":
			w.conds++
			return
		case "function":
			w.function = true
			if words = words[1:]; len(words) == 0 {
				return
			}
		case "{":
			w.braces, w.function = append(slices.Clone(w.braces), w.function), false
		case "}":
			w.braces = w.braces[:max(len(w.braces)-1, 0)]
		case "else", "if", "while", "until", "!":
		default:
			w.command(words)
			return
		}
		words = words[1:]
	}
}

func (w *walker) command(words []string) {
	if words = w.splice(words); len(words) == 0 {
		return
	}
	if words[0] == "export" || words[0] == "local" || words[0] == "readonly" || words[0] == "declare" {
		for _, word := range words[1:] {
			w.assign(word)
		}
		return
	}
	rest := diskgate.StripPrefixes(words)
	dropped := words[:len(words)-len(rest)]
	// A prefix assignment holds for its command only.
	outer := w.env
	if len(rest) > 0 && len(dropped) > 0 {
		w.env = maps.Clone(w.env)
		defer func() { w.env = outer }()
	}
	for _, word := range dropped {
		w.assign(word)
		if filepath.Base(word) == "xargs" {
			rest = append(rest[:len(rest):len(rest)], unknownWord)
		}
	}
	if len(rest) > 0 {
		w.exec(rest)
	}
}

// nested runs fn one level deeper with its own directory and variables.
func (w *walker) nested(fn func(*walker)) {
	inner := *w
	inner.env = maps.Clone(w.env)
	inner.depth++
	w.out.nested++
	if inner.depth <= maxDepth && w.out.nested <= maxNested {
		fn(&inner)
	}
}

// readScript reads a regular file small enough to be a script.
func readScript(path string) (string, bool) {
	// Checked before opening: opening a FIFO waits for a writer.
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() > maxScriptBytes {
		return "", false
	}
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxScriptBytes))
	return string(data), err == nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
