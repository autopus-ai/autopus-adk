package cli

import (
	"bytes"
	"encoding/json"
)

// Codex 0.177.4 accepts a blocking reply on both Stop and SubagentStop.
// Neither event installs a delayed wake. The agent gets a chance to collect
// the result before it stops. stop_hook_active suppresses a second block.
func codexWaiter(in stopHookInput) *stopHookOutput {
	why := ""
	if pendingPromise(in.LastAssistantMessage) != "" {
		why = "This turn promises to follow up after outside work finishes."
	} else if codexOutward(in) {
		why = "This turn issued a push, PR or workflow command without a subsequent watch."
	}
	if why == "" {
		return nil
	}
	return &stopHookOutput{Decision: "block", Reason: why +
		" Codex does not schedule a wake through this hook. Check the result now and continue if ready. " +
		"Use the available agent wait tool (wait_agent) or collect a running command's exit status by session ID (write_stdin) before ending this turn. " +
		"On timeout, check progress and follow up with the worker or parent. If blocked, hand back the blocker and next step without promising an automatic update. " +
		"AUTOPUS_WAITER_STOP=off disables this check."}
}

// Read only direct exec_command calls from the current Codex rollout turn.
// A missing boundary (including a truncated tail) is insufficient evidence.
func codexOutward(in stopHookInput) bool {
	path := in.TranscriptPath
	if in.HookEventName == "SubagentStop" {
		path = in.AgentTranscriptPath // transcript_path belongs to the parent
	}
	var pending bool
	current := false
	for _, line := range transcriptTail(path, turnTranscriptTail) {
		if !bytes.Contains(line, []byte(`"task_started"`)) && !bytes.Contains(line, []byte(`"exec_command"`)) {
			continue
		}
		var row struct {
			Type    string
			Payload struct {
				Type, Name, Arguments string
				TurnID                string `json:"turn_id"`
			}
		}
		if json.Unmarshal(line, &row) != nil {
			continue
		}
		p := row.Payload
		if row.Type == "event_msg" && p.Type == "task_started" {
			current, pending = p.TurnID == in.TurnID, false
			continue
		}
		if !current || row.Type != "response_item" || p.Type != "function_call" || p.Name != "exec_command" {
			continue
		}
		var args struct{ Cmd string }
		if json.Unmarshal([]byte(p.Arguments), &args) != nil {
			continue
		}
		if waitCommand.MatchString(args.Cmd) {
			pending = false
		} else if outwardIn(args.Cmd) != "" {
			pending = true
		}
	}
	return pending
}
