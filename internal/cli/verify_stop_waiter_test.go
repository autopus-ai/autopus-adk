package cli

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func toolCall(name string, input map[string]any) map[string]any {
	return map[string]any{"type": "assistant", "message": map[string]any{
		"content": []map[string]any{{"type": "tool_use", "name": name, "input": input}}}}
}

func bash(command string) map[string]any {
	return toolCall("Bash", map[string]any{"command": command})
}

func waiterTurn(t *testing.T, calls ...map[string]any) string {
	t.Helper()
	entries := []map[string]any{userEntry("고쳐서 PR 올려줘", false)}
	for _, call := range calls {
		entries = append(entries, call, toolResult("ok"))
	}
	entries = append(entries, assistantText("PR을 올렸고 CI가 끝나면 알려 드리겠습니다."))
	return writeTranscript(t, entries...)
}

// The positive control: a push with nothing after it blocks, and the reason
// names the command. Every pass case below differs from it in one thing.
func TestWaiterGate_BlocksAPushNothingWaitsFor(t *testing.T) {
	out := waiterGate(stopHookInput{TranscriptPath: waiterTurn(t, bash("go test ./... && git push -u origin fix/x"))})
	require.NotNil(t, out)
	assert.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "`git push`")
	assert.Contains(t, out.Reason, "gh run watch")
}

func TestWaiterGate_OutwardCommands(t *testing.T) {
	cases := map[string]bool{
		"git push":                         true,
		"git -C /repo/wt push origin HEAD": true,
		"git -c core.hooksPath=x push --force-with-lease":        true,
		"gh pr create --fill":                                    true,
		"gh pr ready 12":                                         true,
		"gh pr merge 12 --auto --merge":                          true,
		"gh workflow run release.yml -f tag=v1":                  true,
		"gh run rerun 123 --failed":                              true,
		"git push origin --delete feat/x":                        false,
		"git push -d origin x":                                   false,
		"git push origin :x":                                     false,
		"git push --dry-run":                                     false,
		"git push origin --delete old && git push -u origin new": true,
		"git push -u origin new && git push origin --delete old": true,
		"git stash push -m wip":                                  false,
		"gh pr merge 12 --merge --match-head-commit abc":         false,
		"gh pr view 12":                                          false,
		"echo 'git pushed nothing'":                              false,
		"git pull --ff-only":                                     false,
	}
	for command, want := range cases {
		out := waiterGate(stopHookInput{TranscriptPath: waiterTurn(t, bash(command))})
		assert.Equal(t, want, out != nil, command)
	}
}

func TestWaiterGate_PassesWhenSomethingWillWakeTheSession(t *testing.T) {
	push := bash("git push")
	cases := map[string]stopHookInput{
		"watch after":     {TranscriptPath: waiterTurn(t, push, bash("gh run watch 42 --exit-status"))},
		"checks --watch":  {TranscriptPath: waiterTurn(t, push, bash("gh pr checks 7 --watch --interval 30"))},
		"monitor":         {TranscriptPath: waiterTurn(t, push, toolCall("Monitor", map[string]any{"command": "until x; do sleep 5; done"}))},
		"background bash": {TranscriptPath: waiterTurn(t, push, toolCall("Bash", map[string]any{"command": "sleep 600", "run_in_background": true}))},
		"task in flight": {TranscriptPath: waiterTurn(t, push), BackgroundTasks: []struct {
			Type string `json:"type"`
		}{{Type: "shell"}}},
		"answers a block": {TranscriptPath: waiterTurn(t, push), StopHookActive: true},
		"scheduled wake":  {TranscriptPath: waiterTurn(t, push), SessionCrons: []json.RawMessage{json.RawMessage(`{"id":"c1"}`)}},
		"no transcript":   {},
	}
	for name, in := range cases {
		assert.Nil(t, waiterGate(in), name)
	}
}

// A wait that came before the push does not cover it.
func TestWaiterGate_WaitBeforeThePushDoesNotCount(t *testing.T) {
	out := waiterGate(stopHookInput{TranscriptPath: waiterTurn(t, bash("gh run watch 41"), bash("git push"))})
	assert.NotNil(t, out)
}

// The turn starts at the last prompt or notification: a push the session
// made before it is not this turn's.
func TestWaiterGate_OnlyThisTurnsCommands(t *testing.T) {
	for _, boundary := range []map[string]any{
		userEntry("다음 작업 해줘", false),
		userEntry("<task-notification><status>completed</status></task-notification>", false),
	} {
		path := writeTranscript(t, bash("git push"), toolResult("ok"), boundary, assistantText("끝났습니다."))
		assert.Nil(t, waiterGate(stopHookInput{TranscriptPath: path}))
	}
}

func TestWaiterGate_EnvOff(t *testing.T) {
	t.Setenv("AUTOPUS_WAITER_STOP", "off")
	assert.Nil(t, waiterGate(stopHookInput{TranscriptPath: waiterTurn(t, bash("git push"))}))
}

// Wired into the Stop hook: it blocks even in a directory with no change to
// verify, before the build gates run.
func TestVerifyStop_RunsTheWaiterGateWithoutChanges(t *testing.T) {
	out := runStopPayload(t, map[string]any{"session_id": "waiter-e2e", "cwd": t.TempDir(),
		"transcript_path": waiterTurn(t, bash("gh pr create --fill"))})
	assert.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "gh pr create")
}
