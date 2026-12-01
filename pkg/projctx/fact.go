// Package projctx discovers and keeps project context facts: claims that
// change what an agent does in this project, each with the evidence it was
// found from and, where one exists, a check that proves it again. `auto
// context scan` reads the repository and its CI, `auto context probe` runs
// the local verification once; both only propose. A person approves a
// proposal, or its check passing admits it.
package projctx

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Scope says who a fact is true for.
type Scope string

const (
	// ScopeRepo is true for anyone with the repository; it is committed.
	ScopeRepo Scope = "repo"
	// ScopeMachine is true on this machine only; it never leaves it.
	ScopeMachine Scope = "machine"
)

// Source says how a fact was found.
type Source string

const (
	SourceScan   Source = "scan"
	SourceProbe  Source = "probe"
	SourcePerson Source = "person"
	// Harvested: written where an incident's cost was paid.
	SourceMemory    Source = "memory"     // a Claude Code auto memory write
	SourceStopBlock Source = "stop-block" // a Stop hook block
	SourceCI        Source = "ci-failure" // recurring remote CI failures
)

// How a fact was admitted: a person approved it, a later probe run saw it
// again, or its cmd: check passed (run only with --allow-cmd).
const (
	AdmittedByPerson = "person"
	AdmittedByProbe  = "probe-reobserved"
	AdmittedByCmd    = "cmd-check"
)

// Evidence prefixes that tie a fact to this machine: the shell's
// environment and a locally installed tool.
const (
	EvidenceEnv  = "env: "
	EvidenceTool = "tool: "
)

// Fact is one claim with its evidence.
type Fact struct {
	ID    string `yaml:"id" json:"id"`
	Claim string `yaml:"claim" json:"claim"`
	Scope Scope  `yaml:"scope" json:"scope"`
	// Source is scan, probe or person.
	Source Source `yaml:"source" json:"source"`
	// Evidence is where the claim was read (file:line) or what was
	// observed (an output line, a measured duration, an env variable).
	Evidence []string `yaml:"evidence" json:"evidence"`
	// Check re-proves the claim: scan:<detector>, skip:<package>,
	// env:<NAME> or cmd:<shell command>. Empty when only dated evidence
	// backs it.
	Check      string    `yaml:"check,omitempty" json:"check,omitempty"`
	ObservedAt time.Time `yaml:"observed_at" json:"observed_at"`
	Admitted   string    `yaml:"admitted,omitempty" json:"admitted,omitempty"`
	// Rung is the highest rung of the ladder the fact can reach
	// (eliminate, enforce, inform) and How what to change to reach it;
	// Ladder decides both from the fact's kind.
	Rung Rung   `yaml:"rung,omitempty" json:"rung,omitempty"`
	How  string `yaml:"how,omitempty" json:"how,omitempty"`
	// CheckFailed marks a proposal whose check ran and failed.
	CheckFailed string `yaml:"-" json:"check_failed,omitempty"`
	// Runs are the probe runs that observed a pending proposal; a second,
	// separate run admits it.
	Runs []string `yaml:"-" json:"runs,omitempty"`
	// Worktree is the work tree whose run proposed it; a later scan there
	// drops it when it is no longer found.
	Worktree string `yaml:"-" json:"worktree,omitempty"`
}

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,79}$`)

// ValidID reports whether id can name a fact file.
func ValidID(id string) bool { return validID.MatchString(id) }

var slugRun = regexp.MustCompile(`[^a-z0-9]+`)

// Slug turns parts into an id: lower case, runs of other characters
// collapsed to one dash. One longer than 80 characters keeps its start and
// a hash of the whole, so two long ids that share a start stay apart.
func Slug(parts ...string) string {
	s := strings.Trim(slugRun.ReplaceAllString(strings.ToLower(strings.Join(parts, "-")), "-"), "-")
	if len(s) > 80 {
		s = strings.TrimRight(s[:71], "-") + "-" + shortHash(s)
	}
	return s
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:4])
}

// uniqueIDs gives facts that share an id but say different things an id
// of their own (the id plus a hash of the claim and first evidence):
// "./render-html" and "./render/html" slug the same.
func uniqueIDs(facts []Fact) []Fact {
	count := map[string]int{}
	for _, f := range facts {
		count[f.ID]++
	}
	for i, f := range facts {
		if count[f.ID] > 1 {
			key := f.Claim
			if len(f.Evidence) > 0 {
				key += "\x00" + f.Evidence[0]
			}
			facts[i].ID = strings.TrimRight(f.ID[:min(len(f.ID), 71)], "-") + "-" + shortHash(key)
		}
	}
	return facts
}

// MachinePaths are the paths that only mean something on this machine: the
// home and temporary directories, the work tree's absolute path and the
// running binary.
func MachinePaths(root string) []string {
	var out []string
	home, _ := os.UserHomeDir()
	exe, _ := os.Executable()
	for _, p := range []string{home, os.TempDir(), root, exe} {
		if p = strings.TrimRight(p, `/\`); len(p) > 1 {
			out = append(out, p)
			if real, err := filepath.EvalSymlinks(p); err == nil && real != p {
				out = append(out, real)
			}
		}
	}
	return out
}

// Classify decides a fact's scope in code: evidence from the shell
// environment or a locally installed tool, or a claim or evidence that
// names one of the machine's own paths (MachinePaths), makes it a machine
// fact. Everything else is the repository's.
func Classify(f Fact, local []string) Scope {
	for _, e := range f.Evidence {
		if strings.HasPrefix(e, EvidenceEnv) || strings.HasPrefix(e, EvidenceTool) {
			return ScopeMachine
		}
	}
	text := f.Claim + "\n" + strings.Join(f.Evidence, "\n")
	for _, p := range local {
		if p != "" && strings.Contains(text, p) {
			return ScopeMachine
		}
	}
	if f.Scope == ScopeMachine {
		return ScopeMachine // a detector that knows better keeps it local
	}
	return ScopeRepo
}

const frontmatterSep = "---\n"

// Marshal renders a fact file: frontmatter, then the claim and evidence as
// prose for a reader.
func (f Fact) Marshal() ([]byte, error) {
	head, err := yaml.Marshal(f)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(frontmatterSep)
	b.Write(head)
	b.WriteString(frontmatterSep + "\n")
	fmt.Fprintf(&b, "%s\n\nEvidence:\n", f.Claim)
	for _, e := range f.Evidence {
		fmt.Fprintf(&b, "- %s\n", e)
	}
	if f.Check != "" {
		fmt.Fprintf(&b, "\nCheck: `%s` (`auto context check` runs it)\n", f.Check)
	}
	if f.Rung != "" {
		fmt.Fprintf(&b, "\nLadder: can move up to %s — %s\n", f.Rung, f.How)
	}
	return b.Bytes(), nil
}

// ErrNotFact means a file has no fact frontmatter.
var ErrNotFact = errors.New("not a context fact")

// ParseFact reads a fact file written by Marshal.
func ParseFact(data []byte) (Fact, error) {
	var f Fact
	rest, ok := bytes.CutPrefix(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")), []byte(frontmatterSep))
	if !ok {
		return f, ErrNotFact
	}
	head, _, ok := bytes.Cut(rest, []byte("\n"+frontmatterSep))
	if !ok {
		return f, ErrNotFact
	}
	if err := yaml.Unmarshal(head, &f); err != nil {
		return f, err
	}
	if !ValidID(f.ID) || strings.TrimSpace(f.Claim) == "" {
		return f, ErrNotFact
	}
	return f.Labelled(), nil
}
