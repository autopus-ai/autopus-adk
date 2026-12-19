package debt

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// FalsePositivesPath is the project's declarations of debt items that are
// not debt: one tab-separated row per item, with the reason a person gave.
const FalsePositivesPath = ".autopus/debt/false-positives.tsv"

// FalsePositivesHeader is the file's optional first row.
const FalsePositivesHeader = "key\tlocation\tother_location\treason"

// falsePositive is one row of FalsePositivesPath.
type falsePositive struct {
	key    string // the declaration key (see DeclKey)
	file   string // the location column's file: which item of a shared key
	at     int    // the location column's line, 0 when it names none
	line   int
	reason string
	orphan bool // judged where orphans are measured, never by Scan
	churn  bool // judged where churned pins are measured, never by Scan
	circ   bool // a circular-test row: its key holds no file, and a stale one only reports
}

// falsePositives are the rows of FalsePositivesPath, and an item for each
// row that cannot be used (it declares nothing): an orphan or churned-pin
// row's apart, as those are reported where they are measured and never
// block.
type falsePositives struct {
	rows      []falsePositive
	bad       []Item
	badOrphan []Item
	badChurn  []Item
}

// declarable kinds can be declared false positives. A mirror (a type or
// list written again in another language) is declared like a parallel one:
// either it is not a mirror (two enums sharing a few words), or a parity
// test pins it and the reason names that test (see pinnedByPrefix).
func declarable(k Kind) bool {
	return k == KindRule || k == KindDuplicate || k == KindParallel || k == KindMirror || k == KindOrphan || k == KindChurnedPin || k == KindCircular
}

// DeclKey is the key a row of FalsePositivesPath names an item by, or ""
// for a kind that cannot be declared. Duplicate and parallel keys hold no
// path already; an orphan's drops its file, so a moved function or route
// keeps its declaration.
func DeclKey(it Item) string {
	if !declarable(it.Kind) {
		return ""
	}
	if it.Kind == KindOrphan || it.Kind == KindChurnedPin {
		return dropFileKey(it.Key)
	}
	if it.Kind == KindRule {
		return it.Key + "\x00" + digest(it.Members...) // exception applies only to the named set
	}
	if it.Kind == KindCircular {
		return circularDeclKey(it.Key)
	}
	return it.Key
}

// circularDeclKey turns `circular-test\x00<file>\x00<test>` into
// `circular-test\x00<test>`, so a moved test file keeps its row.
func circularDeclKey(key string) string {
	if p := strings.Split(key, "\x00"); len(p) == 3 {
		return p[0] + "\x00" + p[2]
	}
	return key
}

// dropFileKey drops the file part of an orphan or churned-pin key, so a
// declaration follows a moved function or a renamed test file.
func dropFileKey(key string) string {
	if strings.HasPrefix(key, string(KindChurnedPin)+"\x00") {
		p := strings.Split(key, "\x00")
		if len(p) == 3 {
			return p[0] + "\x00" + p[2]
		}
		return key
	}
	return orphanDeclKey(key)
}

// orphanDeclKey turns `orphan\x00<sort>\x00<file>\x00<name>` into
// `orphan\x00<sort>\x00<name>`; a key without the file is kept.
func orphanDeclKey(key string) string {
	p := strings.Split(key, "\x00")
	if len(p) == 4 {
		return strings.Join([]string{p[0], p[1], p[3]}, "\x00")
	}
	return key
}

// EscapeKey writes a key the way FalsePositivesPath holds it (NUL as the
// six characters \u0000, as JSON prints it).
func EscapeKey(key string) string { return strings.ReplaceAll(key, "\x00", `\u0000`) }

func unescapeKey(s string) string {
	return strings.NewReplacer(`\u0000`, "\x00", `\x00`, "\x00").Replace(s)
}

// loadFalsePositives reads root's declarations. A missing file declares
// nothing; an unreadable one is one bad-declaration item.
func loadFalsePositives(root string) falsePositives {
	var fp falsePositives
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(FalsePositivesPath)))
	if errors.Is(err, os.ErrNotExist) {
		return fp
	}
	if err != nil {
		fp.bad = append(fp.bad, badRow(1, err.Error()))
		return fp
	}
	for i, line := range strings.Split(strings.TrimPrefix(string(data), "\uFEFF"), "\n") {
		n := i + 1
		line = strings.TrimSuffix(line, "\r")
		first, _, _ := strings.Cut(line, "\t")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") || strings.TrimSpace(first) == "key" {
			continue // blank, a comment, or the header (wherever it was pasted)
		}
		row, msg := parseRow(line, n)
		switch {
		case msg != "" && row.churn:
			fp.badChurn = append(fp.badChurn, badRow(n, msg))
		case msg != "" && row.orphan:
			fp.badOrphan = append(fp.badOrphan, badRow(n, msg))
		case msg != "":
			fp.bad = append(fp.bad, badRow(n, msg))
		default:
			fp.rows = append(fp.rows, row)
		}
	}
	return fp
}

