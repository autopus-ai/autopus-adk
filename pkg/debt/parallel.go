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
	Name      string   // a type's name; empty for a list
	Line, End int      // 1-based lines
	Members   []string // sorted, distinct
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
var genericNames = map[string]bool{"Options": true, "Config": true, "Result": true, "Error": true, "State": true, "Status": true,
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

// clusters groups shapes that overlap enough, joined transitively. byMin
// measures overlap against the smaller set (a list that is most of
// another), otherwise against the union (types sharing most fields);
// otherDir requires different directories.
func clusters(all []placed, minRatio float64, minShared int, otherDir, byMin bool) [][]placed {
	parent := make([]int, len(all))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	byMember := map[string][]int{}
	for i, p := range all {
		for _, m := range p.s.Members {
			byMember[m] = append(byMember[m], i)
		}
	}
	tried := map[[2]int]bool{}
	for _, ids := range byMember {
		if len(ids) > 200 {
			continue // a value everything has (id, name) is no evidence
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
					continue // nested or the same place
				}
				if otherDir && path.Dir(pa.file) == path.Dir(pb.file) {
					continue
				}
				j, n := overlap(pa.s.Members, pb.s.Members)
				if byMin {
					j = float64(n) / float64(min(len(pa.s.Members), len(pb.s.Members)))
				}
				if j >= minRatio && n >= minShared {
					parent[find(a)] = find(b)
				}
			}
		}
	}
	groups := map[int][]placed{}
	for i := range all {
		groups[find(i)] = append(groups[find(i)], all[i])
	}
	var out [][]placed
	for _, g := range groups {
		if len(g) > 1 {
			sort.Slice(g, func(i, j int) bool {
				if g[i].file != g[j].file {
					return g[i].file < g[j].file
				}
				return g[i].s.Line < g[j].s.Line
			})
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

// parallels are the debt items of parallel implementations: every list in a
// group of lists sharing their values, every type in a group of types
// sharing their fields across directories, and every type whose
// non-generic name another directory uses too. Each item names the others.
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
	emit := func(kind string, group []placed, what func(placed) string) {
		for i, p := range group {
			var also []string
			for j, q := range group {
				if j != i {
					also = append(also, fmt.Sprintf("%s:%d", q.file, q.s.Line))
				}
			}
			out = append(out, Item{Kind: KindParallel, Key: string(KindParallel) + "\x00" + kind + "\x00" + digest(p.file, strings.Join(p.s.Members, ","), p.s.Name),
				File: p.file, Line: p.s.Line, Lines: p.s.End - p.s.Line + 1, Text: what(p), Also: also, Members: p.s.Members, Ends: []int{p.s.End}})
		}
	}
	for _, g := range clusters(ls, listShare, listShared, false, true) {
		emit("list", g, func(p placed) string {
			return "a list of the same values (" + strings.Join(p.s.Members[:min(4, len(p.s.Members))], ", ") + ")"
		})
	}
	for _, g := range clusters(ts, typeJaccard, typeShared, true, false) {
		emit("type", g, func(p placed) string { return "a type of the same fields as others (" + p.s.Name + ")" })
	}
	byName := map[string][]placed{}
	for _, t := range ts {
		if !genericNames[t.s.Name] && t.s.Name != "" {
			byName[t.s.Name] = append(byName[t.s.Name], t)
		}
	}
	for name, g := range byName {
		dirs := map[string]bool{}
		for _, p := range g {
			dirs[path.Dir(p.file)] = true
		}
		if len(dirs) >= 2 {
			emit("name", g, func(placed) string { return "another " + name + " type" })
		}
	}
	return out
}

// ExistedAtHEAD reports whether a parallel list or type was already in its
// file at HEAD (half its members, or its name, the same): an edit that made
// an existing one overlap another is not a new copy.
func ExistedAtHEAD(ctx context.Context, root string, it Item) bool {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "show", "HEAD:"+it.File).Output()
	if err != nil {
		return false
	}
	lines := strings.Split(string(out), "\n")
	var shapes []shape
	if parallelKind(it.Key) == "list" {
		shapes = lists(lines)
	} else {
		shapes = types(it.File, out, lines)
	}
	for _, s := range shapes {
		if parallelKind(it.Key) == "name" && s.Name != "" && strings.HasSuffix(it.Text, " "+s.Name+" type") {
			return true
		}
		if j, _ := overlap(s.Members, it.Members); j >= 0.5 {
			return true
		}
	}
	return false
}
