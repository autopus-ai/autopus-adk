package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"time"
)

// transcriptView is what a transcript's tail says about its agent.
type transcriptView struct {
	modTime   time.Time
	lastKind  string // "user" or "assistant", "" when none was seen
	lastStop  string
	apiError  bool // the last reply is Claude Code's API error message (usage limit, overload)
	finished  bool // a SubagentStop hook ran: the subagent is done
	launched  []string
	delivered map[string]bool
	stopped   map[string]bool // tasks it stopped itself with TaskStop: no notification follows
}

func loadTranscriptView(path string, tail int64) *transcriptView {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	data := readTail(path, tail)
	if data == nil {
		return nil
	}
	v := &transcriptView{modTime: info.ModTime(), delivered: map[string]bool{}, stopped: map[string]bool{}}
	lines := bytes.Split(data, []byte("\n"))
	if info.Size() > tail && len(lines) > 0 {
		lines = lines[1:] // a cut first line is not JSON
	}
	// Only a few lines say anything about tasks; decoding every line of a
	// busy transcript costs more than the rest of the draw.
	for _, line := range lines {
		if inflightLineMatters(line) {
			v.read(line)
		}
	}
	// The last reply decides whether the agent is working; read it alone,
	// walking back from the end.
	v.lastKind, v.lastStop, v.apiError = "", "", false
	for i := len(lines) - 1; i >= 0 && v.lastKind == ""; i-- {
		if bytes.Contains(lines[i], []byte(`"type":"user"`)) || bytes.Contains(lines[i], []byte(`"type":"assistant"`)) {
			v.readLast(lines[i])
		}
	}
	return v
}

var inflightMarkers = [][]byte{[]byte("task-id"), []byte("running in background with ID: "),
	[]byte("Monitor started (task "), []byte("moved to the background (ID: "), []byte(`"TaskStop"`), []byte("SubagentStop")}

func inflightLineMatters(line []byte) bool {
	for _, m := range inflightMarkers {
		if bytes.Contains(line, m) {
			return true
		}
	}
	return false
}

// readLast sets the last reply's kind, stop reason and API error flag from a
// user or assistant line.
func (v *transcriptView) readLast(line []byte) {
	var e struct {
		Type     string `json:"type"`
		APIError bool   `json:"isApiErrorMessage"`
		Message  struct {
			StopReason string `json:"stop_reason"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &e) != nil || e.Type != "user" && e.Type != "assistant" {
		return
	}
	v.lastKind, v.lastStop, v.apiError = e.Type, e.Message.StopReason, e.APIError
}

func (v *transcriptView) read(line []byte) {
	var e struct {
		Type       string `json:"type"`
		Operation  string `json:"operation"`
		APIError   bool   `json:"isApiErrorMessage"`
		Attachment struct {
			Type      string `json:"type"`
			HookEvent string `json:"hookEvent"`
		} `json:"attachment"`
		Message struct {
			StopReason string          `json:"stop_reason"`
			Content    json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &e) != nil {
		return
	}
	// The tags are matched in the raw line; a writer may escape < and >.
	line = bytes.ReplaceAll(bytes.ReplaceAll(line, []byte(`\u003c`), []byte("<")), []byte(`\u003e`), []byte(">"))
	switch {
	case e.Type == "assistant":
		v.lastKind, v.lastStop, v.apiError = e.Type, e.Message.StopReason, e.APIError
		if bytes.Contains(line, []byte(`"name":"TaskStop"`)) {
			for _, m := range inflightStopped.FindAllSubmatch(line, -1) {
				v.stopped[string(m[1])] = true
			}
		}
	case e.Type == "user":
		v.lastKind, v.lastStop, v.apiError = e.Type, "", false
		// A notification arrives as plain text content; a tool result (an
		// array) announces the tasks the agent started, and may quote a
		// notification it read without that being a delivery.
		if bytes.HasPrefix(bytes.TrimSpace(e.Message.Content), []byte(`"`)) {
			v.markDelivered(line)
			break
		}
		for _, text := range toolResultTexts(e.Message.Content) {
			if m := inflightLaunched.FindStringSubmatch(text); m != nil {
				v.launched = append(v.launched, m[1])
			}
		}
	case e.Type == "attachment" && e.Attachment.Type == "queued_command":
		v.markDelivered(line)
	case e.Type == "queue-operation" && e.Operation == "remove":
		// Taken out of the session's queue and handed to the agent it is for,
		// usually the teammate that started the task, at that moment; a
		// notification nobody took stays enqueued.
		v.markDelivered(line)
	case e.Type == "attachment" && e.Attachment.HookEvent == "SubagentStop":
		v.finished = true
	}
}

