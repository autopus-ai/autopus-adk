package testgate

import (
	"bytes"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// SmallTests is the number of test functions below which go packages are
// always run whole. In a week of sessions on two Go repositories (195
// packages, 2026-12-24) packages under it took 2 s at the median, and those
// at or above it 18 s to 9 minutes.
const SmallTests = 20

// mutantCalls is how many calls of a mut... helper around go test read as a
// hand-written mutation check. One or two breaks by hand stay allowed.
const mutantCalls = 3

// Denial says why a command was refused.
type Denial struct {
	Run Run
	// Source names what runs the same tests; empty for a mutation loop.
	Source string
	// Mutation marks a hand-written mutation loop.
	Mutation bool
	// Root is the repository the run is in.
	Root string
	// Reason is the AUTOPUS_TEST_REASON given: the run is allowed, and the
	// denial only says what it repeats.
	Reason string
}

// Decide returns why command, run in dir, should not run, or nil. extra
// lists covers other than CI for a repository, such as the Stop hook's plan;
// it is asked only when CI does not cover a run, and may be nil.
func Decide(command, dir string, extra func(root string) []Cover) *Denial {
	parsed := Parse(command, dir)
	d := mutationLoop(parsed)
	if d == nil {
		d = duplicate(parsed, extra)
	}
	if d != nil {
		d.Reason = parsed.Reason
	}
	return d
}

func duplicate(parsed Command, extra func(root string) []Cover) *Denial {
	ci, others := map[string][]Cover{}, map[string][]Cover{}
	for _, r := range parsed.Runs {
		root := RepoRoot(r.Dir)
		if root == "" || r.Filtered || r.Special || r.small() {
			continue
		}
		if _, read := ci[root]; !read {
			ci[root] = CI(root)
		}
		cover := covering(ci[root], r)
		if cover == nil && extra != nil {
			if _, read := others[root]; !read {
				others[root] = extra(root)
			}
			cover = covering(others[root], r)
		}
		if cover != nil {
			return &Denial{Run: r, Source: cover.Source, Root: root}
		}
	}
	return nil
}

func covering(covers []Cover, r Run) *Cover {
	if i := slices.IndexFunc(covers, func(c Cover) bool { return c.covers(r) }); i >= 0 {
		return &covers[i]
	}
	return nil
}

// small reports whether every pattern a go run names holds fewer than
// SmallTests test functions. Other tools give no cheap count, so they are not.
func (local Run) small() bool {
	if local.Tool != "go" {
		return false
	}
	tags := slices.Clone(local.Tags)
	if local.Race {
		tags = append(tags, "race")
	}
	return !slices.ContainsFunc(local.Targets, func(t Target) bool {
		return t.Unknown || t.Dir == "" || countTests(t, SmallTests, tags) >= SmallTests
	})
}

var testFunc = regexp.MustCompile(`(?m)^func Test(?:[^a-z\s(][^\s(]*)?\(`)

// countTests counts the test functions a target runs with tags, stopping at
// limit.
func countTests(t Target, limit int, tags []string) int {
	count := 0
	platform := build.Default
	platform.BuildTags = tags
	_ = filepath.WalkDir(t.Dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if path != t.Dir && (!t.Recursive || name == "testdata" || name == "vendor" || name == "node_modules" ||
				strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") || !d.Type().IsRegular() {
			return nil
		}
		if data, err := os.ReadFile(path); err == nil && bytes.Contains(data, []byte("func Test")) {
			if match, err := platform.MatchFile(filepath.Dir(path), d.Name()); err != nil || !match {
				return nil
			}
			for _, m := range testFunc.FindAll(data, -1) {
				if !bytes.Equal(m, []byte("func TestMain(")) {
					count++
				}
			}
		}
		if count >= limit {
			return fs.SkipAll
		}
		return nil
	})
	return count
}

// mutationWord is mut, mutant, mutation or mutate as a word of its own, not
// as part of an identifier such as mutation_cards.
var mutationWord = regexp.MustCompile(`(?i)(^|[^a-z0-9_])mut(ant|ation|ate|ated)?s?[0-9]*([^a-z0-9_-]|$)`)

// loopWrites is a redirection into a go file after a loop starts, which the
// lexer drops from the words.
var loopWrites = regexp.MustCompile(`(?s)\bdo\b[^\n]*?>\s*"?([^\s;|&"]*\.go)\b`)

// goSource reports whether word names a go file that is not a test: putting
// the same test on two versions of the code is a comparison, not a mutation.
func goSource(word string) bool {
	return strings.HasSuffix(word, ".go") && !strings.HasSuffix(word, "_test.go")
}

// mutationLoop recognises a hand-written mutation check of go code: a loop
// that changes source and runs go test each time, or a helper called for
// each mutant. The word alone is not enough (a package may be named mutate),
// and neither is a loop without a change to source (a flaky test repeated).
func mutationLoop(c Command) *Denial {
	word := mutationWord.MatchString(c.Text)
	writes := slices.ContainsFunc(loopWrites.FindAllStringSubmatch(c.Text, -1), func(m []string) bool { return goSource(m[1]) })
	i := slices.IndexFunc(c.Runs, func(r Run) bool {
		if r.Tool != "go" {
			return false
		}
		if r.InLoop && (writes || c.loopGoEdits > 0 || (word && (r.overlay || c.loopEdits > 0))) {
			return true
		}
		return word && c.mutantCalls >= mutantCalls && (r.overlay || c.edits > 0)
	})
	if i < 0 {
		return nil
	}
	return &Denial{Run: c.Runs[i], Mutation: true, Root: RepoRoot(c.Runs[i].Dir)}
}
