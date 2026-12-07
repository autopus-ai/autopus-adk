package cli

import (
	"encoding/json"
	"slices"
)

// stopHookInput is the part of the Claude Code Stop hook payload the gate reads.
type stopHookInput struct {
	SessionID            string `json:"session_id"`
	Cwd                  string `json:"cwd"`
	LastAssistantMessage string `json:"last_assistant_message"`
	// TranscriptPath is the session's transcript, which the harness
	// feedback loop reads in the background (see maybeStartHarnessObserve).
	TranscriptPath string `json:"transcript_path"`
	// TurnID is in Codex's Stop payload only: its transcript is a Codex
	// rollout, which the harness feedback loop cannot read.
	TurnID string `json:"turn_id"`
	// StopHookActive is set when this stop answers an earlier Stop hook
	// block in the same turn.
	StopHookActive bool `json:"stop_hook_active"`
	// SessionCrons lists jobs that will wake the session later (CronCreate,
	// ScheduleWakeup, /loop); only whether it is empty is read.
	SessionCrons []json.RawMessage `json:"session_crons"`
	// BackgroundTasks lists tasks still in flight when the session stops.
	BackgroundTasks []struct {
		Type string `json:"type"`
	} `json:"background_tasks"`
}

// treeWriters are the background task types that may still be editing the
// work tree: verifying it now would judge a change that is not finished. A
// long-running shell or monitor (a dev server, a log tail) is not one, or it
// would turn the gate off for the whole session.
var treeWriters = []string{"subagent", "workflow", "teammate"}

func backgroundWriters(in stopHookInput) int {
	// Codex reports no background tasks; its SubagentStart/SubagentStop
	// hooks leave one marker per running sub-agent instead.
	n := runningSubagents(in.SessionID)
	for _, task := range in.BackgroundTasks {
		if slices.Contains(treeWriters, task.Type) {
			n++
		}
	}
	return n
}
