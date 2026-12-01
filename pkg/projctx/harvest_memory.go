package projctx

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/techstack"
)

// memoryHeader is the frontmatter of a Claude Code memory file; the type
// may sit at the top level or under metadata.
type memoryHeader struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Type        string `yaml:"type"`
	Metadata    struct {
		Type string `yaml:"type"`
	} `yaml:"metadata"`
}

// repoTypes are the memory types that can hold a repository fact; user
// and feedback memories describe a person or how the agent works.
var repoTypes = map[string]bool{"project": true, "reference": true}

var (
	pathMention = regexp.MustCompile(`[A-Za-z0-9_.@-]*/(?:[A-Za-z0-9_.@-]+/?)*|[A-Za-z0-9_-]+\.(?:go|mod|ts|tsx|js|mjs|py|rs|sh|ya?ml|json|toml|md)\b`)
	// machinePath is an absolute path or one written from a home directory
	// or user profile; a URL's path is not one (it follows a colon).
	machinePath = regexp.MustCompile(`(?:^|[\s(\x60'"=])(/[A-Za-z0-9_.@-][^\s\x60'")]*|~/[^\s\x60'")]*|\$\{?HOME\}?[^\s\x60'")]*|%USERPROFILE%[^\s\x60'")]*)`)
)

// repoIdentity is how a memory names this repository: its name, its Go
// module paths, its absolute root; and the other repositories beside it.
type repoIdentity struct {
	root     string
	names    []string
	siblings []string
}

// identity reads this repository's names and its sibling repositories (the
// git repositories in the directory that holds its main work tree).
func (s Store) identity() *repoIdentity {
	main := s.Root
	if filepath.Base(s.Git) == ".git" {
		main = filepath.Dir(s.Git)
	}
	id := &repoIdentity{root: s.Root, names: []string{filepath.Base(main)}}
	for _, mod := range LoadRepo(s.Root).Modules {
		id.names = append(id.names, mod)
	}
	entries, _ := os.ReadDir(filepath.Dir(main))
	for _, e := range entries {
		p := filepath.Join(filepath.Dir(main), e.Name())
		if e.IsDir() && p != main {
			if _, err := os.Lstat(filepath.Join(p, ".git")); err == nil {
				id.siblings = append(id.siblings, e.Name())
			}
		}
	}
	return id
}

// memoryFact reads one memory write. It becomes a proposal only when its
// type can hold a repository fact, it names this repository specifically
// (a distinctive path in it, or its name), it names no other repository
// beside it, and it names no path outside the repository: such a path is
// about a machine. The reason a memory is left out is returned instead.
func memoryFact(id *repoIdentity, in harnessfb.Incident, local []string) (Fact, string) {
	text := in.Content
	if text == "" {
		data, ok := readBounded(in.Path)
		if !ok {
			return Fact{}, "memory file unreadable"
		}
		text = data
	}
	rest, ok := strings.CutPrefix(strings.ReplaceAll(text, "\r\n", "\n"), frontmatterSep)
	head, body, found := strings.Cut(rest, "\n"+frontmatterSep)
	var h memoryHeader
	if !ok || !found || yaml.Unmarshal([]byte(head), &h) != nil {
		return Fact{}, "memory without frontmatter"
	}
	typ := h.Type
	if typ == "" {
		typ = h.Metadata.Type
	}
	if !repoTypes[typ] {
		return Fact{}, "personal or workflow memory"
	}
	all := h.Description + "\n" + body
	for _, m := range machinePath.FindAllStringSubmatch(all, -1) {
		if p := m[1]; !strings.HasPrefix(p, id.root+"/") && p != id.root {
			return Fact{}, "machine-specific"
		}
	}
	if Classify(Fact{Claim: all}, local) == ScopeMachine {
		return Fact{}, "machine-specific"
	}
	named := repoPaths(id.root, all)
	ours := slices.ContainsFunc(id.names, func(n string) bool { return mentions(all, n) })
	if slices.ContainsFunc(id.siblings, func(n string) bool { return mentions(all, n) }) && !ours {
		return Fact{}, "about another repository"
	}
	if len(named) == 0 && !ours {
		return Fact{}, "names nothing distinctive in this repository"
	}
	claim := strings.TrimSpace(h.Description)
	if claim == "" {
		claim, _, _ = strings.Cut(strings.TrimSpace(body), ". ")
	}
	if r := []rune(claim); len(r) > 240 {
		claim = string(r[:240])
	}
	name := strings.TrimSuffix(path.Base(filepath.ToSlash(in.Path)), ".md")
	ev := append([]string{"memory: " + name + ".md written " + in.At.UTC().Format(time.RFC3339)}, limit(named, 3)...)
	return Fact{ID: Slug("memory", name), Claim: oneLine(claim), Evidence: ev}, ""
}

// mentions reports text naming name as a word or a path segment.
func mentions(text, name string) bool {
	return regexp.MustCompile(`(^|[^A-Za-z0-9_.-])` + regexp.QuoteMeta(name) + `($|[^A-Za-z0-9_-])`).MatchString(text)
}

// repoPaths are the distinctive paths text names that exist in the
// repository, as repository-relative paths: a path below the root, or a
// root entry that every project has (a manifest, a Makefile, a Markdown
// file) does not single this repository out. A path written from a parent
// directory ("<repo>/pkg/x") counts too.
func repoPaths(root, text string) []string {
	base := filepath.Base(root)
	var out []string
	for _, m := range pathMention.FindAllString(text, -1) {
		rel := strings.TrimSuffix(strings.TrimPrefix(m, "./"), "/")
		rel = strings.TrimPrefix(rel, base+"/")
		if rel == "" || strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, "..") || !distinctive(rel) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && !slices.Contains(out, rel) {
			out = append(out, rel)
		}
	}
	return out
}

func distinctive(rel string) bool {
	if strings.Contains(rel, "/") {
		return true
	}
	return !techstack.IsManifest(rel) && rel != "Makefile" && path.Ext(rel) != ".md"
}

// maxMemoryBytes bounds a memory file read from disk.
const maxMemoryBytes = 64 << 10

// readBounded reads a regular file (not a link) of at most maxMemoryBytes.
func readBounded(p string) (string, bool) {
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxMemoryBytes {
		return "", false
	}
	data, err := os.ReadFile(p)
	return string(data), err == nil
}
