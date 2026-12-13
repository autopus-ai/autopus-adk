package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodexWaiterStopsAPromiseOnce(t *testing.T) {
	isolateStop(t)
	t.Setenv("AUTOPUS_VERIFY_STOP", "")
	t.Setenv("AUTOPUS_WAITER_STOP", "")
	payload := map[string]any{"session_id": "parent", "turn_id": "turn", "hook_event_name": "Stop",
		"cwd": t.TempDir(), "last_assistant_message": promiseMsg, "stop_hook_active": false}
	out := runStopPayload(t, payload)
	assert.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "wait_agent")
	assert.NotContains(t, out.Reason, "Monitor")
	payload["stop_hook_active"] = true
	assert.Empty(t, runStopPayload(t, payload).Decision)
	payload["stop_hook_active"] = false
	payload["last_assistant_message"] = "Waiting for your answer."
	assert.Empty(t, runStopPayload(t, payload).Decision)
}

func TestCodexWaiterSubagentRetainsMarkerUntilFinalStop(t *testing.T) {
	isolateStop(t)
	t.Setenv("AUTOPUS_VERIFY_STOP", "")
	t.Setenv("AUTOPUS_WAITER_STOP", "")
	const sid, aid = "parent-waiter", "child-waiter"
	subagentEvent(t, "start", sid, aid)
	marker := stopStateFile(sid, subagentKind(aid))
	t.Cleanup(func() { _ = os.Remove(marker) })
	stop := func(active bool) stopHookOutput {
		data, err := json.Marshal(map[string]any{"session_id": sid, "agent_id": aid, "hook_event_name": "SubagentStop",
			"turn_id": "turn", "last_assistant_message": "I'm waiting on the build.", "stop_hook_active": active})
		require.NoError(t, err)
		var buf bytes.Buffer
		require.NoError(t, recordSubagent(bytes.NewReader(data), &buf, "stop"))
		var out stopHookOutput
		require.NoError(t, json.Unmarshal(buf.Bytes(), &out))
		return out
	}
	assert.Equal(t, "block", stop(false).Decision)
	assert.FileExists(t, marker)
	assert.Empty(t, stop(true).Decision)
	assert.NoFileExists(t, marker)
	for _, key := range []string{"AUTOPUS_WAITER_STOP", "AUTOPUS_VERIFY_STOP"} {
		t.Setenv(key, "off")
		subagentEvent(t, "start", sid, aid)
		assert.Empty(t, stop(false).Decision)
		assert.NoFileExists(t, marker)
		t.Setenv(key, "")
	}
}

func TestCodexWaiterRolloutUsesOnlyCurrentShellCommands(t *testing.T) {
	t.Setenv("AUTOPUS_WAITER_STOP", "")
	turn := func(turn string) map[string]any {
		return map[string]any{"type": "event_msg", "payload": map[string]any{"type": "task_started", "turn_id": turn}}
	}
	call := func(cmd string) map[string]any {
		args, err := json.Marshal(map[string]string{"cmd": cmd})
		require.NoError(t, err)
		return map[string]any{"type": "response_item", "payload": map[string]any{"type": "function_call", "name": "exec_command", "arguments": string(args)}}
	}
	in := stopHookInput{TurnID: "new", SessionID: "session", LastAssistantMessage: "Pushed.", HookEventName: "Stop"}
	push, watch := call("git push"), call("gh run watch 123")
	in.TranscriptPath = writeTranscript(t, turn("new"), watch, push)
	require.NotNil(t, waiterGate(in))
	child := in
	child.HookEventName = "SubagentStop"
	assert.Nil(t, waiterGate(child), "ignore a push in the parent transcript")
	child.AgentTranscriptPath = in.TranscriptPath
	require.NotNil(t, waiterGate(child))
	for _, entries := range [][]map[string]any{{turn("old"), push, turn("new")}, {turn("new"), push, watch}, {turn("old"), push}, {push}} {
		in.TranscriptPath = writeTranscript(t, entries...)
		assert.Nil(t, waiterGate(in))
	}
}
