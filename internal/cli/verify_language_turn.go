package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
)

// turnTranscriptTail bounds how much of the transcript the language check
// reads: a turn's replies sit at the end of a file that can grow to
// hundreds of megabytes over a long session.
const turnTranscriptTail = 8 << 20

// stopHookFeedbackPrefix starts the meta entry Claude Code writes when a Stop
// hook blocks and feeds its reason back to the session.
const stopHookFeedbackPrefix = "Stop hook feedback:"

type transcriptEntry struct {
	UUID        string `json:"uuid"`
	Type        string `json:"type"`
	IsMeta      bool   `json:"isMeta"`
	IsSidechain bool   `json:"isSidechain"`
	Message     struct {
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type transcriptPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// turnReplies returns the text the assistant wrote to the user in the
// current turn, oldest first: every text block after the last prompt, so
// progress notes between tool calls are checked as well as the final reply.
// A missing or unreadable transcript yields nil.
func turnReplies(path string) []string { return turnRepliesTail(path, turnTranscriptTail) }

// turnRepliesTail is turnReplies over the last tail bytes of the file.
func turnRepliesTail(path string, tail int64) []string {
	return turnRepliesIn(transcriptTail(path, tail), false)
}

// turnRepliesIn is turnReplies over transcript lines. sidechain keeps
// sidechain entries, which is all an agent's own transcript holds.
func turnRepliesIn(lines [][]byte, sidechain bool) []string {
	var replies []string
	for i := len(lines) - 1; i >= 0; i-- {
		var entry transcriptEntry
		if json.Unmarshal(lines[i], &entry) != nil || entry.IsSidechain && !sidechain {
			continue
		}
		texts, prompt := entryTexts(entry)
		if prompt {
			break
		}
		// A "<synthetic>" assistant entry is Claude Code's own notice (an
		// API error), not something the agent wrote.
		if entry.Type == "assistant" && entry.Message.Model != "<synthetic>" {
			replies = append(texts, replies...)
		}
	}
	return replies
}

// transcriptTail returns the whole lines in the last tail bytes of a
// transcript. A missing or unreadable file yields nil.
func transcriptTail(path string, tail int64) [][]byte {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil
	}
	offset := max(info.Size()-tail, 0)
	data, err := io.ReadAll(io.NewSectionReader(f, offset, info.Size()-offset))
	if err != nil {
		return nil
	}
	lines := bytes.Split(data, []byte("\n"))
	if offset > 0 && len(lines) > 0 {
		lines = lines[1:] // the first line was cut by the offset
	}
	return lines
}

// entryTexts returns an assistant entry's text blocks, and reports whether a
// user entry is a prompt (typed text or a notification) rather than a tool
// result or an injected meta message.
func entryTexts(entry transcriptEntry) (texts []string, prompt bool) {
	var plain string
	if json.Unmarshal(entry.Message.Content, &plain) == nil {
		// A Stop hook's feedback is a meta entry, but the reply to it starts
		// a new round: without this boundary a note the session already
		// explained stays in range and blocks every later stop.
		return nil, entry.Type == "user" && (!entry.IsMeta || strings.HasPrefix(plain, stopHookFeedbackPrefix))
	}
	var parts []transcriptPart
	if json.Unmarshal(entry.Message.Content, &parts) != nil {
		return nil, false
	}
	for _, part := range parts {
		if part.Type != "text" {
			continue
		}
		if entry.Type == "user" {
			return nil, !entry.IsMeta
		}
		texts = append(texts, part.Text)
	}
	return texts, false
}