// parseRow reads `key<TAB>location<TAB>other_location<TAB>reason`. The
// location only picks which item a row stands for when several share its
// key; it never has to match.
func parseRow(line string, n int) (falsePositive, string) {
	cols := strings.SplitN(line, "\t", 4)
	key := unescapeKey(strings.TrimSpace(cols[0]))
	kind, _, _ := strings.Cut(key, "\x00")
	row := falsePositive{key: key, line: n, orphan: Kind(kind) == KindOrphan, churn: Kind(kind) == KindChurnedPin,
		circ: Kind(kind) == KindCircular}
	if len(cols) < 4 {
		return row, fmt.Sprintf("needs 4 tab-separated columns (%s), has %d", strings.ReplaceAll(FalsePositivesHeader, "\t", ", "), len(cols))
	}
	if !declarable(Kind(kind)) || !strings.Contains(key, "\x00") {
		return row, fmt.Sprintf("key %q is not a duplicate, duplicate-rule, parallel, mirror, orphan, circular-test or churned-pin item key (copy it from `auto debt check --keys`)", cols[0])
	}
	if row.orphan || row.churn {
		row.key = dropFileKey(key)
	}
	if row.circ {
		row.key = circularDeclKey(key)
	}
	row.reason = strings.TrimSpace(cols[3])
	if row.reason == "" {
		return row, fmt.Sprintf("%s needs a reason: say in the last column why it is not debt", EscapeKey(row.key))
	}
	row.file = strings.TrimSpace(cols[1])
	if i := strings.LastIndex(row.file, ":"); i > 0 {
		row.at, _ = strconv.Atoi(row.file[i+1:])
		row.file = row.file[:i]
	}
	return row, ""
}

func badRow(line int, msg string) Item {
	return Item{Kind: KindDeclaration, Key: string(KindDeclaration) + "\x00" + FalsePositivesPath + "\x00" + digest(fmt.Sprint(line), msg),
		File: FalsePositivesPath, Line: line, Lines: 1, Text: msg}
}

// declared are the keys valid rows declare: baseline items of these keys
// are left out of a comparison, so a declared item's old place cannot
// excuse a new copy.
func (fp falsePositives) declared() map[string]bool {
	out := map[string]bool{}
	for _, r := range fp.rows {
		out[r.key] = true
	}
	return out
}

// apply drops the items the rows declare, one item per row: several items
// of one key (both sides of a pair of the same shape) need a row each, so a
// declaration never excuses a later copy. A row takes the item in its
// location's file first, then any left. Each row of the kinds measured here
// (orphans or not) that took no item is a bad-declaration item: a row that
// outlived its item would hide the next one silently.
func (fp falsePositives) apply(items []Item, orphans bool) []Item {
	var rows []falsePositive
	for _, r := range fp.rows {
		if r.orphan == orphans && !r.churn {
			rows = append(rows, r)
		}
	}
	return applyRows(items, rows)
}

func applyRows(items []Item, rows []falsePositive) []Item {
	taken := make([]bool, len(items))
	used := make([]bool, len(rows))
	pass := func(sameFile bool, match func(item, row string) bool) {
		for j, r := range rows {
			if used[j] {
				continue
			}
			for i, it := range items {
				if !taken[i] && match(DeclKey(it), r.key) && (!sameFile || it.File == r.file) {
					taken[i], used[j] = true, true
					break
				}
			}
		}
	}
	exact := func(item, row string) bool { return item == row }
	pass(true, exact)
	pass(false, exact)
	pass(true, mountedRoute)
	pass(false, mountedRoute)
	kept := items[:0:0]
	for i, it := range items {
		if !taken[i] {
			kept = append(kept, it)
		}
	}
	for j, r := range rows {
		if used[j] {
			continue
		}
		if r.circ {
			// The heuristic that found the item never blocks, so neither
			// does the row it outlived: it is reported for removal.
			kept = append(kept, Item{Kind: KindCircular, Key: string(KindCircular) + "\x00" + FalsePositivesPath + "\x00" + digest(fmt.Sprint(r.line), r.key),
				File: FalsePositivesPath, Line: r.line, Lines: 1,
				Text: fmt.Sprintf("false positive %s matches no circular test any more; remove the row", EscapeKey(r.key))})
			continue
		}
		kept = append(kept, Item{Kind: KindDeclaration, Key: string(KindDeclaration) + "\x00" + FalsePositivesPath + "\x00" + digest(fmt.Sprint(r.line), r.key),
			File: FalsePositivesPath, Line: r.line, Lines: 1,
			Text: fmt.Sprintf("false positive %s matches no item; remove the row", EscapeKey(r.key))})
	}
	return kept
}

// routeDeclPrefix starts the declaration key of an uncalled route.
const routeDeclPrefix = string(KindOrphan) + "\x00" + OrphanRoute + "\x00"

// mountedRoute reports a route row written with the path as registered
// (`/:id/incidents`) for an item that now reports the path its group is
// mounted under (`/api/v1/x/:id/incidents`): the same route, read more
// fully, keeps its row. The row's path must end the item's path at a
// segment boundary.
func mountedRoute(item, row string) bool {
	ip, ok1 := strings.CutPrefix(item, routeDeclPrefix)
	rp, ok2 := strings.CutPrefix(row, routeDeclPrefix)
	if !ok1 || !ok2 || !strings.HasPrefix(rp, "/") || len(strings.Trim(rp, "/")) == 0 {
		return false
	}
	return strings.HasSuffix(ip, rp) && len(ip) > len(rp)
}