func (v *transcriptView) markDelivered(line []byte) {
	if !bytes.Contains(line, []byte("<task-notification>")) {
		return
	}
	for _, m := range inflightTaskTag.FindAllSubmatch(line, -1) {
		v.delivered[string(m[1])] = true
	}
}

func (v *transcriptView) deliveredTo(id string) bool { return v.delivered[id] }

func (v *transcriptView) launchedTask(id string) bool {
	for _, l := range v.launched {
		if l == id {
			return true
		}
	}
	return false
}

// turnEnded reports a last reply that ended the turn: any stop reason but a
// tool call (a reply still streaming has none yet).
func (v *transcriptView) turnEnded() bool {
	return v.lastKind == "assistant" && v.lastStop != "" && v.lastStop != "tool_use"
}

// busy reports an agent inside a tool call, or waiting for the model; a
// notification queued meanwhile is delivered when that ends.
func (v *transcriptView) busy(now time.Time) bool {
	switch {
	case v.lastKind == "assistant":
		return v.lastStop == "tool_use"
	case v.lastKind == "user":
		return now.Sub(v.modTime) < inflightModelQuiet
	}
	return false
}

// liveState judges an agent that has not finished: working inside a tool
// call or while the model is answering; stalled when its last reply is an API
// error (it waits for a limit to reset or someone to call it again) or a tool
// result has gone unanswered for inflightModelQuiet.
func (v *transcriptView) liveState(now time.Time) inflightState {
	switch {
	case v.lastKind == "":
		return stateUnknown
	case v.apiError:
		return stateStalled
	case v.busy(now) || v.turnEnded():
		return stateRunning
	case v.lastKind == "user":
		return stateStalled
	}
	return stateRunning
}

// inflightSinceMax bounds how far back deliveredSince reads one transcript.
const inflightSinceMax = 16 << 20

// deliveredSince reports whether the transcript holds a delivery of the task
// written at or after since. It reads backwards from the end in chunks and
// stops at the first chunk that starts before since, so its cost is what the
// agent wrote after the task ended, not the transcript's size.
func deliveredSince(path, id string, since time.Time) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.ModTime().Before(since) {
		return false
	}
	const chunk = 512 << 10
	needle := []byte(id)
	pos, carry := info.Size(), []byte(nil)
	for pos > 0 && info.Size()-pos < inflightSinceMax {
		start := max(pos-chunk, 0)
		buf := make([]byte, pos-start)
		if _, err := f.ReadAt(buf, start); err != nil && err != io.EOF {
			return false
		}
		buf = append(buf, carry...)
		lines := bytes.Split(buf, []byte("\n"))
		if start > 0 {
			carry, lines = lines[0], lines[1:] // completed by the next chunk
		}
		view := &transcriptView{delivered: map[string]bool{}, stopped: map[string]bool{}}
		for _, line := range lines {
			if bytes.Contains(line, needle) {
				view.read(line)
			}
		}
		if view.delivered[id] {
			return true
		}
		if t := earliestTime(lines); !t.IsZero() && t.Before(since) {
			return false
		}
		pos = start
	}
	return false
}

// earliestTime is the timestamp of the first line that has one; many lines
// (api-request-blob) carry none. Zero when no line has one, which never stops
// the backwards read early.
func earliestTime(lines [][]byte) time.Time {
	for _, line := range lines {
		var e struct {
			Timestamp time.Time `json:"timestamp"`
		}
		if json.Unmarshal(line, &e) == nil && !e.Timestamp.IsZero() {
			return e.Timestamp
		}
	}
	return time.Time{}
}

// toolResultTexts returns the text of each tool result in a user message's
// content; a result's content is a string or a list of text blocks.
func toolResultTexts(content json.RawMessage) []string {
	var items []struct {
		Type    string          `json:"type"`
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(content, &items) != nil {
		return nil
	}
	var texts []string
	for _, item := range items {
		if item.Type != "tool_result" {
			continue
		}
		var text string
		if json.Unmarshal(item.Content, &text) == nil {
			texts = append(texts, text)
			continue
		}
		var blocks []struct {
			Text string `json:"text"`
		}
		if json.Unmarshal(item.Content, &blocks) == nil && len(blocks) > 0 {
			texts = append(texts, blocks[0].Text)
		}
	}
	return texts
}
