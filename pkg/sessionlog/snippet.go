package sessionlog

import "strings"

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// snippet returns up to width runes on each side of the first term found in
// text, on one line.
func snippet(text string, terms []string, width int) string {
	flat := strings.Join(strings.Fields(text), " ")
	runes := []rune(flat)
	lower := []rune(strings.ToLower(flat))
	at := 0
	for _, t := range terms {
		if i := runeIndex(lower, []rune(strings.ToLower(t))); i >= 0 {
			at = i
			break
		}
	}
	start, end := max(at-width, 0), min(at+width, len(runes))
	out := string(runes[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(runes) {
		out += "…"
	}
	return out
}

func runeIndex(hay, needle []rune) int {
	if len(needle) == 0 {
		return -1
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		if string(hay[i:i+len(needle)]) == string(needle) {
			return i
		}
	}
	return -1
}
