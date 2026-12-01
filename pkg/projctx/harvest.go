package projctx

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"gopkg.in/yaml.v3"
)

// HarvestParams configure a harvest of session incidents.
type HarvestParams struct {
	// Session names the session the incidents came from; a stop-block
	// cause counts once per session.
	Session string
	Local   []string
	Now     time.Time
	// DryRun returns the proposals without recording them.
	DryRun bool
}

// HarvestResult says what a harvest proposed and what it left out, and why.
type HarvestResult struct {
	Proposed RecordResult `json:"proposed"`
	// Skipped counts incidents that are not repository facts, by reason.
	Skipped map[string]int `json:"skipped,omitempty"`
}

func (h *HarvestResult) skip(reason string) {
	if h.Skipped == nil {
		h.Skipped = map[string]int{}
	}
	h.Skipped[reason]++
}

// HarvestIncidents turns a session's memory writes and Stop blocks into
// proposals. Nothing is admitted: a person approves a harvested fact, as
// with any other. No model is asked; the rules are in code.
func (s Store) HarvestIncidents(incidents []harnessfb.Incident, p HarvestParams) (HarvestResult, error) {
	var res HarvestResult
	bySource := map[Source][]Fact{}
	for _, in := range incidents {
		var f Fact
		var reason string
		switch in.Kind {
		case harnessfb.IncidentMemory:
			f, reason = memoryFact(s.Root, in, p.Local)
		case harnessfb.IncidentStopBlock:
			f, reason = s.blockFact(in, p.Session)
		default:
			reason = "unknown incident"
		}
		if reason != "" {
			res.skip(reason)
			continue
		}
		src := SourceMemory
		if in.Kind == harnessfb.IncidentStopBlock {
			src = SourceStopBlock
		}
		f.Source, f.ObservedAt = src, in.At.UTC()
		if Classify(f, p.Local) == ScopeMachine {
			res.skip("machine-specific")
			continue
		}
		bySource[src] = latestByID(bySource[src], f)
	}
	res.Proposed = RecordResult{Recorded: []Fact{}}
	for _, src := range []Source{SourceMemory, SourceStopBlock} {
		if len(bySource[src]) == 0 {
			continue
		}
		if p.DryRun {
			for _, f := range bySource[src] {
				res.Proposed.Recorded = append(res.Proposed.Recorded, f.Labelled())
			}
			continue
		}
		rec, err := s.Record(bySource[src], src, RecordParams{RunID: p.Session, Local: p.Local, Now: p.Now})
		if err != nil {
			return res, err
		}
		res.Proposed.Recorded = append(res.Proposed.Recorded, rec.Recorded...)
		res.Proposed.Known = append(res.Proposed.Known, rec.Known...)
		res.Proposed.Rejected = append(res.Proposed.Rejected, rec.Rejected...)
	}
	return res, nil
}

// latestByID adds f, replacing an earlier fact with its id: a memory file
// written twice, or one cause blocking twice, is one proposal, as last seen.
func latestByID(facts []Fact, f Fact) []Fact {
	for i := range facts {
		if facts[i].ID == f.ID {
			facts[i] = f
			return facts
		}
	}
	return append(facts, f)
}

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
	pathMention  = regexp.MustCompile(`[A-Za-z0-9_.@~-]*/(?:[A-Za-z0-9_.@-]+/?)*|[A-Za-z0-9_-]+\.(?:go|mod|ts|tsx|js|mjs|py|rs|sh|ya?ml|json|toml|md)\b`)
	absolutePath = regexp.MustCompile(`(^|[\s(\x60'"])(/[A-Za-z0-9_.-]+){2,}`)
)

// memoryFact reads one memory write. It becomes a proposal only when its
// type can hold a repository fact and its body names a path that exists in
// the repository; a memory that names an absolute path outside it is about
// a machine. The reason a memory is left out is returned instead.
func memoryFact(root string, in harnessfb.Incident, local []string) (Fact, string) {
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
	if m := absolutePath.FindString(body + "\n" + h.Description); m != "" && !strings.Contains(m, root) {
		return Fact{}, "machine-specific"
	}
	named := repoPaths(root, body+"\n"+h.Description)
	if len(named) == 0 {
		return Fact{}, "names nothing in this repository"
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

// repoPaths are the paths text names that exist in the repository, as
// repository-relative paths. A path written from a parent directory
// ("<repo>/pkg/x") counts too.
func repoPaths(root, text string) []string {
	base := filepath.Base(root)
	var out []string
	for _, m := range pathMention.FindAllString(text, -1) {
		rel := strings.TrimSuffix(strings.TrimPrefix(m, "./"), "/")
		rel = strings.TrimPrefix(rel, base+"/")
		if rel == "" || strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, "..") || strings.HasPrefix(rel, "~") {
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && !slices.Contains(out, rel) {
			out = append(out, rel)
		}
	}
	return out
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
