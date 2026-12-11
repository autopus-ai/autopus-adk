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

// The in-flight record is a snapshot of the last stop, so on its own it keeps
// showing work that has since finished, died, or ended a turn waiting on a
// notification that never came. Each statusline draw therefore looks at what
// Claude Code leaves on disk for each recorded task: a background shell's
// output file gets "[exited with code N]" appended when it ends, and a
// subagent or teammate writes its transcript as it works. These files are not
// a documented interface; when one cannot be found the task keeps its old,
// static in-flight display.

type inflightState int

const (
	stateUnknown inflightState = iota // nothing found: shown as in flight, without animation
	stateRunning                      // confirmed working
	stateStalled                      // ended without its result being picked up, or waiting on nothing
	stateDone                         // finished and picked up, or a teammate idle with nothing pending
)

const (
	// inflightNoticeGrace is how long a finished task may wait for Claude
	// Code to deliver its notification before it counts as stalled.
	inflightNoticeGrace = 2 * time.Minute
	// inflightModelQuiet is how long a transcript may end in a tool result,
	// with no model reply, before the agent counts as stalled.
	inflightModelQuiet = 10 * time.Minute
	inflightTailBytes  = 64 << 10
	// inflightProbeMax bounds the files read per draw.
	inflightProbeMax = 48
)

var (
	inflightExited = regexp.MustCompile(`\n\[exited with code -?[0-9]+\]\n?$`)
	inflightTaskID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	// inflightTaskBase is the directory holding Claude Code's per-session
	// task output files; tests point it elsewhere.
	inflightTaskBase = defaultInflightTaskBase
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

// inflightProbe judges recorded tasks against the files on disk.
type inflightProbe struct {
	transcript string // the session transcript, from the statusLine JSON
	now        time.Time
	metas      map[string]string // teammate label -> transcript, loaded once
}

func (p *inflightProbe) state(t inflightTask) inflightState {
	if !inflightTaskID.MatchString(t.ID) {
		return stateUnknown
	}
	switch t.Type {
	case "shell", "monitor":
		return p.shellState(t)
	case "subagent":
		if path := p.taskOutput(t.ID); path != "" {
			return p.agentState(path, false)
		}
	case "teammate":
		if path := p.teammateTranscript(t.Label); path != "" {
			return p.agentState(path, true)
		}
	}
	return stateUnknown
}

// taskOutput finds <base>/<project>/<session>/tasks/<id>.output; the session
// directory is not always the statusLine's session, so every one is searched.
func (p *inflightProbe) taskOutput(id string) string {
	base := inflightTaskBase()
	if base == "" {
		return ""
	}
	matches, _ := filepath.Glob(filepath.Join(base, "*", "*", "tasks", id+".output"))
	if len(matches) == 0 {
		return ""
	}
	return matches[0]
}

func (p *inflightProbe) shellState(t inflightTask) inflightState {
	path := p.taskOutput(t.ID)
	if path == "" {
		return stateUnknown
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return stateUnknown
	}
	if !inflightExited.Match(readTail(path, 64)) {
		return stateRunning
	}
	return p.finished(info.ModTime())
}

// finished judges a task that ended at the given time: done when the session
// has written its transcript since (it is handling the result), still
// running while the notification may be on its way, stalled after that.
func (p *inflightProbe) finished(at time.Time) inflightState {
	if p.transcript != "" {
		if info, err := os.Stat(p.transcript); err == nil && info.ModTime().After(at.Add(5*time.Second)) {
			return stateDone
		}
	}
	if p.now.Sub(at) < inflightNoticeGrace {
		return stateRunning
	}
	return stateStalled
}

// teammateTranscript finds the transcript of the teammate whose description
// is the recorded label: <session transcript dir>/subagents/agent-*.meta.json
// names it, and its .jsonl sits beside it.
func (p *inflightProbe) teammateTranscript(label string) string {
	if p.transcript == "" || label == "" {
		return ""
	}
	if p.metas == nil {
		p.metas = map[string]string{}
		dir := filepath.Join(strings.TrimSuffix(p.transcript, ".jsonl"), "subagents")
		metas, _ := filepath.Glob(filepath.Join(dir, "agent-*.meta.json"))
		var newest = map[string]time.Time{}
		for _, meta := range metas {
			var m struct {
				Description string `json:"description"`
				TaskKind    string `json:"taskKind"`
			}
			data, err := os.ReadFile(meta)
			if err != nil || json.Unmarshal(data, &m) != nil || m.TaskKind != "in_process_teammate" {
				continue
			}
			jsonl := strings.TrimSuffix(meta, ".meta.json") + ".jsonl"
			info, err := os.Stat(jsonl)
			if err != nil {
				continue
			}
			key := cleanInflightLabel(m.Description, inflightLabelMax)
			if info.ModTime().After(newest[key]) {
				newest[key], p.metas[key] = info.ModTime(), jsonl
			}
		}
	}
	return p.metas[label]
}

// agentState reads the last message of a subagent or teammate transcript.
func (p *inflightProbe) agentState(path string, teammate bool) inflightState {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return stateUnknown
	}
	quiet := p.now.Sub(info.ModTime())
	kind, stop, text, ok := lastTranscriptMessage(readTail(path, inflightTailBytes))
	switch {
	case !ok:
		return stateUnknown
	case kind == "assistant" && stop == "end_turn":
		if pendingPromise(text) != "" {
			// It said it would act once something finishes and ended its
			// turn; with the transcript quiet since, nothing woke it.
			if quiet < inflightNoticeGrace {
				return stateRunning
			}
			return stateStalled
		}
		if teammate {
			return stateDone
		}
		return p.finished(info.ModTime())
	case kind == "assistant" && stop == "tool_use":
		return stateRunning
	case quiet >= inflightModelQuiet:
		return stateStalled
	default:
		return stateRunning
	}
}

// lastTranscriptMessage returns the type, stop reason and text of the last
// user or assistant entry in a transcript tail.
func lastTranscriptMessage(tail []byte) (kind, stop, text string, ok bool) {
	lines := bytes.Split(tail, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		var e struct {
			Type    string `json:"type"`
			Message struct {
				StopReason string          `json:"stop_reason"`
				Content    json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(lines[i], &e) != nil || e.Type != "assistant" && e.Type != "user" {
			continue
		}
		var parts []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		var texts []string
		if json.Unmarshal(e.Message.Content, &parts) == nil {
			for _, part := range parts {
				if part.Type == "text" {
					texts = append(texts, part.Text)
				}
			}
		}
		return e.Type, e.Message.StopReason, strings.Join(texts, "\n"), true
	}
	return "", "", "", false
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
	return data
}
