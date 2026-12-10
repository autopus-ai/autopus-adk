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
	"time"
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
// knows, without testdata and snapshots (fixtures and goldens are
// re-recorded, not edited by hand). churnTestFile filters them again.
var churnPathspec = []string{"*_test.go", "*.test.*", "*.spec.*", "test_*.py", "*/test_*.py", "*_test.py",
	"__tests__/*", "*/__tests__/*", ":(exclude)testdata/*", ":(exclude)*/testdata/*",
	":(exclude)*.snap", ":(exclude)__snapshots__/*", ":(exclude)*/__snapshots__/*"}

// churnLine is one logical line followed through its literal-only edits.
type churnLine struct {
	file, code, shape, last string // code is its newest text
	edits                   int
	at                      int  // its line number after its last edit
	dead                    bool // deleted, changed in shape, or its file deleted
}

// churnState follows lines by their text: a literal-only edit old → new
// continues a line whose text was old. Following text instead of line
// numbers stays right across branches, whose patches have other bases.
// Lines of the same text are kept apart, one per copy.
type churnState struct {
	byText map[string]map[string][]*churnLine // file → code → lines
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
	cmd := exec.CommandContext(ctx, "git", churnLogArgs(root, days, time.Now())...)
	cmd.Env = churnEnv(os.Environ())
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("debt: git log: %w", err)
	}
	st := &churnState{byText: map[string]map[string][]*churnLine{}}
	perr := st.read(bufio.NewReaderSize(out, 1<<16))
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("debt: git log: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	if perr != nil {
		return nil, perr
	}
	fp := loadFalsePositives(root)
	return append(st.declare(root, st.items(root, days, minEdits), fp), fp.badChurn...), nil
}

// churnLogArgs pins the output format against the user's git config: the
// path prefixes, no context between hunks, no color or external diff. The
// window starts at an absolute time; a window longer than the epoch reads
// all history (git wraps a huge relative date into an empty range).
func churnLogArgs(root string, days int, now time.Time) []string {
	args := []string{"-C", root, "-c", "core.quotepath=false", "log", "--no-merges", "--reverse", "-M", "-p", "-U0",
		"--inter-hunk-context=0", "--src-prefix=a/", "--dst-prefix=b/", "--no-color", "--no-ext-diff", "--no-textconv",
		"--format=%x00%H"}
	if since := now.Add(-time.Duration(days) * 24 * time.Hour).Unix(); since > 0 && days < 365*200 {
		args = append(args, "--since=@"+strconv.FormatInt(since, 10))
	}
	return append(append(args, "--"), churnPathspec...)
}

// churnEnv drops GIT_DIFF_OPTS, which overrides -U0.
func churnEnv(env []string) []string {
	out := env[:0:0]
	for _, e := range env {
		if !strings.HasPrefix(e, "GIT_DIFF_OPTS=") {
			out = append(out, e)
		}
	}
	return out
}

// group pairs each removed line of a run with the next added line of the
// same shape, in order; a pair whose code differs is a literal-only edit.
// A removed line left unpaired ends its line's history.
func (st *churnState) group(file string, run hunkRun) {
	lang := churnLangOf(file)
	codes := make([]string, len(run.added))
	at := map[string][]int{} // shape → indexes of added lines, ascending
	for i, a := range run.added {
		var shape string
		codes[i], shape = churnShape(a, lang)
		at[shape] = append(at[shape], i)
	}
	next := 0
	for i, o := range run.old {
		code, shape := churnShape(o, lang)
		if code == "" {
			continue
		}
		idx := at[shape]
		k := sort.SearchInts(idx, next)
		if k == len(idx) {
			if l := st.take(file, code, run.oldAt+i); l != nil {
				l.dead = true
			}
			continue
		}
		next = idx[k] + 1
		if codes[idx[k]] != code {
			st.edit(file, code, codes[idx[k]], shape, run.oldAt+i, run.newAt+idx[k])
		}
	}
}

