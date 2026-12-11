package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	inflightTailBytes    = 64 << 10  // a subagent's transcript
	inflightTeammateTail = 256 << 10 // a teammate's: its last turn names the tasks it started
	inflightSessionTail  = 2 << 20   // the session's: notifications delivered since the last stop
)

var (
	inflightTaskTag = regexp.MustCompile(`<task-id>([A-Za-z0-9_-]{1,64})</task-id>`)
	// inflightTaskBase is the directory holding Claude Code's per-session
	// task output files; tests point it elsewhere.
	inflightTaskBase = defaultInflightTaskBase
	// inflightProjectsDir holds the session transcripts; tests point it elsewhere.
	inflightProjectsDir = func() string {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		return filepath.Join(home, ".claude", "projects")
	}
)

func defaultInflightTaskBase() string {
	uid := os.Getuid()
	if uid < 0 {
		return ""
	}
	root := os.Getenv("CLAUDE_CODE_TMPDIR")
	if root == "" {
		root = "/tmp"
	}
	return filepath.Join(root, "claude-"+strconv.Itoa(uid))
}

// inflightProbe judges recorded tasks against the files on disk. Everything it
// reads is loaded at most once per draw.
type inflightProbe struct {
	transcript string // the session transcript
	sessionID  string
	now        time.Time

	index        map[string]string // task id -> output file, built on first need
	sessionView  *transcriptView
	sessionTried bool
	metas        map[string][]string // teammate label -> transcripts
}

func newInflightProbe(transcript, session string, now time.Time) *inflightProbe {
	if transcript == "" && inflightSessionID.MatchString(session) {
		if dir := inflightProjectsDir(); dir != "" {
			if found, _ := filepath.Glob(filepath.Join(dir, "*", session+".jsonl")); len(found) == 1 {
				transcript = found[0]
			}
		}
	}
	return &inflightProbe{transcript: transcript, sessionID: session, now: now}
}

// taskOutput finds <base>/<project>/<session>/tasks/<id>.output. The session
// directory is not always the statusLine's session (a continued session keeps
// writing under the first one), so one listing of every task directory is
// made per draw and reused.
func (p *inflightProbe) taskOutput(id string) string {
	if p.index == nil {
		p.index = map[string]string{}
		if base := inflightTaskBase(); base != "" {
			files, _ := filepath.Glob(filepath.Join(base, "*", "*", "tasks", "*.output"))
			for _, file := range files {
				p.index[strings.TrimSuffix(filepath.Base(file), ".output")] = file
			}
		}
	}
	return p.index[id]
}

// taskEnded reports whether a task's output file carries the end mark, and
// when it was last written; ok is false when the file is missing or unreadable.
func (p *inflightProbe) taskEnded(id string) (ended bool, at time.Time, ok bool) {
	path := p.taskOutput(id)
	if path == "" {
		return false, time.Time{}, false
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false, time.Time{}, false
	}
	tail := readTail(path, 64)
	if tail == nil {
		return false, time.Time{}, false
	}
	return inflightEnded.Match(tail), info.ModTime(), true
}

// session is the session transcript's view, nil when it cannot be read.
func (p *inflightProbe) session() *transcriptView {
	if !p.sessionTried {
		p.sessionTried = true
		if p.transcript != "" {
			p.sessionView = loadTranscriptView(p.transcript, inflightSessionTail)
		}
	}
	return p.sessionView
}

// teammateTranscript finds the transcript of the one teammate whose
// description is the recorded label: <session transcript dir>/subagents/
// agent-*.meta.json names it, and its .jsonl sits beside it. Two teammates
// with one description cannot be told apart, so neither is judged.
func (p *inflightProbe) teammateTranscript(label string) (string, bool) {
	if p.transcript == "" || label == "" {
		return "", false
	}
	if p.metas == nil {
		p.metas = map[string][]string{}
		dir := filepath.Join(strings.TrimSuffix(p.transcript, ".jsonl"), "subagents")
		metas, _ := filepath.Glob(filepath.Join(dir, "agent-*.meta.json"))
		for _, meta := range metas {
			var m struct {
				Description string `json:"description"`
				TaskKind    string `json:"taskKind"`
			}
			data, err := os.ReadFile(meta)
			if err != nil || json.Unmarshal(data, &m) != nil || m.TaskKind != "in_process_teammate" {
				continue
			}
			key := cleanInflightLabel(m.Description, inflightLabelMax)
			p.metas[key] = append(p.metas[key], strings.TrimSuffix(meta, ".meta.json")+".jsonl")
		}
	}
	if found := p.metas[label]; len(found) == 1 {
		return found[0], true
	}
	return "", false
}

// readMetaFinished reads "finished" from the meta file beside the transcript
// a subagent's output file links to.
func readMetaFinished(output string) bool {
	path, err := filepath.EvalSymlinks(output)
	if err != nil {
		return false
	}
	data, err := os.ReadFile(strings.TrimSuffix(path, ".jsonl") + ".meta.json")
	if err != nil {
		return false
	}
	var m struct {
		Finished bool `json:"finished"`
	}
	return json.Unmarshal(data, &m) == nil && m.Finished
}

// transcriptView is what a transcript's tail says about its agent.
type transcriptView struct {
	modTime   time.Time
	lastKind  string // "user" or "assistant", "" when none was seen
	lastStop  string
	apiError  bool // the last reply is Claude Code's API error message (usage limit, overload)
	finished  bool // a SubagentStop hook ran: the subagent is done
	launched  []string
	delivered map[string]bool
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
	v := &transcriptView{modTime: info.ModTime(), delivered: map[string]bool{}}
	lines := bytes.Split(data, []byte("\n"))
	if info.Size() > tail && len(lines) > 0 {
		lines = lines[1:] // a cut first line is not JSON
	}
	for _, line := range lines {
		v.read(line)
	}
	return v
}

func (v *transcriptView) read(line []byte) {
	var e struct {
		Type       string `json:"type"`
		APIError   bool   `json:"isApiErrorMessage"`
		Attachment struct {
			Type      string `json:"type"`
			HookEvent string `json:"hookEvent"`
		} `json:"attachment"`
		Message struct {
			StopReason string `json:"stop_reason"`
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
	case e.Type == "user":
		v.lastKind, v.lastStop, v.apiError = e.Type, "", false
		for _, m := range inflightLaunched.FindAllSubmatch(line, -1) {
			v.launched = append(v.launched, string(m[1]))
		}
		v.markDelivered(line)
	case e.Type == "attachment" && e.Attachment.Type == "queued_command":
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

// readTail returns up to n bytes from the end of the file, nil on error.
func readTail(path string, n int64) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil
	}
	start := info.Size() - n
	if start < 0 {
		start = 0
	}
	data, err := io.ReadAll(io.NewSectionReader(f, start, info.Size()-start))
	if err != nil {
		return nil
	}
	if data == nil {
		data = []byte{}
	}
	return data
}
