// Package procguard classifies a shell command line that ends processes it
// did not start: pkill and killall, kill of a pid looked up by name or
// pattern (pgrep, pidof, ps, lsof, fuser), kill of a process group, and
// kill fed by xargs, find -exec or parallel. On a machine several agent
// sessions share, these reach other sessions' processes. It reads the text
// only, with the disk gate's lexer: nothing is run or resolved.
package procguard

import (
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/diskgate"
)

// word is one word of a simple command. A command substitution, backquotes,
// a process substitution or an array assignment's ( ... ) that stands
// unquoted in the line is a word of its own with sub set and the commands
// it runs in subs.
type word struct {
	text string
	sub  bool
	subs []command
}

// command is one simple command. afterPipe marks a command fed by the `|`
// before it.
type command struct {
	words     []word
	afterPipe bool
}

// parseLine lexes line and groups its tokens into commands.
func parseLine(line string) []command {
	cmds, _ := parse(diskgate.Lex(line), 0, "")
	return cmds
}

// parse groups tokens from i into commands until closer (")" or "`") or the
// end, and returns the index of the closer. A plain subshell's commands are
// listed with the surrounding ones; the shell runs them all the same.
func parse(tokens []diskgate.Token, i int, closer string) ([]command, int) {
	var cmds []command
	var cur command
	flush := func(pipe bool) {
		if len(cur.words) > 0 {
			cmds = append(cmds, cur)
		}
		cur = command{afterPipe: pipe}
	}
	for ; i < len(tokens); i++ {
		t := tokens[i]
		if !t.Op {
			cur.words = append(cur.words, word{text: t.Text})
			continue
		}
		switch t.Text {
		case "$(":
			inner, next := parse(tokens, i+1, ")")
			cur.words = append(cur.words, word{sub: true, subs: inner})
			i = next
		case "`":
			if closer == "`" {
				flush(false)
				return cmds, i
			}
			inner, next := parse(tokens, i+1, "`")
			cur.words = append(cur.words, word{sub: true, subs: inner})
			i = next
		case "(":
			inner, next := parse(tokens, i+1, ")")
			if n := len(cur.words); n > 0 && opensValue(cur.words[n-1].text) {
				cur.words = append(cur.words, word{sub: true, subs: inner})
			} else {
				pipe := cur.afterPipe
				flush(false)
				if len(inner) > 0 {
					inner[0].afterPipe = inner[0].afterPipe || pipe
				}
				cmds = append(cmds, inner...)
			}
			i = next
		case ")":
			if closer == ")" {
				flush(false)
				return cmds, i
			}
			// A case pattern's `)` ends the pattern; its command follows.
			flush(false)
		case "|":
			flush(true)
		default:
			flush(false)
		}
	}
	flush(false)
	return cmds, i
}

// opensValue reports whether a ( after the word text is a value: `name=(`
// assigns an array, and `<(` or `>(` is a process substitution (the lexer
// leaves the < or > as a word of its own).
func opensValue(text string) bool {
	return strings.HasSuffix(text, "=") || text == "<" || text == ">"
}

// reserved are the words that start a compound command or a clause, which
// stand before the command proper.
var reserved = map[string]bool{"if": true, "then": true, "elif": true, "else": true, "do": true,
	"while": true, "until": true, "!": true, "{": true, "}": true, "builtin": true}

// strip drops reserved words and the wrappers diskgate.StripPrefixes drops,
// and reports the wrapper that feeds the command its operands, "xargs", if
// one was dropped.
func strip(words []word) ([]word, string) {
	feeder := ""
	for {
		before := len(words)
		for len(words) > 0 && !words[0].sub && reserved[words[0].text] {
			words = words[1:]
		}
		if len(words) > 1 && !words[0].sub && words[0].text == "function" {
			words = words[2:] // function NAME { ... }: the body follows
		}
		texts := make([]string, len(words))
		for k, w := range words {
			texts[k] = w.text
		}
		rest := diskgate.StripPrefixes(texts)
		dropped := len(words) - len(rest)
		for _, w := range words[:dropped] {
			if filepath.Base(w.text) == "xargs" {
				feeder = "xargs"
			}
		}
		words = words[dropped:]
		if len(words) == before {
			return words, feeder
		}
	}
}

// name returns the base name of the command word, "" for a substitution.
func name(w word) string {
	if w.sub {
		return ""
	}
	return filepath.Base(w.text)
}

// texts returns the literal text of words.
func texts(words []word) []string {
	out := make([]string, len(words))
	for k, w := range words {
		out[k] = w.text
	}
	return out
}
