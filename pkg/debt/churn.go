package debt

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// KindChurnedPin is a test line edited again and again in a literal only:
// an expected count, version or wording pinned by hand that every change
// to the product has to update. It is read from git history, so it is a
// report for the cleanup and never blocks (a new pin cannot be judged
// until it churns).
const KindChurnedPin Kind = "churned-pin"

// Defaults of the churn measure: an item is a line edited literal-only at
// least ChurnMinEdits times in the last ChurnDays days.
const (
	ChurnDays     = 90
	ChurnMinEdits = 3
)

// churnPathspec are git's spellings of the test files verifygate.IsTest
// knows, without testdata (fixtures and goldens are re-recorded, not
// edited by hand). IsTest filters the files again.
var churnPathspec = []string{"*_test.go", "*.test.*", "*.spec.*", "test_*.py", "*_test.py",
	"__tests__/*", "*/__tests__/*", ":(exclude)testdata/*", ":(exclude)*/testdata/*"}

// churnLine is one logical line followed through its literal-only edits.
type churnLine struct {
	file, text, last string // text is its newest normalized text
	edits            int
}

// churnState follows lines by their text: a literal-only edit old → new
// continues the line whose text was old. Following text instead of line
// numbers stays right across branches, whose patches have other bases.
type churnState struct {
	byText map[string]map[string]*churnLine // file → normalized text → line
	lines  []*churnLine
}

// ChurnedPins measures the test lines of root edited literal-only at least
// minEdits times in the last days days. It reads one `git log -p` stream.
func ChurnedPins(ctx context.Context, root string, days, minEdits int) ([]Item, error) {
	if days <= 0 {
		days = ChurnDays
	}
	if minEdits <= 0 {
		minEdits = ChurnMinEdits
	}
	if exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "-q", "--verify", "HEAD").Run() != nil {
		return nil, nil // no history yet: nothing has churned
	}
	args := append([]string{"-C", root, "-c", "core.quotepath=false", "log", "--since=" + strconv.Itoa(days) + ".days",
		"--no-merges", "--reverse", "-M", "-p", "-U0", "--no-color", "--no-ext-diff", "--no-textconv", "--format=%x00%H", "--"},
		churnPathspec...)
	cmd := exec.CommandContext(ctx, "git", args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("debt: git log: %w", err)
	}
	st := &churnState{byText: map[string]map[string]*churnLine{}}
	perr := st.read(bufio.NewReaderSize(out, 1<<16))
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("debt: git log: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	if perr != nil {
		return nil, perr
	}
	items := st.items(root, days, minEdits)
	fp := loadFalsePositives(root)
	return append(fp.applyChurn(items), fp.badChurn...), nil
}

// hunk pairs each removed line with the next added line of the same shape,
// in order; a pair whose text differs is a literal-only edit.
func (st *churnState) hunk(file string, old, added []string) {
	masks := make([]string, len(added))
	norms := make([]string, len(added))
	for i, a := range added {
		norms[i] = churnNorm(a)
		masks[i] = churnMask(norms[i])
	}
	next := 0
	for _, o := range old {
		on := churnNorm(o)
		if churnSkip(on) {
			continue
		}
		om := churnMask(on)
		for k := next; k < len(added); k++ {
			if masks[k] != om {
				continue
			}
			next = k + 1
			if norms[k] != on {
				st.edit(file, on, norms[k])
			}
			break
		}
	}
}

func (st *churnState) edit(file, old, new string) {
	texts := st.byText[file]
	if texts == nil {
		texts = map[string]*churnLine{}
		st.byText[file] = texts
	}
	l := texts[old]
	if l == nil {
		l = &churnLine{file: file}
		st.lines = append(st.lines, l)
	}
	delete(texts, old)
	l.text, l.last = new, churnChange(old, new)
	l.edits++
	texts[new] = l
}

// rename moves the lines followed in from to to.
func (st *churnState) rename(from, to string) {
	if from == "" || to == "" || st.byText[from] == nil {
		return
	}
	if st.byText[to] == nil {
		st.byText[to] = map[string]*churnLine{}
	}
	for t, l := range st.byText[from] {
		l.file = to
		st.byText[to][t] = l
	}
	delete(st.byText, from)
}

// items are the lines edited at least minEdits times that the current file
// still holds, at their current line: the most edited first.
func (st *churnState) items(root string, days, minEdits int) []Item {
	var hot []*churnLine
	for _, l := range st.lines {
		if l.edits >= minEdits && st.byText[l.file][l.text] == l {
			hot = append(hot, l)
		}
	}
	sort.SliceStable(hot, func(a, b int) bool { return hot[a].edits > hot[b].edits })
	current := map[string]map[string]int{} // file → normalized text → first line
	var items []Item
	for _, l := range hot {
		at, ok := current[l.file]
		if !ok {
			at = churnFileLines(root, l.file)
			current[l.file] = at
		}
		n, ok := at[l.text]
		if !ok {
			continue // the line is gone, or changed in shape since
		}
		items = append(items, Item{Kind: KindChurnedPin, Key: churnKey(l.file, churnMask(l.text)), File: l.file, Line: n, Lines: 1,
			Text: fmt.Sprintf("edited %d times in %d days, only the literal changed (last: %s)", l.edits, days, l.last)})
	}
	return items
}

// churnKey holds no line number, so a declaration survives the line moving.
func churnKey(file, mask string) string {
	return string(KindChurnedPin) + "\x00" + file + "\x00" + digest(mask)
}

// churnFileLines maps each normalized line of a work-tree file to its first
// line number; a missing file maps nothing.
func churnFileLines(root, file string) map[string]int {
	out := map[string]int{}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return out
	}
	for i, line := range strings.Split(string(data), "\n") {
		n := churnNorm(line)
		if _, seen := out[n]; !seen {
			out[n] = i + 1
		}
	}
	return out
}
