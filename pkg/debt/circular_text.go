package debt

import (
	"regexp"
	"strings"
)

// circText is a source file with comments and string contents blanked, so
// braces, parentheses and words inside them never count, and with the
// offset where each line starts.
type circText struct {
	s     string
	lines []int
}

// newCircText masks a C-family file: maskSource blanks comments and
// multi-line strings; one-line strings are blanked here. lang is "rs" or
// "ts". Rust has its own scanner for nested comments and raw strings.
func newCircText(lines []string, lang string) circText {
	if lang == "rs" {
		return rustMasked(lines)
	}
	code, _ := maskSource(lang, lines)
	quotes := "\"'`"
	var b strings.Builder
	t := circText{lines: make([]int, len(code))}
	for i, l := range code {
		t.lines[i] = b.Len()
		b.WriteString(blankStrings(l, quotes))
		b.WriteByte('\n')
	}
	t.s = b.String()
	return t
}

func blankStrings(l, quotes string) string {
	out := []byte(l)
	var open byte
	for i := 0; i < len(out); i++ {
		c := out[i]
		switch {
		case open != 0 && c == '\\':
			out[i] = ' '
			if i+1 < len(out) {
				i++
				out[i] = ' '
			}
		case open != 0 && c == open:
			open = 0
		case open != 0:
			out[i] = ' '
		case strings.IndexByte(quotes, c) >= 0:
			open = c
		}
	}
	return string(out)
}

// line is the 1-based line of an offset.
func (t circText) line(off int) int {
	lo, hi := 0, len(t.lines)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if t.lines[mid] <= off {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo + 1
}

// match returns the offset just past the bracket closing the one at open,
// or -1.
func (t circText) match(open int) int {
	depth := 0
	for i := open; i < len(t.s); i++ {
		switch t.s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

// next returns the offset of the first byte of want at bracket depth 0 from
// i on, stopping (-1) at a closing bracket of the enclosing level.
func (t circText) next(i int, want string) int {
	depth := 0
	for ; i < len(t.s); i++ {
		c := t.s[i]
		if depth == 0 && strings.IndexByte(want, c) >= 0 {
			return i
		}
		switch c {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				return -1
			}
			depth--
		}
	}
	return -1
}

// circTok is one identifier of a span.
type circTok struct {
	name   string
	off    int
	call   bool // followed by (
	member bool // after . (a field or method)
	path   bool // followed by :: (a module or type prefix)
}

var countSuffix = regexp.MustCompile(`^\s*\.\s*(?:len\(\)|length\b|size\b|count\(\))`)

func isIdentByte(c byte, first bool) bool {
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || !first && c >= '0' && c <= '9'
}

// tokens are the identifiers of s[from:to].
func (t circText) tokens(from, to int) []circTok {
	var out []circTok
	s := t.s
	for i := from; i < to; {
		if !isIdentByte(s[i], true) || i > 0 && isIdentByte(s[i-1], false) {
			i++
			continue
		}
		j := i
		for j < to && isIdentByte(s[j], false) {
			j++
		}
		k := j
		for k < to && (s[k] == ' ' || s[k] == '\t' || s[k] == '\n') {
			k++
		}
		p := i - 1
		for p >= from && (s[p] == ' ' || s[p] == '\t' || s[p] == '\n') {
			p--
		}
		if countSuffix.MatchString(s[k:min(to, k+12)]) {
			i = j // a count taken from the source (CODES.len(), CODES.length) is free to change
			continue
		}
		out = append(out, circTok{name: s[i:j], off: i, call: k < to && s[k] == '(',
			member: p >= from && s[p] == '.' && (p == 0 || s[p-1] != '.'), path: strings.HasPrefix(s[k:min(k+2, len(s))], "::")})
		i = j
	}
	return out
}

// spanNames are the plain names a span uses (no fields, methods or path
// prefixes, no keywords) and the names it calls.
func (t circText) spanNames(from, to int, keywords map[string]bool) (idents, calls []string) {
	for _, tok := range t.tokens(from, to) {
		if tok.member || tok.path || keywords[tok.name] {
			continue
		}
		idents = append(idents, tok.name)
		if tok.call {
			calls = append(calls, tok.name)
		}
	}
	return idents, calls
}
