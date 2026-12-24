package diskgate

import "strings"

// substitutions returns the commands of the $( ... ) and backquote spans in
// expr, an arithmetic expression, which the shell runs before it computes.
func substitutions(expr string) []string {
	var commands []string
	for i := 0; i < len(expr); i++ {
		switch {
		case strings.HasPrefix(expr[i:], "$("):
			j := substitutionEnd(expr, i+2)
			end := j
			if j > i+2 && expr[j-1] == ')' {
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

// substitutionEnd returns the index just past the `)` that closes the
// $( ... ) whose command starts at i, or the length of text when it is not
// closed. Parentheses in quotes, comments and here-document bodies do not
// count, as in a shell.
func substitutionEnd(text string, i int) int {
	depth := 1
	var pending []heredoc
	for ; i < len(text); i++ {
		switch c := text[i]; {
		case c == '\\':
			i++
		case c == '\'':
			end := strings.IndexByte(text[i+1:], '\'')
			if end < 0 {
				return len(text)
			}
			i += end + 1
		case c == '"':
			var ignored strings.Builder
			i = readDouble(text, i+1, &ignored)
		case c == '#' && i > 0 && strings.IndexByte(" \t\n;(", text[i-1]) >= 0:
			for i+1 < len(text) && text[i+1] != '\n' {
				i++
			}
		case strings.HasPrefix(text[i:], "<<<"):
			i += 2
		case strings.HasPrefix(text[i:], "<<"):
			doc, next := readHeredocWord(text, i+2)
			if doc.delim != "" {
				pending = append(pending, doc)
			}
			i = next - 1
		case c == '\n' && len(pending) > 0:
			_, next := readHeredocs(text, i+1, pending)
			pending, i = nil, next-1
		case c == '(':
			depth++
		case c == ')':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return len(text)
}

// unescapedOutside is unescaped for the text around the $( ... ) spans; what
// is inside one keeps its backslashes, which its own command reads.
func unescapedOutside(text string) string {
	var b strings.Builder
	start := 0
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '\\':
			i++
		case strings.HasPrefix(text[i:], "$("):
			end := substitutionEnd(text, i+2)
			b.WriteString(unescaped(text[start:i]) + text[i:end])
			start, i = end, end-1
		}
	}
	return b.String() + unescaped(text[start:])
}
