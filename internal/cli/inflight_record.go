package cli

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// inflightDir holds one record per Claude Code session of the background
// work still in flight at its last stop, for the turn-end line and the
// statusline. Tests point it at a temporary directory.
var inflightDir = privatedir.Path("inflight")

// inflightSessionID is the only session id shape a record is kept for: the
// id becomes a file name, so anything else (a path, "..") is refused.
var inflightSessionID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

const (
	inflightLabelMax = 80
	inflightKeepFor  = 7 * 24 * time.Hour
)

type inflightTask struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Label     string    `json:"label"`
	FirstSeen time.Time `json:"first_seen"`
}

type inflightCron struct {
	Schedule  string `json:"schedule"`
	Recurring bool   `json:"recurring"`
	Label     string `json:"label"`
}

type inflightRecord struct {
	RecordedAt time.Time      `json:"recorded_at"`
	Tasks      []inflightTask `json:"tasks"`
	Crons      []inflightCron `json:"crons"`
}

// inflightOff reports the AUTOPUS_INFLIGHT=off switch.
func inflightOff() bool { return strings.EqualFold(os.Getenv("AUTOPUS_INFLIGHT"), "off") }

// stopBackgroundTask is one entry of the Stop payload's background_tasks.
// A field of an unexpected JSON type is skipped by encoding/json, which
// still fills the rest of the payload; the decode error is ignored.
type stopBackgroundTask struct {
	ID          string `json:"id,omitempty"`
	Type        string `json:"type,omitempty"`
	Status      string `json:"status,omitempty"`
	Description string `json:"description,omitempty"`
	Command     string `json:"command,omitempty"`
	AgentType   string `json:"agent_type,omitempty"`
	Server      string `json:"server,omitempty"`
	Tool        string `json:"tool,omitempty"`
	Name        string `json:"name,omitempty"`
}

// label is a short human name for the task.
func (t stopBackgroundTask) label() string {
	var parts []string
	switch t.Type {
	case "shell", "monitor":
		// Claude Code sends the Bash or Monitor description with every task;
		// the command often starts with a long `cd <path> &&` that the label
		// cuts before anything a reader recognises.
		parts = []string{firstNonEmpty(t.Description, t.Command)}
	case "subagent":
		parts = []string{t.AgentType, t.Description}
	case "workflow":
		parts = []string{firstNonEmpty(t.Name, t.Description)}
	default:
		parts = []string{t.Description}
	}
	var kept []string
	for _, p := range parts {
		if p = cleanInflightLabel(p, inflightLabelMax); p != "" {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return cleanInflightLabel(firstNonEmpty(t.Name, t.Tool, t.Server, t.Type), inflightLabelMax)
	}
	return cleanInflightLabel(strings.Join(kept, ": "), inflightLabelMax)
}

// cleanInflightLabel makes s one line of at most max runes: control and
// format characters (escape sequences, bidi overrides, newlines) become
// spaces and runs of space collapse.
func cleanInflightLabel(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max-1]) + "…"
}

// buildInflightRecord turns the payload into a record, keeping first_seen
// from prev for a task id it already had.
func buildInflightRecord(in stopHookInput, prev *inflightRecord, now time.Time) inflightRecord {
	seen := map[string]time.Time{}
	if prev != nil {
		for _, t := range prev.Tasks {
			if t.ID != "" && !t.FirstSeen.IsZero() {
				seen[t.ID] = t.FirstSeen
			}
		}
	}
	rec := inflightRecord{RecordedAt: now, Tasks: []inflightTask{}, Crons: []inflightCron{}}
	for _, t := range in.BackgroundTasks {
		first := now
		// The id is stored cleaned, so it is looked up the same way.
		id := cleanInflightLabel(t.ID, 128)
		if at, ok := seen[id]; ok && id != "" && at.Before(now) {
			first = at
		}
		rec.Tasks = append(rec.Tasks, inflightTask{ID: id, Type: cleanInflightLabel(t.Type, 32),
			Label: t.label(), FirstSeen: first})
	}
	for _, raw := range in.SessionCrons {
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		schedule, _ := m["schedule"].(string)
		recurring, _ := m["recurring"].(bool)
		prompt, _ := m["prompt"].(string)
		rec.Crons = append(rec.Crons, inflightCron{Schedule: cleanInflightLabel(schedule, 64), Recurring: recurring,
			Label: cleanInflightLabel(prompt, inflightLabelMax)})
	}
	return rec
}

// loadInflight reads the session's record; nil when there is none or it
// cannot be read.
func loadInflight(session string) *inflightRecord {
	if !inflightSessionID.MatchString(session) {
		return nil
	}
	data, err := privatedir.ReadFile(inflightDir, session+".json")
	if err != nil {
		return nil
	}
	var rec inflightRecord
	if json.Unmarshal(data, &rec) != nil {
		return nil
	}
	return &rec
}

// recordInflight writes the session's in-flight record and returns it. It
// returns nil when the session id is refused or the write fails; the Stop
// hook never fails because of it.
func recordInflight(in stopHookInput, now time.Time) *inflightRecord {
	if in.TurnID != "" || !inflightSessionID.MatchString(in.SessionID) {
		return nil
	}
	rec := buildInflightRecord(in, loadInflight(in.SessionID), now)
	data, err := json.Marshal(rec)
	if err != nil || privatedir.WriteFile(inflightDir, in.SessionID+".json", data) != nil {
		return nil
	}
	pruneInflight(now)
	return &rec
}

// inflightStateName matches the per-session files of the in-flight
// directory: the record, the rewake marker and wake key (verify_rewake.go)
// and a teammate's idle loop guard (verify_teammate_idle.go).
var inflightStateName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}\.(?:json|rewake|rewoke|rewoke-team|[0-9a-f]{16}\.teammate)$`)

// pruneInflight removes per-session files that have not been written for a
// week. It only touches regular files named like one.
func pruneInflight(now time.Time) {
	entries, err := os.ReadDir(inflightDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !inflightStateName.MatchString(name) || !e.Type().IsRegular() {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > inflightKeepFor {
			_ = privatedir.Remove(inflightDir, name)
		}
	}
}
