package verifygate

import (
	"context"
	"strings"
)

type rawEntry struct {
	status  byte
	oldBlob string
	path    string   // the path after the change (the old path for a deletion)
	paths   []string // every path the diff must cover: both sides of a rename
}

func rawEntries(ctx context.Context, root string, revs []string) ([]rawEntry, bool) {
	args := append(append([]string{"diff", "--raw", "-z", "--no-abbrev", "-M"}, revs...), "--")
	out, err := gitOutput(ctx, root, args...)
	if err != nil {
		return nil, false
	}
	return parseRawZ(out), true
}

// parseRawZ reads `git diff --raw -z`: ":srcmode dstmode srcsha dstsha
// STATUS", then one path, or two for a rename or copy (old, then new).
func parseRawZ(out []byte) []rawEntry {
	fields := strings.Split(string(out), "\x00")
	var entries []rawEntry
	for i := 0; i+1 < len(fields); i++ {
		meta := strings.Fields(strings.TrimPrefix(fields[i], ":"))
		if !strings.HasPrefix(fields[i], ":") || len(meta) < 5 || meta[4] == "" {
			continue
		}
		e := rawEntry{status: meta[4][0], oldBlob: meta[2]}
		if (e.status == 'R' || e.status == 'C') && i+2 < len(fields) {
			e.path, e.paths = fields[i+2], []string{fields[i+1], fields[i+2]}
			i += 2
		} else {
			e.path, e.paths = fields[i+1], []string{fields[i+1]}
			i++
		}
		entries = append(entries, e)
	}
	return entries
}

// productSide is the part of an entry the behavior count reads. A rename or
// copy between a product file and a test (or other non-product file) is
// not a rename for the count: only its product side is diffed, as an added
// file (a test moved into a product path is new behavior) or a deleted one.
// A path limited to one side keeps git from pairing the two again.
func (e rawEntry) productSide(root string) (rawEntry, bool) {
	if len(e.paths) != 2 {
		return e, productSource(root, e.path, e.status == 'D')
	}
	oldProduct, newProduct := productSource(root, e.paths[0], true), productSource(root, e.paths[1], false)
	switch {
	case oldProduct && newProduct:
		return e, true
	case newProduct:
		return rawEntry{status: 'A', path: e.paths[1], paths: e.paths[1:]}, true
	case oldProduct && e.status == 'R':
		return rawEntry{status: 'D', path: e.paths[0], paths: e.paths[:1]}, true
	}
	return e, false
}
