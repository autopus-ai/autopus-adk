package debt

import (
	"context"
	"fmt"
	"os/exec"
	"path"
	"sort"
	"strings"
)

// A parallel implementation is the same concept built again instead of the
// existing one being extended: a list of the same values, or a type of the
// same shape, in another place. Code finds the candidates; whether one is a
// real second path is a judgement left to the reviewer and the ratchet.

// shape is a list of values or a type's fields, with where it is.
type shape struct {
	Name       string   // a type's name; empty for a list
	BaseModule string   // potential imported TS base, resolved against the current index
	Line, End  int      // 1-based lines
	Members    []string // sorted, distinct
	Exported   bool     // a TypeScript type the file exports
}

const (
	maxListMembers = 60  // a longer list is a table, not a concept
	minTypeFields  = 4   // smaller records match by chance
	listShare      = 0.5 // lists sharing this much of the smaller one's values
	typeJaccard    = 0.7 // types sharing this much of their fields
	listShared     = 3
	typeShared     = 4
)

// genericNames are type names every package may have without one being a
// second copy of another.
var genericNames = map[string]bool{"Props": true, "Migration": true, "Program": true, "ContentView": true, "Options": true, "Config": true, "Result": true, "Error": true, "State": true, "Status": true,
	"Request": true, "Response": true, "Client": true, "Server": true, "Entry": true, "Item": true, "Report": true, "Summary": true,
	"Info": true, "Spec": true, "Input": true, "Output": true, "Args": true, "Params": true, "Event": true, "Record": true,
	"Context": true, "Manager": true, "Handler": true, "Service": true, "Store": true, "Cache": true, "Runner": true, "Plan": true,
	"Step": true, "Task": true, "Job": true, "Rule": true, "Check": true, "Model": true, "Node": true, "Command": true,
	"Settings": true, "Meta": true, "Metadata": true, "Data": true, "Payload": true, "Message": true, "Source": true, "Target": true}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// overlap is the Jaccard similarity of two sorted sets and their
// intersection size.
func overlap(a, b []string) (float64, int) {
	i, j, n := 0, 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			n++
			i++
			j++
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	union := len(a) + len(b) - n
	if union == 0 {
		return 0, 0
	}
	return float64(n) / float64(union), n
}

type placed struct {
	file string
	s    shape
}

// parallels are the debt items of parallel implementations: every list
// that shares most of its values with another, every type sharing most of
// its fields with one in another directory, and every exported type whose
// non-generic name another directory uses too. Each item names only the
// places it overlaps directly, not a chain of them. Its key is its kind and
// content, not its file, so a moved list keeps its identity.
func parallels(files []string, entries map[string]*fileEntry) []Item {
	var ls, ts []placed
	for _, f := range files {
		e := entries[f]
		for _, l := range e.Lists {
			ls = append(ls, placed{f, l})
		}
		for _, t := range e.Types {
			ts = append(ts, placed{f, t})
		}
	}
	var out []Item
	kind := KindParallel
	seen := map[string]bool{} // one item per place: a type matched by shape is not also reported by name
	emit := func(sub string, all []placed, nb map[int][]int, what func(placed) string) {
		ids := make([]int, 0, len(nb))
		for i := range nb {
			ids = append(ids, i)
		}
		sort.Ints(ids)
		for _, i := range ids {
			p := all[i]
			at := fmt.Sprintf("%s:%d:%s", p.file, p.s.Line, strings.Join(p.s.Members, ","))
			if seen[at] {
				continue
			}
			seen[at] = true
			var also []string
			ends := []int{p.s.End}
			for _, j := range nb[i] {
				also = append(also, fmt.Sprintf("%s:%d", all[j].file, all[j].s.Line))
				ends = append(ends, all[j].s.End)
			}
			out = append(out, Item{Kind: kind, Key: string(kind) + "\x00" + sub + "\x00" + digest(strings.Join(p.s.Members, ","), p.s.Name),
				File: p.file, Line: p.s.Line, Lines: p.s.End - p.s.Line + 1, Text: what(p), Also: also, Members: p.s.Members, Ends: ends})
		}
	}
	for _, mirror := range []bool{false, true} {
		same := func(a, b placed) bool { return (family(a.file) == family(b.file)) != mirror }
		suffix := ""
		if mirror {
			kind, suffix, seen = KindMirror, " in another language", map[string]bool{}
		}
		emit("type", ts, neighbors(ts, func(a, b placed) bool {
			j, n := overlap(a.s.Members, b.s.Members)
			return path.Dir(a.file) != path.Dir(b.file) && same(a, b) && j >= typeJaccard && n >= typeShared &&
				len(a.s.Members) >= minTypeFields && len(b.s.Members) >= minTypeFields
		}), func(p placed) string {
			return "a type of the same fields or methods as others" + suffix + " (" + p.s.Name + ")"
		})
		emit("name", ts, neighbors(ts, func(a, b placed) bool {
			return a.s.Name != "" && a.s.Name == b.s.Name && exported(a) && exported(b) && !genericNames[titleCase(a.s.Name)] &&
				path.Dir(a.file) != path.Dir(b.file) && same(a, b)
		}), func(p placed) string { return "another " + p.s.Name + " type" + suffix })
		emit("list", ls, neighbors(ls, func(a, b placed) bool {
			_, n := overlap(a.s.Members, b.s.Members)
			return same(a, b) && n >= listShared && float64(n) >= listShare*float64(min(len(a.s.Members), len(b.s.Members)))
		}), func(p placed) string {
			return "a list of the same values" + suffix + " (" + strings.Join(p.s.Members[:min(4, len(p.s.Members))], ", ") + ")"
		})
	}
	return out
}

