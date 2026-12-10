package debt

import (
	"regexp"
	"strings"
)

var (
	// churnString is a string or character literal: double-quoted, single-
	// quoted or backquoted, with backslash escapes in the quoted forms.
	churnString = regexp.MustCompile("\"(?:[^\"\\\\]|\\\\.)*\"|'(?:[^'\\\\]|\\\\.)*'|`[^`]*`")
	// churnNumber is a decimal number standing on its own (not the digits
	// of an identifier such as v2 or x1).
	churnNumber = regexp.MustCompile(`\b\d+(?:\.\d+)?\b`)
	churnSpace  = regexp.MustCompile(`\s+`)
	// churnLiteral finds the literals of a line in order, for the "last"
	// part of an item's text.
	churnLiteral = regexp.MustCompile(churnString.String() + `|` + churnNumber.String())
)

// churnNorm trims a line and collapses its runs of white space, so a
// formatter realigning a line is not an edit of its own.
func churnNorm(line string) string { return churnSpace.ReplaceAllString(strings.TrimSpace(line), " ") }

// churnMask is a normalized line with its string literals replaced by S
// and its numbers by N: the line's shape, which a literal-only edit keeps.
func churnMask(norm string) string {
	return churnNumber.ReplaceAllString(churnString.ReplaceAllString(norm, "S"), "N")
}

// churnSkip are lines whose literals pin nothing: blank lines and comments
// (a number in a comment is prose).
func churnSkip(norm string) bool {
	for _, p := range []string{"//", "#", "/*", "*", "--"} {
		if strings.HasPrefix(norm, p) {
			return true
		}
	}
	return norm == ""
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
