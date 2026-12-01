package changemutate

import "slices"

// queued is a mutant and the target whose tests judge it.
type queued struct {
	m Planted
	t *target
}

// spread takes up to limit mutants, breadth first: every changed file
// gets a turn before any file gets a second, and within a file every
// changed line gets one mutant before any line gets a second. A large
// change is sampled across all of it instead of its first file.
func spread(targets []*target, limit int, r *Report) []queued {
	var groups [][]queued
	total := 0
	for _, t := range targets {
		byFile := map[string][]queued{}
		var files []string
		for _, m := range t.mutants {
			if byFile[m.File] == nil {
				files = append(files, m.File)
			}
			byFile[m.File] = append(byFile[m.File], queued{m, t})
		}
		for _, f := range files {
			groups = append(groups, byLineRank(byFile[f]))
		}
		total += len(t.mutants)
	}
	var queue []queued
	for round := 0; len(queue) < min(limit, total); round++ {
		for _, g := range groups {
			if round < len(g) && len(queue) < limit {
				queue = append(queue, g[round])
			}
		}
	}
	r.Capped = total - len(queue)
	return queue
}

// byLineRank orders one file's mutants as the first of each line, then the
// second of each line, and so on.
func byLineRank(qs []queued) []queued {
	rank := map[int]int{}
	type ranked struct {
		q    queued
		rank int
	}
	rs := make([]ranked, len(qs))
	for i, q := range qs {
		rs[i] = ranked{q, rank[q.m.Line]}
		rank[q.m.Line]++
	}
	slices.SortStableFunc(rs, func(a, b ranked) int { return a.rank - b.rank })
	out := make([]queued, len(rs))
	for i, r := range rs {
		out[i] = r.q
	}
	return out
}
