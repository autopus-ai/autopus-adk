package debt

import (
	"regexp"
	"strings"
)

// A lifetime such as 'static has no closing apostrophe. Only blank complete
// character literals, including byte characters and escaped quotes.
var rustCharacter = regexp.MustCompile(`^'(?:[^'\\\n]|\\(?:x[0-9a-fA-F]{2}|u\{[0-9a-fA-F_]{1,8}\}|.))'`)

// rustMasked keeps byte offsets so #[path] can recover its value from the
// original text. Comment delimiters inside raw strings have no effect.
func rustMasked(lines []string) circText {
	t := circText{lines: make([]int, len(lines))}
	s := strings.Join(lines, "\n") + "\n"
	for i := 1; i < len(lines); i++ {
		t.lines[i] = t.lines[i-1] + len(lines[i-1]) + 1
	}
	b := []byte(s)
	for i := 0; i < len(s); {
		start := i
		switch {
		case strings.HasPrefix(s[i:], "//"):
			i += strings.IndexByte(s[i:], '\n')
		case strings.HasPrefix(s[i:], "/*"):
			i += 2
			for depth := 1; i < len(s) && depth > 0; {
				switch {
				case strings.HasPrefix(s[i:], "/*"):
					depth++
					i += 2
				case strings.HasPrefix(s[i:], "*/"):
					depth--
					i += 2
				default:
					i++
				}
			}
		case s[i] == 'r' && i+1 < len(s) && s[i+1] == '#':
			j := i + 1
			for j < len(s) && s[j] == '#' {
				j++
			}
			if j == len(s) || s[j] != '"' {
				i++
				continue
			}
			close := "\"" + s[i+1:j]
			n := strings.Index(s[j+1:], close)
			if n < 0 {
				i = len(s)
			} else {
				i = j + 1 + n + len(close)
			}
		case s[i] == '"':
			i++
			for i < len(s) {
				ch := s[i]
				i++
				if ch == '"' {
					break
				}
				if ch == '\\' && i < len(s) {
					i++
				}
			}
		case s[i] == '\'':
			literal := rustCharacter.FindString(s[i:])
			if literal == "" {
				i++
				continue
			}
			i += len(literal)
		default:
			i++
			continue
		}
		for j := start; j < i; j++ {
			if b[j] != '\n' {
				b[j] = ' '
			}
		}
	}
	t.s = string(b)
	return t
}
