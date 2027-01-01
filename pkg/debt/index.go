package debt

import (
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"hash/fnv"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// indexPath caches what each file contributes, keyed by its size and
// modification time, so a stop reads only the files that changed.
const indexPath = ".autopus/runtime/debt/index.gob"

// win is one window of dupWindow code lines: its hash and the file lines
// it spans (1-based).
type win struct {
	H          uint64
	Start, End int
}

type fileEntry struct {
	Size, Mod    int64
	Product      bool
	Markers      []Item
	Wins         []win // one per code-line position; H is 0 for a window too small to count
	Physical     int
	Counted      int // the size-limit line count, -1 until measured
	Rules        []ruleFact
	Predicates   []string
	ShadowsLen   string
	Lists        []shape     // value lists, for parallel implementations
	Types        []shape     // record types and their fields
	Caps         []capHit    // role evidence in code (capability items)
	Tables       []tableOp   // tables its SQL creates, drops or renames
	Enums        []string    // enum types whose values are approval states
	Decls        []capDecl   // autopus:capability declarations
	Writes       []Item      // raw file writes (unsafe-write candidates)
	Helper       *helperDecl // the file's safe write helper declaration
	ContextFacts []contextFact
	Vac          *vacFile   // a test file's vacuous-test facts
	Circ         *circFacts // definitions and tests for circular-test candidates

	GeneratedExports map[string]bool // TypeScript bindings, excluded from product candidates
}

type index struct {
	Version int
	Roles   string // the registry's custom patterns the entries were read with
	Files   map[string]*fileEntry
	dirty   bool
	custom  []customRole
}

// indexVersion changes whenever what an entry holds changes.
const indexVersion = 35

// minScanPerCall is how many changed files a scan reads past its deadline.
var minScanPerCall = 64

// maxScanBytes skips files too large to be hand-written code (bundles,
// fixtures): one would blow the stop's time budget on its own.
const maxScanBytes = 2 << 20

// maxSQLBytes admits a schema dump: one file holding every table is common,
// and only its tables are read from it.
const maxSQLBytes = 32 << 20

func maxBytes(f string) int64 {
	if strings.HasSuffix(strings.ToLower(f), ".sql") {
		return maxSQLBytes
	}
	return maxScanBytes
}

// thirdParty are directories of code a project carries but does not write.
var thirdParty = []string{"vendor/", "node_modules/", "third_party/", "third-party/", "external/"}

// IsThirdParty reports a path in a directory of code the project carries
// but does not write.
func IsThirdParty(f string) bool { return isThirdParty(f) }

func isThirdParty(f string) bool {
	for _, d := range thirdParty {
		if strings.HasPrefix(f, d) || strings.Contains(f, "/"+d) {
			return true
		}
	}
	return false
}

func loadIndex(root string) *index {
	x := &index{Version: indexVersion, Files: map[string]*fileEntry{}}
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(indexPath)))
	if err != nil {
		return x
	}
	defer f.Close()
	var got index
	if gob.NewDecoder(f).Decode(&got) == nil && got.Version == indexVersion && got.Files != nil {
		return &got
	}
	return x
}

func (x *index) save(root string) {
	if !x.dirty {
		return
	}
	dst := filepath.Join(root, filepath.FromSlash(indexPath))
	if os.MkdirAll(filepath.Dir(dst), 0o755) != nil {
		return
	}
	tmp := fmt.Sprintf("%s.%d.tmp", dst, os.Getpid())
	f, err := os.Create(tmp)
	if err != nil {
		return
	}
	if gob.NewEncoder(f).Encode(x) != nil || f.Close() != nil {
		_ = os.Remove(tmp)
		return
	}
	_ = os.Rename(tmp, dst)
}

// ErrIncomplete means the scan ran out of its time before every changed
// file was read; the files read so far are kept for the next scan.
var ErrIncomplete = errors.New("debt: scan did not finish within its time; the next one continues")

