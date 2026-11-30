package adapter

import (
	"os"
	"regexp"
	"strings"
)

// MarkerBegin and MarkerEnd delimit the Autopus-owned section of a root
// document (CLAUDE.md, AGENTS.md, GEMINI.md).
const (
	MarkerBegin = "<!-- AUTOPUS:BEGIN -->"
	MarkerEnd   = "<!-- AUTOPUS:END -->"
)

// MarkerSectionRe matches one marked section, markers included.
var MarkerSectionRe = regexp.MustCompile(`(?s)` + regexp.QuoteMeta(MarkerBegin) + `.*?` + regexp.QuoteMeta(MarkerEnd))

// MergeMarkerSection wraps body in the markers and places it in the document
// at path: replace swaps it for an existing marked section, otherwise it is
// appended after the user's content, or becomes the whole document when the
// file is missing or empty.
func MergeMarkerSection(path, body string, replace func(content, newSection string) string) string {
	var existing string
	if data, err := os.ReadFile(path); err == nil {
		existing = string(data)
	}
	newSection := MarkerBegin + "\n" + body + "\n" + MarkerEnd
	if strings.Contains(existing, MarkerBegin) && strings.Contains(existing, MarkerEnd) {
		return replace(existing, newSection)
	}
	if existing == "" {
		return newSection + "\n"
	}
	return existing + "\n\n" + newSection + "\n"
}
