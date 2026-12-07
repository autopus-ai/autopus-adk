// Package sessionlog indexes the session transcripts that coding agents keep
// on disk (Claude Code, Codex, omp) and searches them. Text is redacted
// before it is stored, so the index never holds a credential the scanner
// recognizes.
package sessionlog

import (
	"encoding/json"
	"strings"

	"github.com/insajin/autopus-adk/pkg/detect"
)

// Source names the agent that wrote a transcript, by its provider name.
type Source string

const (
	Claude Source = detect.ProviderClaude
	Codex  Source = detect.ProviderCodex
	OMP    Source = detect.ProviderOMP
)

// Sources lists every source in display order.
var Sources = []Source{Claude, Codex, OMP}

// ParseSource accepts a source name, case-insensitively.
func ParseSource(name string) (Source, bool) {
	for _, s := range Sources {
		if strings.EqualFold(name, string(s)) {
			return s, true
		}
	}
	return "", false
}

// Entry kinds.
const (
	KindUser       = "user"
	KindAssistant  = "assistant"
	KindTool       = "tool"
	KindToolResult = "tool_result"
)

// maxPart bounds the text kept from one tool call or tool result: tool
// output is most of a transcript's bytes and least of what is searched for.
// Measured on 7 GB of Claude Code transcripts, tool results and tool inputs
// were 90% of the indexed text.
const maxPart = 600

// Entry is the searchable text of one transcript line.
type Entry struct {
	Kind string
	TS   string
	Text string
}

// lineMeta is what a line says about its session.
type lineMeta struct {
	SessionID string
	Cwd       string
}

// parseLine turns one transcript line into entries. Lines it does not know
// (metadata, reasoning, token counts) yield nothing.
func parseLine(src Source, line []byte) ([]Entry, lineMeta) {
	switch src {
	case Claude:
		return parseClaude(line)
	case Codex:
		return parseCodex(line)
	case OMP:
		return parseOMP(line)
	}
	return nil, lineMeta{}
}

type claudeLine struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	SessionID string `json:"sessionId"`
	Cwd       string `json:"cwd"`
	Message   struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type claudePart struct {
	Type    string          `json:"type"`
	Text    string          `json:"text"`
	Name    string          `json:"name"`
	Input   json.RawMessage `json:"input"`
	Content json.RawMessage `json:"content"`
}

func parseClaude(line []byte) ([]Entry, lineMeta) {
	var l claudeLine
	if json.Unmarshal(line, &l) != nil || (l.Type != "user" && l.Type != "assistant") {
		return nil, lineMeta{}
	}
	meta := lineMeta{SessionID: l.SessionID, Cwd: l.Cwd}
	var plain string
	if json.Unmarshal(l.Message.Content, &plain) == nil {
		return []Entry{{Kind: l.Type, TS: l.Timestamp, Text: plain}}, meta
	}
	var parts []claudePart
	if json.Unmarshal(l.Message.Content, &parts) != nil {
		return nil, meta
	}
	var out []Entry
	for _, p := range parts {
		switch p.Type {
		case "text":
			out = append(out, Entry{Kind: l.Type, TS: l.Timestamp, Text: p.Text})
		case "tool_use":
			out = append(out, Entry{Kind: KindTool, TS: l.Timestamp, Text: p.Name + " " + toolInput(p.Input)})
		case "tool_result":
			out = append(out, Entry{Kind: KindToolResult, TS: l.Timestamp, Text: clip(rawText(p.Content))})
		}
	}
	return out, meta
}

