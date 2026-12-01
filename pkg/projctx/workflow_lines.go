package projctx

import (
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type numberedLine struct {
	line int
	text string
}

// shellLines splits shell text into logical lines, joining backslash
// continuations and dropping comments; each keeps the number of its first
// physical line, counted from first.
func shellLines(text string, first int) []numberedLine {
	var out []numberedLine
	var cur strings.Builder
	start := first
	for i, raw := range strings.Split(text, "\n") {
		if cur.Len() == 0 {
			start = first + i
		}
		line := strings.TrimSpace(stripComment(raw))
		if cont, ok := strings.CutSuffix(line, "\\"); ok {
			cur.WriteString(cont + " ")
			continue
		}
		cur.WriteString(line)
		if t := strings.TrimSpace(cur.String()); t != "" {
			out = append(out, numberedLine{start, t})
		}
		cur.Reset()
	}
	if t := strings.TrimSpace(cur.String()); t != "" {
		out = append(out, numberedLine{start, t})
	}
	return out
}

// stripComment drops a shell comment: a # outside quotes at the start of
// the line or after a blank.
func stripComment(line string) string {
	var quote rune
	prev := ' '
	for i, c := range line {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#' && (prev == ' ' || prev == '\t'):
			return line[:i]
		}
		prev = c
	}
	return line
}

// runLines are the logical lines of a run: value, each with the physical
// line it starts on. A block scalar (| or >) is matched back to the source
// lines, since folding and blank lines move text off its index.
func (w *wfCtx) runLines(run *yaml.Node) []numberedLine {
	if run.Style&(yaml.LiteralStyle|yaml.FoldedStyle) == 0 {
		lines := shellLines(run.Value, run.Line)
		for i := range lines {
			lines[i].line = run.Line
		}
		return lines
	}
	lines := shellLines(run.Value, run.Line+1)
	cursor := run.Line // index of the line after the indicator
	for i, l := range lines {
		head := l.text[:min(len(l.text), 16)]
		for j := cursor; j < len(w.src); j++ {
			if strings.HasPrefix(strings.TrimSpace(stripComment(w.src[j])), head) {
				lines[i].line, cursor = j+1, j+1
				break
			}
		}
	}
	return lines
}

var matrixRef = regexp.MustCompile(`\$\{\{\s*matrix\.([A-Za-z0-9_-]+)\s*\}\}`)

// maxMatrix bounds the variants one line expands to.
const maxMatrix = 16

// expandMatrix substitutes the job's matrix values into a line that names
// them, one variant per combination; a line without a reference, or one
// naming a key the matrix does not list as plain values, stays as it is.
func (w *wfCtx) expandMatrix(text string) []string {
	refs := matrixRef.FindAllStringSubmatch(text, -1)
	if len(refs) == 0 || w.matrix == nil {
		return []string{text}
	}
	keys := map[string]bool{}
	for _, r := range refs {
		if len(w.matrix[r[1]]) == 0 {
			return []string{text}
		}
		keys[r[1]] = true
	}
	names := make([]string, 0, len(keys))
	for k := range keys {
		names = append(names, k)
	}
	sort.Strings(names)
	out := []string{text}
	for _, k := range names {
		var next []string
		for _, t := range out {
			for _, v := range w.matrix[k] {
				if len(next) < maxMatrix {
					next = append(next, regexp.MustCompile(`\$\{\{\s*matrix\.`+regexp.QuoteMeta(k)+`\s*\}\}`).ReplaceAllLiteralString(t, v))
				}
			}
		}
		out = next
	}
	return out
}
