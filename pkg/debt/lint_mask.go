package debt

import "strings"

// maskSource splits a file's lines into their code and their comments, so
// a pattern in a string never counts as a call and an annotation counts
// only in a comment. Code keeps a string that opens and closes on its line
// (the Python open mode reads it, and inString rejects a match inside it);
// the inside of a string that spans lines (a Go raw string, a template
// literal, a Python triple-quoted string) is blanked, as is every comment.
// lang is writeLang's: "py" uses #, the others the C family's // and /* */.
func maskSource(lang string, lines []string) (code, comments []string) {
	code = make([]string, len(lines))
	comments = make([]string, len(lines))
	var quote string // the open string's delimiter across lines
	block := false   // inside a /* */ comment
	for n, l := range lines {
		var c, k strings.Builder
		for i := 0; i < len(l); {
			switch {
			case block:
				if j := strings.Index(l[i:], "*/"); j >= 0 {
					k.WriteString(l[i : i+j])
					i, block = i+j+2, false
					continue
				}
				k.WriteString(l[i:])
				i = len(l)
			case quote != "":
				j := closing(l[i:], quote)
				if j < 0 {
					i = len(l)
					continue
				}
				i += j + len(quote)
				quote = ""
			case lang == "py" && l[i] == '#', lang != "py" && strings.HasPrefix(l[i:], "//"):
				k.WriteString(l[i:])
				i = len(l)
			case lang != "py" && strings.HasPrefix(l[i:], "/*"):
				block, i = true, i+2
			default:
				q := opener(lang, l[i:])
				if q == "" {
					c.WriteByte(l[i])
					i++
					continue
				}
				j := closing(l[i+len(q):], q)
				if j < 0 && (q == "`" || len(q) == 3 || lang == "rs" && q == `"`) {
					quote = q // spans lines: blank it to its close
					i = len(l)
					continue
				}
				if j < 0 {
					c.WriteString(l[i:]) // an unclosed one-line string: keep as written
					i = len(l)
					continue
				}
				end := i + len(q) + j + len(q)
				c.WriteString(l[i:end]) // a string on one line stays
				i = end
			}
		}
		code[n], comments[n] = c.String(), k.String()
	}
	return code, comments
}

// opener is the string delimiter starting s, or "".
func opener(lang, s string) string {
	switch {
	case lang == "py" && (strings.HasPrefix(s, `"""`) || strings.HasPrefix(s, `'''`)):
		return s[:3]
	case s[0] == '"' || s[0] == '`' || s[0] == '\'' && lang != "rs":
		return s[:1]
	}
	return ""
}

// closing is the index in s of the delimiter q that closes a string,
// skipping escaped characters (not in a Go raw string), or -1.
func closing(s, q string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && q != "`" {
			i++
			continue
		}
		if strings.HasPrefix(s[i:], q) {
			return i
		}
	}
	return -1
}
