package harnessfb

import (
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

// SyncDocBlock writes lines into doc's block between begin and end, right
// after the adapter's section, or removes the block when lines is empty.
// A new block goes only into a root document an adapter manages (it has
// the AUTOPUS markers); a block a person edited (its marker no longer
// matches) or a broken one is left as it is, and so is a document that is
// missing or not a regular file. The write keeps the document's mode.
func SyncDocBlock(worktree, doc, begin, end, lines string) error {
	data, err := ReadFile(worktree, doc)
	if err != nil {
		return nil
	}
	text := string(data)
	adapterEnd := strings.Index(text, adapter.MarkerEnd)
	managed := strings.Contains(text, adapter.MarkerBegin) && adapterEnd >= 0
	var block string
	if lines != "" {
		block = begin + "\n" + Mark(lines) + end
	}
	next := text
	if b := strings.Index(text, begin); b >= 0 {
		e := strings.Index(text[b:], end)
		if e < 0 {
			return nil // a broken block: a person's to fix
		}
		inner := strings.TrimPrefix(text[b+len(begin):b+e], "\n")
		if !Marked(inner) {
			return nil
		}
		after := text[b+e+len(end):]
		if block == "" {
			next = strings.TrimSuffix(text[:b], "\n\n") + after // undo the insertion below
		} else {
			next = text[:b] + block + after
		}
	} else if block != "" && managed {
		// A new block goes only into a document an adapter manages; an
		// existing block of ours is kept in step even after the adapter's
		// section is gone (a platform removed).
		cut := adapterEnd + len(adapter.MarkerEnd)
		next = text[:cut] + "\n\n" + block + text[cut:]
	}
	if next == text {
		return nil
	}
	return WriteFile(worktree, doc, []byte(next))
}
