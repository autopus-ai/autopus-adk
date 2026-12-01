package harnessfb

import (
	"path"
	"regexp"
	"time"
)

// Incident is a moment in a session where a cost was paid and a project
// fact may have been learned: the agent wrote a Claude Code memory file, or
// a Stop hook blocked the stop. Observe collects the incidents of the bytes
// it read; they are not persisted, since the offset already keeps each one
// from being read twice.
type Incident struct {
	Kind string    `json:"kind"` // memory | stop-block
	At   time.Time `json:"at"`
	// Path and Content are a memory write: the file, and what a Write put
	// in it (empty for an edit, whose result is the file on disk).
	Path    string `json:"path,omitempty"`
	Content string `json:"content,omitempty"`
	// Command, Reason and BlockKind are a Stop block.
	Command   string `json:"command,omitempty"`
	Reason    string `json:"reason,omitempty"`
	BlockKind string `json:"block_kind,omitempty"`
}

// Incident kinds.
const (
	IncidentMemory    = "memory"
	IncidentStopBlock = "stop-block"
)

// maxIncidents bounds what one read collects; maxIncidentBytes one text.
const (
	maxIncidents     = 200
	maxIncidentBytes = 64 << 10
)

// memoryFile matches a Claude Code auto memory file:
// <config dir>/projects/<project>/memory/<name>.md, the index excluded.
var memoryFile = regexp.MustCompile(`/projects/[^/]+/memory/[^/]+\.md$`)

// IsMemoryFile reports a Claude Code auto memory file other than its index.
func IsMemoryFile(p string) bool {
	return memoryFile.MatchString(p) && path.Base(p) != "MEMORY.md"
}

func (s *Session) addIncident(in Incident) {
	if len(s.Incidents) >= maxIncidents {
		return
	}
	if len(in.Content) > maxIncidentBytes {
		in.Content = in.Content[:maxIncidentBytes]
	}
	if len(in.Reason) > maxIncidentBytes {
		in.Reason = in.Reason[:maxIncidentBytes]
	}
	s.Incidents = append(s.Incidents, in)
}

// memoryWrite records a Write or Edit of a memory file.
func (s *Session) memoryWrite(tool string, in toolInput, at time.Time) {
	switch tool {
	case "Write", "Edit", "MultiEdit":
	default:
		return
	}
	if !IsMemoryFile(in.FilePath) {
		return
	}
	content := ""
	if tool == "Write" {
		content = in.Content
	}
	s.addIncident(Incident{Kind: IncidentMemory, At: at, Path: in.FilePath, Content: content})
}