// take removes and returns the line followed under file and code nearest
// to line number at: of several lines of one text, the one edited there.
func (st *churnState) take(file, code string, at int) *churnLine {
	ls := st.byText[file][code]
	if len(ls) == 0 {
		return nil
	}
	best := 0
	for i, l := range ls {
		if abs(l.at-at) < abs(ls[best].at-at) {
			best = i
		}
	}
	l := ls[best]
	st.byText[file][code] = append(ls[:best:best], ls[best+1:]...)
	return l
}

func (st *churnState) edit(file, old, new, shape string, oldAt, newAt int) {
	l := st.take(file, old, oldAt)
	if l == nil {
		l = &churnLine{file: file}
		st.lines = append(st.lines, l)
	}
	l.code, l.shape, l.last, l.at = new, shape, churnChange(old, new), newAt
	l.edits++
	if st.byText[file] == nil {
		st.byText[file] = map[string][]*churnLine{}
	}
	st.byText[file][new] = append(st.byText[file][new], l)
}

// drop stops following every line of a deleted file.
func (st *churnState) drop(file string) {
	for _, ls := range st.byText[file] {
		for _, l := range ls {
			l.dead = true
		}
	}
	delete(st.byText, file)
}

// rename moves the lines followed in from to to.
func (st *churnState) rename(from, to string) {
	if from == "" || to == "" || from == to || st.byText[from] == nil {
		return
	}
	if st.byText[to] == nil {
		st.byText[to] = map[string][]*churnLine{}
	}
	for code, ls := range st.byText[from] {
		for _, l := range ls {
			l.file = to
		}
		st.byText[to][code] = append(st.byText[to][code], ls...)
	}
	delete(st.byText, from)
}

// items are the followed lines edited at least minEdits times that the
// current file still holds, each copy at its own line: the most edited
// first.
func (st *churnState) items(root string, days, minEdits int) []Item {
	type hot struct {
		edits int
		item  Item
	}
	current := map[string]map[string][]int{} // file → code → line numbers left
	var found []hot
	for _, l := range st.lines {
		if l.dead || l.edits < minEdits {
			continue
		}
		at, ok := current[l.file]
		if !ok {
			at = churnFileLines(root, l.file)
			current[l.file] = at
		}
		if len(at[l.code]) == 0 {
			continue // the line is gone, or changed outside the window's history
		}
		n := at[l.code][0]
		at[l.code] = at[l.code][1:]
		found = append(found, hot{l.edits, Item{Kind: KindChurnedPin, Key: churnKey(l.file, l.shape), File: l.file, Line: n, Lines: 1,
			Text: fmt.Sprintf("edited %d times in %d days, only the literal changed (last: %s)", l.edits, days, l.last)}})
	}
	sort.SliceStable(found, func(a, b int) bool {
		x, y := found[a], found[b]
		if x.edits != y.edits {
			return x.edits > y.edits
		}
		if x.item.File != y.item.File {
			return x.item.File < y.item.File
		}
		return x.item.Line < y.item.Line
	})
	items := make([]Item, len(found))
	for i, h := range found {
		items[i] = h.item
	}
	return items
}

// churnKey is an item's key: its file and the digest of its shape, never
// its line number. DeclKey drops the file, so a declaration follows a
// renamed file.
func churnKey(file, shape string) string {
	return string(KindChurnedPin) + "\x00" + file + "\x00" + digest(shape)
}

// churnFileLines maps each code text of a work-tree file to its line
// numbers in order; a missing file maps nothing.
func churnFileLines(root, file string) map[string][]int {
	out := map[string][]int{}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return out
	}
	lang := churnLangOf(file)
	for i, line := range strings.Split(string(data), "\n") {
		if code, _ := churnShape(line, lang); code != "" {
			out[code] = append(out[code], i+1)
		}
	}
	return out
}
