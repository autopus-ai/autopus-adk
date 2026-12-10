package debt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// declare drops the churned pins the rows of FalsePositivesPath declare,
// one item per row. The key holds the line's shape, not its file, so the
// location column binds a row: first the item at its file and line, then
// one in its file, and only when that file no longer exists (renamed or
// moved) an item of the key in any file. A row that takes no item is stale
// only when no line of its shape is left to declare: a pin that fell under
// the threshold, or that is under it in a shorter window, keeps its row.
func (st *churnState) declare(root string, items []Item, fp falsePositives) []Item {
	var rows []falsePositive
	for _, r := range fp.rows {
		if r.churn {
			rows = append(rows, r)
		}
	}
	taken := make([]bool, len(items))
	used := make([]bool, len(rows))
	gone := map[string]bool{}
	for _, r := range rows {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(r.file))); r.file == "" || err != nil {
			gone[r.file] = true
		}
	}
	pass := func(match func(it Item, r falsePositive) bool) {
		for j, r := range rows {
			for i, it := range items {
				if !used[j] && !taken[i] && DeclKey(it) == r.key && match(it, r) {
					taken[i], used[j] = true, true
				}
			}
		}
	}
	pass(func(it Item, r falsePositive) bool { return it.File == r.file && it.Line == r.at })
	pass(func(it Item, r falsePositive) bool { return it.File == r.file })
	pass(func(_ Item, r falsePositive) bool { return gone[r.file] })
	kept := items[:0:0]
	for i, it := range items {
		if !taken[i] {
			kept = append(kept, it)
		}
	}
	shapes := map[string]map[string]bool{} // file → digests of its current shapes
	for j, r := range rows {
		if used[j] || st.shapeLeft(root, r, gone[r.file], shapes) {
			continue
		}
		kept = append(kept, Item{Kind: KindDeclaration, Key: string(KindDeclaration) + "\x00" + FalsePositivesPath + "\x00" + digest(fmt.Sprint(r.line), r.key),
			File: FalsePositivesPath, Line: r.line, Lines: 1,
			Text: fmt.Sprintf("false positive %s matches no line of its shape any more; remove the row", EscapeKey(r.key))})
	}
	return kept
}

// shapeLeft reports a line of the row's shape still in a test file: the
// row's file, or (when that file is gone) a file holding a followed line
// of the shape.
func (st *churnState) shapeLeft(root string, r falsePositive, gone bool, shapes map[string]map[string]bool) bool {
	_, want, _ := strings.Cut(r.key, "\x00")
	files := []string{r.file}
	if gone {
		files = nil
		for _, l := range st.lines {
			if !l.dead && digest(l.shape) == want {
				files = append(files, l.file)
			}
		}
	}
	for _, f := range files {
		if shapes[f] == nil {
			shapes[f] = churnFileShapes(root, f)
		}
		if shapes[f][want] {
			return true
		}
	}
	return false
}

// churnFileShapes are the digests of the shapes of a work-tree file's code
// lines.
func churnFileShapes(root, file string) map[string]bool {
	out := map[string]bool{}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return out
	}
	lang := churnLangOf(file)
	for _, line := range strings.Split(string(data), "\n") {
		if code, shape := churnShape(line, lang); code != "" {
			out[digest(shape)] = true
		}
	}
	return out
}
