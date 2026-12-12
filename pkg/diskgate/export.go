package diskgate

// Token is one word or one control operator of a command line, as the gate's
// lexer reads it. Op marks the operators && || ; | & ( ) newline, `$(` and
// the backquote.
type Token struct {
	Text string
	Op   bool
}

// Lex splits line into words and control operators with the lexer the disk
// gate classifies by, for other text-only guards (see lex for what it reads).
func Lex(line string) []Token {
	tokens := lex(line)
	out := make([]Token, len(tokens))
	for i, t := range tokens {
		out[i] = Token{Text: t.text, Op: t.op}
	}
	return out
}

// StripPrefixes drops what runs before the command proper: `!`, NAME=value
// assignments, and wrappers such as env, sudo, nohup, time, command, timeout
// and xargs with their options. It returns a suffix of words, so the caller
// can tell which wrappers it dropped.
func StripPrefixes(words []string) []string { return stripPrefixes(words) }

// ShellScript returns the script of `sh -c script`, the -c possibly in a
// cluster of short options such as -lc.
func ShellScript(args []string) (string, bool) { return shellScript(args) }

// StdinShell reports whether words run a shell (sh, bash, zsh, dash) that
// reads its script from stdin.
func StdinShell(words []string) bool { return stdinShell(words) }

// Substitutions returns the commands of the $( ... ) and backquote spans in
// text, such as a double-quoted word the lexer kept whole.
func Substitutions(text string) []string { return substitutions(text) }