type codexLine struct {
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	Payload   struct {
		Type      string          `json:"type"`
		Role      string          `json:"role"`
		ID        string          `json:"id"`
		Cwd       string          `json:"cwd"`
		Name      string          `json:"name"`
		Arguments string          `json:"arguments"`
		Input     string          `json:"input"`
		Output    json.RawMessage `json:"output"`
		Content   []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"payload"`
}

func parseCodex(line []byte) ([]Entry, lineMeta) {
	var l codexLine
	if json.Unmarshal(line, &l) != nil {
		return nil, lineMeta{}
	}
	p := l.Payload
	if l.Type == "session_meta" {
		return nil, lineMeta{SessionID: p.ID, Cwd: p.Cwd}
	}
	if l.Type != "response_item" {
		return nil, lineMeta{}
	}
	switch p.Type {
	case "message":
		if p.Role != "user" && p.Role != "assistant" {
			return nil, lineMeta{}
		}
		var texts []string
		for _, c := range p.Content {
			texts = append(texts, c.Text)
		}
		return []Entry{{Kind: p.Role, TS: l.Timestamp, Text: strings.Join(texts, "\n")}}, lineMeta{}
	case "function_call", "custom_tool_call":
		text := p.Name + " " + clip(patchPaths(p.Input))
		if p.Arguments != "" {
			text = p.Name + " " + toolInput(json.RawMessage(p.Arguments))
		}
		return []Entry{{Kind: KindTool, TS: l.Timestamp, Text: text}}, lineMeta{}
	case "function_call_output", "custom_tool_call_output":
		return []Entry{{Kind: KindToolResult, TS: l.Timestamp, Text: clip(rawText(p.Output))}}, lineMeta{}
	}
	return nil, lineMeta{}
}

type ompLine struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	Cwd       string `json:"cwd"`
	Timestamp string `json:"timestamp"`
	Message   struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type ompPart struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func parseOMP(line []byte) ([]Entry, lineMeta) {
	var l ompLine
	if json.Unmarshal(line, &l) != nil {
		return nil, lineMeta{}
	}
	if l.Type == "session" {
		return nil, lineMeta{SessionID: l.ID, Cwd: l.Cwd}
	}
	if l.Type != "message" {
		return nil, lineMeta{}
	}
	kind := map[string]string{"user": KindUser, "assistant": KindAssistant, "toolResult": KindToolResult}[l.Message.Role]
	if kind == "" {
		return nil, lineMeta{}
	}
	var parts []ompPart
	var plain string
	if json.Unmarshal(l.Message.Content, &plain) == nil { // task transcripts write a plain string
		parts = []ompPart{{Type: "text", Text: plain}}
	} else if json.Unmarshal(l.Message.Content, &parts) != nil {
		return nil, lineMeta{}
	}
	var out []Entry
	for _, c := range parts {
		switch {
		case c.Type == "text" && kind == KindToolResult:
			out = append(out, Entry{Kind: kind, TS: l.Timestamp, Text: clip(c.Text)})
		case c.Type == "text":
			out = append(out, Entry{Kind: kind, TS: l.Timestamp, Text: c.Text})
		case c.Type == "toolCall":
			out = append(out, Entry{Kind: KindTool, TS: l.Timestamp, Text: c.Name + " " + toolInput(c.Arguments)})
		}
	}
	return out, lineMeta{}
}

// toolInputKeys are the short fields of a tool call worth finding later.
// A file's content (Write, Edit) is not one: the file itself is the record.
var toolInputKeys = []string{"command", "cmd", "file_path", "path", "pattern", "url", "query", "description", "prompt", "skill", "to", "message"}

// toolInput renders a tool call's input as its short fields, a shell
// command first.
func toolInput(raw json.RawMessage) string {
	var in map[string]any
	if json.Unmarshal(raw, &in) != nil {
		return clip(string(raw))
	}
	var parts []string
	for _, k := range toolInputKeys {
		switch v := in[k].(type) {
		case string:
			if v != "" {
				parts = append(parts, v)
			}
		case []any: // Codex shell: {"command": ["bash", "-lc", "..."]}
			for _, item := range v {
				if str, ok := item.(string); ok {
					parts = append(parts, str)
				}
			}
		}
	}
	return clip(strings.Join(parts, " "))
}

// rawText reads a tool result that is either a string or a list of text
// parts.
func rawText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) == nil {
		texts := make([]string, 0, len(parts))
		for _, p := range parts {
			texts = append(texts, p.Text)
		}
		return strings.Join(texts, "\n")
	}
	return string(raw)
}

// clip bounds the raw text of a tool part before redaction to twice what is
// kept, so the redactor sees a whole credential that straddles the final cut
// (finalClip then drops it with the cut word).
func clip(s string) string { return cutAt(s, 2*maxPart) }

// finalClip keeps the first maxPart bytes of redacted text and drops a word
// the cut went through: a cut credential could be too short to recognize.
func finalClip(s string) string {
	if len(s) <= maxPart {
		return s
	}
	out := cutAt(s, maxPart)
	if i := strings.LastIndexAny(out, " \t\n"); i >= 0 {
		out = out[:i]
	} else {
		out = ""
	}
	return out
}

// cutAt keeps the first n bytes of s, cut at a rune boundary.
func cutAt(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func utf8RuneStart(b byte) bool { return b&0xC0 != 0x80 }

// patchPaths reduces an apply_patch body to the files it touches: like a
// Write or Edit, the content is in the file, not in the index.
func patchPaths(input string) string {
	if !strings.Contains(input, "*** Begin Patch") {
		return input
	}
	var paths []string
	for _, line := range strings.Split(input, "\n") {
		for _, head := range []string{"*** Add File: ", "*** Update File: ", "*** Delete File: ", "*** Move to: "} {
			if rest, ok := strings.CutPrefix(line, head); ok {
				paths = append(paths, strings.TrimSpace(rest))
			}
		}
	}
	return strings.Join(paths, " ")
}
