package projctx

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Repo is what the detectors read: the CI workflows, the root Makefile,
// go.mod, and the Go sources. Prose (README, docs) is never read: a
// description is not a fact.
type Repo struct {
	Root  string
	CI    CI
	HasCI bool
	// OtherCI names CI configuration found that scan does not read yet.
	OtherCI []string
	Make    *Makefile
	// GoMod is every go.mod's text, joined: a module may sit below the root.
	GoMod string
	// GoFiles are the repository's .go files, slash-separated and relative.
	GoFiles []string
	cmds    []Command
	texts   map[string]string
}

// maxGoFiles bounds the walk on a very large repository.
const maxGoFiles = 50000

// maxSourceBytes bounds one file read by a detector.
const maxSourceBytes = 1 << 20

var otherCIFiles = []string{".gitlab-ci.yml", ".circleci/config.yml", "Jenkinsfile", "azure-pipelines.yml",
	".travis.yml", "bitbucket-pipelines.yml", ".buildkite/pipeline.yml"}

// LoadRepo reads root for the detectors.
func LoadRepo(root string) *Repo {
	r := &Repo{Root: root, texts: map[string]string{}}
	r.CI, r.HasCI = loadCI(root)
	for _, f := range otherCIFiles {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(f))); err == nil {
			r.OtherCI = append(r.OtherCI, f)
		}
	}
	if text, ok := r.Read("Makefile"); ok {
		r.Make = parseMakefile("Makefile", text)
	}
	var mods []string
	r.GoFiles, mods = walkGoFiles(root)
	for _, m := range mods {
		text, _ := r.Read(m)
		r.GoMod += text + "\n"
	}
	r.cmds = r.commands()
	return r
}

func walkGoFiles(root string) (files, mods []string) {
	var out []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		switch {
		case !d.Type().IsRegular():
		case strings.HasSuffix(name, ".go"):
			out = append(out, filepath.ToSlash(rel))
		case name == "go.mod":
			mods = append(mods, filepath.ToSlash(rel))
		}
		if len(out) >= maxGoFiles {
			return filepath.SkipAll
		}
		return nil
	})
	return out, mods
}

// Read returns a repository file's text (cached), refusing a large or
// non-regular one.
func (r *Repo) Read(rel string) (string, bool) {
	if t, ok := r.texts[rel]; ok {
		return t, true
	}
	p := filepath.Join(r.Root, filepath.FromSlash(rel))
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxSourceBytes {
		return "", false
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return "", false
	}
	r.texts[rel] = string(data)
	return string(data), true
}

// TestFiles are the _test.go files.
func (r *Repo) TestFiles() []string {
	var out []string
	for _, f := range r.GoFiles {
		if strings.HasSuffix(f, "_test.go") {
			out = append(out, f)
		}
	}
	return out
}

// LineMatch is one regexp match in a file: its location and submatches.
type LineMatch struct {
	Loc    Loc
	Groups []string
}

// Grep finds re in each file, with line numbers.
func (r *Repo) Grep(files []string, re *regexp.Regexp) []LineMatch {
	var out []LineMatch
	for _, f := range files {
		text, ok := r.Read(f)
		if !ok {
			continue
		}
		for i, line := range strings.Split(text, "\n") {
			for _, m := range re.FindAllStringSubmatch(line, -1) {
				out = append(out, LineMatch{Loc: Loc{f, i + 1}, Groups: m})
			}
		}
	}
	return out
}

// pkgDir is the ./dir package pattern of a file.
func pkgDir(file string) string {
	if d := path.Dir(file); d != "." {
		return "./" + d
	}
	return "."
}

func itoa(n int) string { return strconv.Itoa(n) }

// shellWords splits a shell line into words, honouring quotes. Operators
// (&&, ||, ;, |) become words of their own.
func shellWords(s string) []string {
	var words []string
	var cur strings.Builder
	var quote rune
	flush := func() {
		if cur.Len() > 0 {
			words = append(words, cur.String())
			cur.Reset()
		}
	}
	for i, c := range s {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteRune(c)
			}
		case c == '"' || c == '\'':
			quote = c
		case c == ' ' || c == '\t':
			flush()
		case c == ';' || c == '|' || c == '&' || c == '(' || c == ')':
			flush()
			if !(i > 0 && (c == '|' || c == '&') && rune(s[i-1]) == c) {
				words = append(words, string(c))
			}
		default:
			cur.WriteRune(c)
		}
	}
	flush()
	return words
}

func isOperator(w string) bool { return strings.ContainsAny(w, ";|&()") && len(w) == 1 }

// limit keeps the first n items of a list for a claim or evidence.
func limit(items []string, n int) []string {
	if len(items) > n {
		return append(items[:n:n], "+"+itoa(len(items)-n)+" more")
	}
	return items
}