// refresh brings the index in line with root's work tree and returns the
// product files in order. Past deadline (zero means none) it stops reading
// files and returns ErrIncomplete.
func (x *index) refresh(ctx context.Context, root string, deadline time.Time) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("debt: git ls-files: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	live := map[string]bool{}
	var files []string
	incomplete := false
	scanned := 0
	for _, f := range strings.Split(string(out), "\x00") {
		if f == "" || live[f] {
			continue
		}
		live[f] = true
		fi, err := os.Lstat(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxBytes(f) || isThirdParty(f) {
			if _, had := x.Files[f]; had {
				delete(x.Files, f)
				x.dirty = true
			}
			continue
		}
		e := x.Files[f]
		if e == nil || e.Size != fi.Size() || e.Mod != fi.ModTime().UnixNano() {
			// Every scan reads at least minScanPerCall files, so a slow git
			// listing that eats the budget cannot keep the index from filling.
			if !deadline.IsZero() && scanned >= minScanPerCall && time.Now().After(deadline) {
				incomplete = true
				continue
			}
			scanned++
			e = scanFile(root, f, fi, x.custom)
			x.Files[f] = e
			x.dirty = true
		}
		if e.Product || e.Vac != nil {
			files = append(files, f)
		}
	}
	for f := range x.Files {
		if !live[f] {
			delete(x.Files, f)
			x.dirty = true
		}
	}
	sort.Strings(files)
	if incomplete {
		return files, ErrIncomplete
	}
	return files, nil
}

func scanFile(root, f string, fi os.FileInfo, custom []customRole) *fileEntry {
	e := &fileEntry{Size: fi.Size(), Mod: fi.ModTime().UnixNano(), Counted: -1}
	product := verifygate.IsProductSource(root, f)
	if !product && !verifygate.IsMaintainedCode(root, f) {
		e.GeneratedExports = generatedTSExports(root, f)
		if verifygate.IsTest(f) && !strings.Contains("/"+f, "/testdata/") {
			e.Vac, e.Circ = e.testFacts(root, f)
		}
		return e
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
	if err != nil {
		return e
	}
	e.Product = true
	lines := strings.Split(string(data), "\n")
	e.Markers = markers(f, lines)
	if product {
		e.productSyntax(f, data, lines, custom)
	}
	capabilityEvidence(e, f, data, lines, product, custom)
	if !product {
		return e // markers only: no size limit or duplicate measure for this language
	}
	e.Physical = len(lines)
	e.Writes, e.Helper = unsafeWrites(f, lines)
	for _, l := range lists(f, lines) {
		if len(l.Members) <= maxListMembers {
			e.Lists = append(e.Lists, l)
		}
	}
	text, at := codeLines(lines)
	for i := 0; i+dupWindow <= len(text); i++ {
		w := win{Start: at[i] + 1, End: at[i+dupWindow-1] + 1}
		joined := strings.Join(text[i:i+dupWindow], "\n")
		if len(joined) >= dupMinChars {
			h := fnv.New64a()
			_, _ = h.Write([]byte(joined))
			w.H = h.Sum64() | 1 // never 0, which marks a small window
		}
		e.Wins = append(e.Wins, w)
	}
	return e
}

func (e *fileEntry) productSyntax(f string, data []byte, lines []string, custom []customRole) {
	if strings.HasSuffix(f, ".go") {
		// Parse each product file once for all Go syntax checks.
		set := token.NewFileSet()
		if tree, err := parser.ParseFile(set, f, data, parser.SkipObjectResolution|parser.ParseComments); err == nil {
			e.Circ = circularGoFile(f, set, tree)
			e.ContextFacts = contextFacts(set, tree, custom)
			e.Types = goTypes(set, tree)
			e.Rules, e.Predicates = goRules(f, set, tree)
			e.ShadowsLen = shadowsLen(tree)
		}
	} else {
		if len(data) <= maxScanBytes {
			e.textFacts(f, lines)
		}
		e.Types = types(f, data, lines)
	}
}
