package diskgate

import "strings"

// substitutions returns the commands of the $( ... ) and backquote spans in
// expr, an arithmetic expression, which the shell runs before it computes.
func substitutions(expr string) []string {
	var commands []string
	for i := 0; i < len(expr); i++ {
		switch {
		case strings.HasPrefix(expr[i:], "$("):
			depth, j := 1, i+2
			for ; j < len(expr) && depth > 0; j++ {
				switch expr[j] {
				case '(':
					depth++
				case ')':
					depth--
				}
			}
			end := j
			if depth == 0 {
				end = j - 1
			}
			commands = append(commands, expr[i+2:end])
			i = j - 1
		case expr[i] == '`':
			end := strings.IndexByte(expr[i+1:], '`')
			if end < 0 {
				return append(commands, expr[i+1:])
			}
			commands = append(commands, expr[i+1:i+1+end])
			i += end + 1
		}
	}
	return commands
}

// substitutionTokens lexes each command as a $( ... ) span of its own.
func substitutionTokens(commands []string) []token {
	var out []token
	for _, command := range commands {
		out = append(out, token{text: "$(", op: true})
		out = append(out, lex(command)...)
		out = append(out, token{text: ")", op: true})
	}
	return out
}

// unescaped blanks each backslash and the character it escapes, so an
// escaped \$( or \` in a double-quoted span or a here-document body is not
// read as a substitution.
func unescaped(text string) string {
	if !strings.Contains(text, "\\") {
		return text
	}
	b := []byte(text)
	for i := 0; i+1 < len(b); i++ {
		if b[i] == '\\' {
			b[i], b[i+1] = '_', '_'
			i++
		}
	}
	return string(b)
}
