package cli

import (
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
	inflightTeammateTail = 512 << 10 // a teammate's: its last turn names the tasks it started
	inflightSessionTail  = 2 << 20   // the session's: notifications delivered since the last stop
)

var (
	inflightTaskTag = regexp.MustCompile(`<task-id>([A-Za-z0-9_-]{1,64})</task-id>`)
	inflightStopped = regexp.MustCompile(`"(?:task_id|shell_id)":"([A-Za-z0-9_-]{1,64})"`)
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
	teammates    []string            // the labels of the teammates in the record
	metas        map[string][]string // teammate label -> transcripts
	views        map[string]*transcriptView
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

// teammateMetas maps each teammate's label to its transcripts:
// <session transcript dir>/subagents/agent-*.meta.json with taskKind
// in_process_teammate names it, and its .jsonl sits beside it.
func (p *inflightProbe) teammateMetas() map[string][]string {
	if p.metas == nil {
		p.metas = map[string][]string{}
		if p.transcript == "" {
			return p.metas
		}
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
	return p.metas
}

// teammateTranscript finds the transcript of the one teammate whose
// description is the recorded label. Two teammates with one description
// cannot be told apart, so neither is judged.
func (p *inflightProbe) teammateTranscript(label string) (string, bool) {
	if found := p.teammateMetas()[label]; label != "" && len(found) == 1 {
		return found[0], true
	}
	return "", false
}

// teammateView loads a teammate's transcript once per draw.
func (p *inflightProbe) teammateView(path string) *transcriptView {
	if p.views == nil {
		p.views = map[string]*transcriptView{}
	}
	if v, ok := p.views[path]; ok {
		return v
	}
	v := loadTranscriptView(path, inflightTeammateTail)
	p.views[path] = v
	return v
}

// waiterFor is the transcript of the agent a task that ended at the given
// time notifies: the one that started it or already got its notification,
// else the session. Only the teammates in the record that wrote after the
// end are read (a session can have spawned hundreds): one that received,
// stopped or is still working on the result has written since, and one that
// has not is idle, which judges the same as an idle session.
func (p *inflightProbe) waiterFor(id string, at time.Time) *transcriptView {
	if s := p.session(); s != nil && (s.launchedTask(id) || s.deliveredTo(id)) {
		return s
	}
	for _, label := range p.teammates {
		path, ok := p.teammateTranscript(label)
		if !ok {
			continue
		}
		if info, err := os.Stat(path); err != nil || info.ModTime().Before(at.Add(-5*time.Second)) {
			continue
		}
		if v := p.teammateView(path); v != nil && (v.launchedTask(id) || v.deliveredTo(id) || v.stopped[id]) {
			return v
		}
	}
	return p.session()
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
