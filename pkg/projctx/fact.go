// Package projctx discovers and keeps project context facts: claims that
// change what an agent does in this project, each with the evidence it was
// found from and, where one exists, a check that proves it again. `auto
// context scan` reads the repository and its CI, `auto context probe` runs
// the local verification once; both only propose. A person approves a
// proposal, or its check passing admits it.
package projctx

import (
	"bytes"
	"errors"
	"fmt"
	"os"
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
)

// How a fact was admitted.
const (
	AdmittedByPerson = "person"
	AdmittedByCheck  = "check"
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
	// CheckFailed marks a proposal whose check ran and failed.
	CheckFailed string `yaml:"-" json:"check_failed,omitempty"`
}

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,79}$`)

// ValidID reports whether id can name a fact file.
func ValidID(id string) bool { return validID.MatchString(id) }

var slugRun = regexp.MustCompile(`[^a-z0-9]+`)

// Slug turns parts into an id: lower case, runs of other characters
// collapsed to one dash, at most 80 characters.
func Slug(parts ...string) string {
	s := strings.Trim(slugRun.ReplaceAllString(strings.ToLower(strings.Join(parts, "-")), "-"), "-")
	if len(s) > 80 {
		s = strings.TrimRight(s[:80], "-")
	}
	return s
}

// Classify decides a fact's scope from its evidence, in code: evidence
// from the shell environment, a locally installed tool, or an absolute
// path under the home directory makes it a machine fact. Everything else
// is the repository's.
func Classify(f Fact, home string) Scope {
	home = strings.TrimRight(home, `/\`)
	for _, e := range f.Evidence {
		if strings.HasPrefix(e, EvidenceEnv) || strings.HasPrefix(e, EvidenceTool) {
			return ScopeMachine
		}
		if len(home) > 1 && strings.Contains(e, home+string(os.PathSeparator)) {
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
	return f, nil
}