// neighbors are, for each shape, the shapes it matches directly (not
// overlapping in the same file). Members shared by more than 200 shapes are
// no evidence and are not used to find candidates.
func neighbors(all []placed, match func(a, b placed) bool) map[int][]int {
	byMember := map[string][]int{}
	for i, p := range all {
		for _, m := range p.s.Members {
			byMember[m] = append(byMember[m], i)
		}
	}
	if len(all) > 0 && all[0].s.Name != "" {
		for i, p := range all { // types also meet by name
			byMember["\x00"+p.s.Name] = append(byMember["\x00"+p.s.Name], i)
		}
	}
	out := map[int][]int{}
	tried := map[[2]int]bool{}
	for _, ids := range byMember {
		if len(ids) > 200 {
			continue
		}
		for x := 0; x < len(ids); x++ {
			for y := x + 1; y < len(ids); y++ {
				a, b := ids[x], ids[y]
				if tried[[2]int{a, b}] {
					continue
				}
				tried[[2]int{a, b}] = true
				pa, pb := all[a], all[b]
				if pa.file == pb.file && pa.s.Line <= pb.s.End && pb.s.Line <= pa.s.End {
					continue
				}
				if match(pa, pb) {
					out[a] = append(out[a], b)
					out[b] = append(out[b], a)
				}
			}
		}
	}
	for i := range out {
		sort.Slice(out[i], func(x, y int) bool {
			if all[out[i][x]].file != all[out[i][y]].file {
				return all[out[i][x]].file < all[out[i][y]].file
			}
			return all[out[i][x]].s.Line < all[out[i][y]].s.Line
		})
	}
	return out
}

// exported reports a type other packages can use: an upper-case Go name,
// or a TypeScript type the file exports.
func exported(p placed) bool {
	if p.s.Name == "" {
		return false
	}
	if path.Ext(p.file) == ".go" {
		return p.s.Name[0] >= 'A' && p.s.Name[0] <= 'Z'
	}
	return p.s.Exported
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// ExistedAtHEAD reports whether a parallel list or type was already in its
// file at HEAD: the file had as many lists or types like it then as now.
// One more means the change added a copy, even next to the original.
func ExistedAtHEAD(ctx context.Context, root string, it Item, now []byte) bool {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "show", "HEAD:"+it.File).Output()
	if err != nil {
		return false
	}
	return countLike(it, out) >= countLike(it, now)
}

// countLike counts the lists or types in a file's source like it: half its
// members the same, or, for a name item, the same name.
func countLike(it Item, src []byte) int {
	lines := strings.Split(string(src), "\n")
	var shapes []shape
	if parallelKind(it.Key) == "list" {
		// Short lists too: a two-value list that grew a third was there.
		shapes = listsMin(it.File, lines, 2)
	} else {
		shapes = types(it.File, src, lines)
	}
	n := 0
	for _, s := range shapes {
		switch {
		case parallelKind(it.Key) == "name":
			if strings.HasSuffix(it.Text, " "+s.Name+" type") {
				n++
			}
		default:
			if sameShape(s.Members, it.Members) {
				n++
			}
		}
	}
	return n
}

// sameShape reports a list or type that is the same one edited: half of the
// smaller one's members kept. Extending a known list past twice its size
// keeps all of the old one, so it is still the same.
func sameShape(a, b []string) bool {
	_, n := overlap(a, b)
	m := min(len(a), len(b))
	return m > 0 && 2*n >= m
}

// family is a file's language family: types match within one, since a
// wire type mirrored in another language cannot extend the original.
func family(file string) string {
	switch path.Ext(file) {
	case ".ts", ".tsx", ".js", ".jsx", ".mts", ".cts":
		return "ts"
	}
	return path.Ext(file)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// parallelKind is the list, type or name part of a parallel item's key.
func parallelKind(key string) string {
	parts := strings.SplitN(key, "\x00", 3)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}
