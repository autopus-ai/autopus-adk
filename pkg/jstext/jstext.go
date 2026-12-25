// Package jstext tells the code of a JavaScript or TypeScript file from its
// strings, regular expressions and comments, without parsing it.
package jstext

import "strings"

// Kind is what a byte belongs to.
type Kind byte

const (
	Code Kind = iota
	Text      // a string, template or regular expression, delimiters included
	Comment
)

// Scan walks src byte by byte until fn returns false.
func Scan(src string, fn func(i int, c byte, k Kind) bool) {
	last := byte(0) // the last code byte that is not a space
	for i := 0; i < len(src); {
		end, k := i+1, Code
		switch c := src[i]; {
		case c == '"' || c == '\'' || c == '`':
			end, k = closing(src, i+1, c), Text
		case c == '/' && strings.HasPrefix(src[i:], "//"):
			end, k = len(src), Comment
			if j := strings.IndexByte(src[i:], '\n'); j >= 0 {
				end = i + j
			}
		case c == '/' && strings.HasPrefix(src[i:], "/*"):
			end, k = len(src), Comment
			if j := strings.Index(src[i+2:], "*/"); j >= 0 {
				end = i + j + 4
			}
		case c == '/' && (last == 0 || strings.IndexByte("(,=:[!&|?{};>", last) >= 0):
			if j := regexEnd(src, i+1); j > 0 {
				end, k = j, Text
			}
		}
		if k != Comment && !strings.ContainsRune(" \t\r\n", rune(src[i])) {
			last = src[end-1]
		}
		for ; i < end; i++ {
			if !fn(i, src[i], k) {
				return
			}
		}
	}
}

// closing is the index after the quote that ends a string opened before
// from; one that is not a template ends at its line.
func closing(src string, from int, quote byte) int {
	for i := from; i < len(src); i++ {
		switch {
		case src[i] == '\\':
			i++
		case src[i] == quote, src[i] == '\n' && quote != '`':
			return i + 1
		}
	}
	return len(src)
}

func regexEnd(src string, from int) int {
	class := false
	for i := from; i < len(src) && src[i] != '\n'; i++ {
		switch src[i] {
		case '\\':
			i++
		case '[':
			class = true
		case ']':
			class = false
		case '/':
			if !class {
				return i + 1
			}
		}
	}
	return 0
}

// Mask blanks the comments of src, and with text the inside of its strings
// too, keeping every offset and line.
func Mask(src string, text bool) string {
	out := []byte(src)
	inside := false
	Scan(src, func(i int, c byte, k Kind) bool {
		open := k == Text && !inside
		inside = k == Text
		if c != '\n' && (k == Comment || text && k == Text && !open && !strings.ContainsRune("\"'`", rune(c))) {
			out[i] = ' '
		}
		return true
	})
	return string(out)
}
