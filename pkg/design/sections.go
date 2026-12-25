package design

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// maxPrincipleLines bounds the principles, which the line limit does not
// cut: a file that calls everything a principle must not flood a prompt.
const maxPrincipleLines = 200

var (
	atxHeading = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*#*[ \t]*$`)
	codeFence  = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	setextLine = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
	// notParagraph starts a block whose text a line of dashes does not turn
	// into a heading: a list item, a quote, indented code.
	notParagraph = regexp.MustCompile(`^(?: {0,3}(?:[-*+]|\d+[.)])(?:[ \t]|$)| {0,3}>|\t| {4})`)
	principle    = regexp.MustCompile(`(?i)\bprinciples?\b|원칙`)
)

type markdownSection struct {
	heading   string
	level     int // 0 is the text before the first heading
	lines     []string
	head      int // how many of lines are the heading
	principle bool
}

// splitMarkdownSections splits content at its headings, without blank lines.
// A # line in a code block is not a heading.
func splitMarkdownSections(content string) []markdownSection {
	var sections []markdownSection
	current := markdownSection{}
	fence := ""
	para := -1 // where the open paragraph starts in current.lines; -2 in another block
	flush := func() {
		if len(current.lines) > 0 {
			sections = append(sections, current)
		}
	}
	for _, line := range strings.Split(content, "\n") {
		fenced := fence != ""
		fence = nextFence(fence, line)
		if fenced || fence != "" {
			para = -1
			if strings.TrimSpace(line) != "" {
				current.lines = append(current.lines, line)
			}
			continue
		}
		if m := atxHeading.FindStringSubmatch(line); m != nil {
			flush()
			current = markdownSection{heading: strings.TrimSpace(m[2]), level: len(m[1]), lines: []string{line}, head: 1}
			para = -1
			continue
		}
		if m := setextLine.FindStringSubmatch(line); m != nil && para >= 0 {
			title := slices.Clone(current.lines[para:])
			current.lines = current.lines[:para]
			flush()
			current = markdownSection{level: 2, lines: append(title, line), head: len(title) + 1}
			for _, l := range title {
				current.heading = strings.TrimSpace(current.heading + " " + strings.TrimSpace(l))
			}
			if m[1][0] == '=' {
				current.level = 1
			}
			para = -1
			continue
		}
		if strings.TrimSpace(line) == "" {
			para = -1
			continue
		}
		if para == -1 {
			if para = len(current.lines); notParagraph.MatchString(line) {
				para = -2
			}
		} else if para >= 0 && notParagraph.MatchString(line) && line[0] != '\t' && !strings.HasPrefix(line, "    ") {
			para = -2 // a list or a quote may interrupt a paragraph
		}
		current.lines = append(current.lines, line)
	}
	flush()
	markPrinciples(sections)
	return sections
}

// nextFence is the code fence open after line, given the one open before it.
func nextFence(open, line string) string {
	m := codeFence.FindStringSubmatch(line)
	switch {
	case m == nil:
		return open
	case open == "":
		return m[1]
	case strings.HasPrefix(m[1], open) && strings.Trim(line, " \t"+open[:1]) == "":
		return ""
	}
	return open
}

// markPrinciples marks each section named a principle, with the sections
// under it. The document's title says what the document is: it does not make
// all of it a principle.
func markPrinciples(sections []markdownSection) {
	titles := 0
	for _, s := range sections {
		if s.level == 1 {
			titles++
		}
	}
	under := 0 // the level of the principle heading in force
	for i := range sections {
		s := &sections[i]
		if s.level == 0 {
			continue
		}
		if under > 0 && s.level > under {
			s.principle = true
			continue
		}
		under = 0
		if s.principle = principle.MatchString(s.heading); s.principle && (s.level > 1 || titles > 1) {
			under = s.level
		}
	}
}

// summary is what a line limit left of one document.
type summary struct {
	principles []string
	rest       []string
	omitted    []string // the sections cut or left out
}

func (s summary) text() string {
	return strings.TrimSpace(strings.Join(slices.Concat(s.principles, s.rest), "\n"))
}

func (s summary) size() int { return len(s.principles) + len(s.rest) }

// summarize keeps the principles of content whole, then fills maxLines with
// its priority sections and the others, and names what did not fit. Without
// keep its principles are priority sections like the others.
func summarize(content string, maxLines int, keep bool) summary {
	var out summary
	sections := splitMarkdownSections(stripFrontmatter(content))
	for _, sec := range sections {
		if keep && sec.principle {
			out.principles = out.take(out.principles, sec, maxPrincipleLines)
		}
	}
	left := maxLines - len(out.principles)
	for _, priority := range []bool{true, false} {
		for _, sec := range sections {
			if !(keep && sec.principle) && (sec.principle || isPrioritySection(sec.heading)) == priority {
				out.rest = out.take(out.rest, sec, left)
			}
		}
	}
	return out
}

// take adds what fits of sec to dst within limit lines and records what does
// not. A heading alone says nothing, so it is not added without its text.
func (s *summary) take(dst []string, sec markdownSection, limit int) []string {
	left := limit - len(dst)
	if len(sec.lines) <= left {
		return append(dst, sec.lines...)
	}
	name := sec.heading
	if name == "" {
		name = "(text before the first heading)"
	} else if len(sec.lines) == sec.head {
		return dst // a heading with nothing under it
	}
	if r := []rune(name); len(r) > 80 {
		name = string(r[:80]) + "…"
	}
	if left <= sec.head {
		s.omitted = append(s.omitted, name)
		return dst
	}
	kept, open := sec.lines[:left], ""
	for _, l := range kept {
		open = nextFence(open, l)
	}
	s.omitted = append(s.omitted, fmt.Sprintf("%s (first %d of %d lines shown)", name, left, len(sec.lines)))
	dst = append(dst, kept...)
	if open != "" {
		dst[len(dst)-1] = open // close the cut code block
	}
	return dst
}

func isPrioritySection(heading string) bool {
	lower := strings.ToLower(heading)
	for _, hint := range prioritySectionHints {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}
