package debt

import (
	"path"
	"regexp"
	"strings"
)

var (
	churnSpace = regexp.MustCompile(`\s+`)
	// churnLiteral finds the literals of a code text in order, for the
	// "last" part of an item's text.
	churnLiteral = regexp.MustCompile("\"(?:[^\"\\\\]|\\\\.)*\"|'(?:[^'\\\\]|\\\\.)*'|`[^`]*`|\\b\\d[\\w.]*")
)

// churnLang is what the scanner needs to know of a file's language.
type churnLang struct {
	hash     bool // # starts a comment (Python)
	rawQuote bool // a backquoted string has no escapes (Go)
}

func churnLangOf(file string) churnLang {
	switch strings.ToLower(path.Ext(file)) {
	case ".py":
		return churnLang{hash: true}
	case ".go":
		return churnLang{rawQuote: true}
	}
	return churnLang{}
}

// churnShape reads a line into its code (white space collapsed, a trailing
// comment cut off) and its shape: the code with each string literal as S
// and each number as N. A template or f-string keeps its interpolated
// expressions in the shape, as they are code. A blank or comment-only line
// has no code.
func churnShape(line string, lang churnLang) (code, shape string) {
	s := churnSpace.ReplaceAllString(strings.TrimSpace(line), " ")
	if s == "*" || strings.HasPrefix(s, "* ") || strings.HasPrefix(s, "*/") {
		return "", "" // a block comment's continuation; `*p = 3` is code
	}
	var c, m strings.Builder
	for i := 0; i < len(s); {
		ch := s[i]
		switch {
		case lang.hash && ch == '#', !lang.hash && strings.HasPrefix(s[i:], "//"):
			i = len(s)
		case !lang.hash && strings.HasPrefix(s[i:], "/*"):
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				i = len(s)
			} else {
				i += end + 4
			}
		case ch == '"' || ch == '\'' || ch == '`':
			end := churnStringEnd(s, i, ch == '`' && lang.rawQuote)
			lit := s[i:end]
			c.WriteString(lit)
			switch {
			case ch == '`' && !lang.rawQuote:
				m.WriteString("S" + churnInterp(lit, "${") + "S")
			case lang.hash && churnFPrefix(s, i):
				m.WriteString("S" + churnInterp(lit, "{") + "S")
			default:
				m.WriteString("S")
			}
			i = end
		case ch >= '0' && ch <= '9' && (i == 0 || !churnIdent(s[i-1])):
			end := churnNumberEnd(s, i)
			c.WriteString(s[i:end])
			m.WriteByte('N')
			i = end
		default:
			c.WriteByte(ch)
			m.WriteByte(ch)
			i++
		}
	}
	return strings.TrimSpace(c.String()), strings.TrimSpace(m.String())
}

func churnIdent(b byte) bool {
	return b == '_' || b == '$' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// churnStringEnd is the index after the string literal opening at i (the
// line's end when it does not close on this line).
func churnStringEnd(s string, i int, raw bool) int {
	q := s[i]
	for j := i + 1; j < len(s); j++ {
		switch {
		case s[j] == '\\' && !raw:
			j++
		case s[j] == q:
			return j + 1
		}
	}
	return len(s)
}

// churnNumberEnd is the index after the number starting at i: digits,
// letters and underscores (0x1F, 1_000, 10ms), a fraction (1.5) and an
// exponent sign (1e-3).
func churnNumberEnd(s string, i int) int {
	hex := strings.HasPrefix(s[i:], "0x") || strings.HasPrefix(s[i:], "0X")
	j := i
	for j < len(s) {
		b := s[j]
		switch {
		case churnIdent(b) && b != '$':
		case b == '.' && j+1 < len(s) && s[j+1] >= '0' && s[j+1] <= '9':
		case (b == '+' || b == '-') && !hex && (s[j-1] == 'e' || s[j-1] == 'E') && j+1 < len(s) && s[j+1] >= '0' && s[j+1] <= '9':
		default:
			return j
		}
		j++
	}
	return j
}

// churnFPrefix reports a Python f-string: the quote at i follows a prefix
// of at most two of r, b, f, u holding an f.
func churnFPrefix(s string, i int) bool {
	j := i
	for j > 0 && i-j < 2 && strings.ContainsRune("rRbBfFuU", rune(s[j-1])) {
		j--
	}
	if j > 0 && churnIdent(s[j-1]) {
		return false
	}
	return strings.ContainsAny(s[j:i], "fF")
}

// churnInterp are a literal's interpolated expressions (open is "${" or
// "{"; "{{" is an escaped brace), joined in order.
func churnInterp(lit, open string) string {
	var out []string
	for i := 0; i < len(lit); {
		k := strings.Index(lit[i:], open)
		if k < 0 {
			break
		}
		k += i
		if open == "{" && strings.HasPrefix(lit[k:], "{{") {
			i = k + 2
			continue
		}
		end := strings.IndexByte(lit[k:], '}')
		if end < 0 {
			break
		}
		out = append(out, lit[k:k+end+1])
		i = k + end + 1
	}
	return strings.Join(out, "S")
}

// churnChange names the first literal that differs between two lines of
// the same shape as "old → new", a long pair cut to the part that differs.
func churnChange(old, new string) string {
	a, b := churnLiteral.FindAllString(old, -1), churnLiteral.FindAllString(new, -1)
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			x, y := churnDiffer([]rune(a[i]), []rune(b[i]))
			return x + " → " + y
		}
	}
	x, y := churnDiffer([]rune(old), []rune(new))
	return x + " → " + y
}

// churnDiffer cuts two long strings to what differs, with a few runes of
// the common text around it on each side.
func churnDiffer(a, b []rune) (string, string) {
	const keep, limit = 12, 40
	if len(a) <= limit && len(b) <= limit {
		return string(a), string(b)
	}
	p := 0
	for p < len(a) && p < len(b) && a[p] == b[p] {
		p++
	}
	s := 0
	for s < len(a)-p && s < len(b)-p && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	cut := func(r []rune) string {
		from, to := max(0, p-keep), min(len(r), len(r)-s+keep)
		out := string(r[from:to])
		if rs := []rune(out); len(rs) > limit {
			out = string(rs[:limit-3]) + "..."
		} else if to < len(r) {
			out += "..."
		}
		if from > 0 {
			out = "..." + out
		}
		return out
	}
	return cut(a), cut(b)
}
