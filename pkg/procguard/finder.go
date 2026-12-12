package procguard

import (
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/diskgate"
)

// maxDepth bounds how many nested `sh -c` scripts, eval strings and quoted
// substitutions are read.
const maxDepth = 4

// finders look processes up by name, pattern, port or file: a pid they
// print may belong to another session.
var finders = []string{"pgrep", "pidof", "ps", "lsof", "fuser"}

// assignRe matches a NAME=value or NAME+=value word.
var assignRe = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\+?=(.*)$`)

// nameRe matches a shell variable name.
var nameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// findIn returns the finder that some command of cmds runs, nested
// substitutions and `sh -c` scripts included, or "".
func findIn(cmds []command, depth int) string {
	for _, c := range cmds {
		if f := findInCommand(c, depth); f != "" {
			return f
		}
	}
	return ""
}

// findInCommand returns the finder that c runs, itself or in a word.
func findInCommand(c command, depth int) string {
	for _, w := range c.words {
		if f := findInWord(w, depth); f != "" {
			return f
		}
	}
	rest, _ := strip(c.words)
	if len(rest) == 0 {
		return ""
	}
	if n := name(rest[0]); slices.Contains(finders, n) {
		return n
	} else if diskgate.IsShell(n) || n == "eval" {
		if script, ok := scriptOf(n, rest[1:]); ok && depth < maxDepth {
			return findIn(parseLine(script), depth+1)
		}
	}
	return ""
}

// findInWord returns the finder run by the substitution w stands for. The
// lexer lists a substitution in a double-quoted word, or in an unquoted
// here-document body, as a word of its own right after it, so a quoted
// word's text needs no second look (and single-quoted text runs nothing).
func findInWord(w word, depth int) string {
	if w.sub {
		return findIn(w.subs, depth)
	}
	return ""
}

// refRe matches each parameter expansion in a word: $name, ${name...}.
var refRe = regexp.MustCompile(`\$\{?([A-Za-z_][A-Za-z0-9_]*)`)

// origin returns the finder whose output words carry: one a substitution in
// them runs, or one a variable they expand was set from.
func origin(words []word, tainted map[string]string, depth int) string {
	if f := findInCommand(command{words: words}, depth); f != "" {
		return f
	}
	for _, w := range words {
		if w.sub {
			for _, c := range w.subs {
				if f := origin(c.words, tainted, depth); f != "" {
					return f
				}
			}
			continue
		}
		for _, m := range refRe.FindAllStringSubmatch(w.text, -1) {
			if f, ok := tainted[m[1]]; ok {
				return f
			}
		}
	}
	return ""
}

// scriptOf returns the script a shell runs with -c, or the string eval runs.
func scriptOf(n string, args []word) (string, bool) {
	if n == "eval" {
		return strings.Join(texts(args), " "), len(args) > 0
	}
	return diskgate.ShellScript(texts(args))
}

// taint records the variables cmds set from a finder's output, mapped to
// that finder: NAME=$(pgrep x), NAME=( $(pgrep x) ), `for NAME in
// $(pgrep x)`, and read, mapfile or readarray fed by a finder through a
// pipe, a process substitution or a here-string, and the same from a
// variable already recorded (pids=$(pgrep x); for p in $pids). It reads
// every level of cmds, so a name set in a subshell counts too: the guard
// errs toward denying.
func taint(cmds []command, into map[string]string, depth int) {
	for range maxDepth * 2 {
		before := len(into)
		taintPass(cmds, into, depth)
		if len(into) == before {
			return
		}
	}
}

func taintPass(cmds []command, into map[string]string, depth int) {
	loop := ""
	for _, c := range cmds {
		if len(c.words) > 0 && !c.words[0].sub && c.words[0].text == "done" {
			if f := origin(c.words[1:], into, depth); f != "" {
				// `done < <(pgrep x)` feeds the loop's read.
				loop = f
			}
		}
	}
	for k, c := range cmds {
		for j, w := range c.words {
			if w.sub {
				taintPass(w.subs, into, depth)
				continue
			}
			m := assignRe.FindStringSubmatch(w.text)
			if m == nil {
				continue
			}
			value := []word{{text: m[2]}}
			if j+1 < len(c.words) && c.words[j+1].sub {
				value = append(value, c.words[j+1])
			}
			if f := origin(value, into, depth); f != "" {
				into[m[1]] = f
			}
		}
		rest, _ := strip(c.words)
		if len(rest) == 0 {
			continue
		}
		switch name(rest[0]) {
		case "for":
			if len(rest) > 1 {
				if f := origin(rest[2:], into, depth); f != "" {
					into[rest[1].text] = f
				}
			}
		case "read", "mapfile", "readarray":
			f := origin(rest[1:], into, depth)
			if f == "" {
				f = pipedOrigin(cmds, k, into, depth)
			}
			if f == "" {
				f = loop
			}
			if f == "" {
				continue
			}
			for _, w := range rest[1:] {
				if !w.sub && nameRe.MatchString(w.text) {
					into[w.text] = f
				}
			}
		}
	}
}

// pipedOrigin returns the finder whose output an earlier stage of the
// pipeline that cmds[k] ends carries, or "".
func pipedOrigin(cmds []command, k int, tainted map[string]string, depth int) string {
	for ; k > 0 && cmds[k].afterPipe; k-- {
		if f := origin(cmds[k-1].words, tainted, depth); f != "" {
			return f
		}
	}
	return ""
}
