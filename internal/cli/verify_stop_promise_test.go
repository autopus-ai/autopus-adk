package cli

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPendingPromise(t *testing.T) {
	block := []string{
		"W1은 빌드 차례를 기다리고 있습니다.",
		"빌드가 끝나면 커밋 번호를 받아 다시 확인하겠습니다.",
		"보고가 오면 PR을 열고 병합할게요.",
		"결과가 나오는 대로 바로 알려드릴게요.",
		"결과가 나오는 대로 바로 확인하겠습니다.",
		"CRM 인사이트 작업자는 대기 중입니다.",
		"지금은 GitHub CI를 기다리고 있어요.",
		"빌드가 끝나면 결과를 말씀드리겠습니다.",
		"빌드가 끝나면 main.go를 다시 확인하겠습니다.",
		"W1이 보고하면 PR을 열겠습니다.",
		"리뷰 결과를 받으면 반영하겠습니다.",
		"CI가 끝나면 다시 돌릴게요.",
		"§22 답변이 계약 문서에 올라오면 데스크톱 세션에 따로 알리겠습니다.",
		"I'm waiting on the integration worker.",
		"I'll merge it as soon as CI passes.",
		"I'll merge when CI passes.",
		"We'll merge after CI passes.",
		"I'll tag v0.57.1 once the release workflow passes.",
		"Once the build finishes, I'll rerun the test.",
		"Once the desktop side is built and merged, I'll ask you at that point.",
		"Nothing more for you to do here; I'm waiting on the SQL check results.",
		"I'll merge once CI passes — let me know if you want changes first.",
	}
	pass := []string{
		"정해 주시면 바로 진행할게요.",
		"결정해 주시면 빌드가 끝나는 대로 진행하겠습니다.",
		"답변 기다리겠습니다.",
		"어느 쪽으로 할지 결정을 기다리겠습니다.",
		"Let me know and I'll merge it once you decide.",
		"Waiting for your answer on option A or B.",
		"Waiting on your go-ahead before I push.",
		"I'll proceed once I hear back from you.",
		"Still waiting on you.",
		"모든 작업이 끝났습니다. main에 병합했습니다.",
		"stdin을 기다리며 멈추던 문제를 고쳤습니다. 테스트도 통과합니다.",
		"대기 중인 작업은 없습니다. 모두 끝났습니다.",
		"지금 돌거나 대기 중인 빌드와 테스트는 없고, 임시로 만들었던 작업 폴더도 지웠습니다.",
		"그쪽에는 아무것도 대기하고 있지 않습니다.",
		"이 루프는 소켓이 열릴 때까지 기다리고 있다가 5초 후 타임아웃합니다.",
		"| PR | 상태 |\n| #432 | 리뷰 대기 중 |",
		"다음 릴리스가 나오면 이 우회 코드는 필요 없겠습니다.",
		"The release is published and verified.",
		"",
	}
	for _, message := range block {
		assert.NotEmpty(t, pendingPromise(message), message)
	}
	for _, message := range pass {
		assert.Empty(t, pendingPromise(message), message)
	}
}

func promiseTurn(t *testing.T, calls ...map[string]any) string {
	t.Helper()
	entries := []map[string]any{userEntry("이어서 해줘", false)}
	for _, call := range calls {
		entries = append(entries, call, toolResult("ok"))
	}
	return writeTranscript(t, append(entries, assistantText(promiseMsg))...)
}

const promiseMsg = "W1에 수정을 맡겼습니다. 빌드가 끝나면 같은 재현 테스트로 다시 확인하겠습니다."

// The positive control: a promise with nothing in flight blocks. Every pass
// case below differs from it in one thing.
func TestWaiterGate_BlocksAPromiseNothingKeeps(t *testing.T) {
	out := waiterGate(stopHookInput{TranscriptPath: promiseTurn(t, bash("go test ./...")), LastAssistantMessage: promiseMsg})
	require.NotNil(t, out)
	assert.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "끝나면 같은 재현 테스트로 다시 확인하겠습니다")
	assert.Contains(t, out.Reason, "sleep 1800")
}

func TestWaiterGate_PromisePassesWhenSomethingWillWake(t *testing.T) {
	tasks := []struct {
		Type string `json:"type"`
	}{{Type: "subagent"}}
	cases := map[string]stopHookInput{
		"monitor":         {TranscriptPath: promiseTurn(t, toolCall("Monitor", map[string]any{"command": "until x; do sleep 5; done"}))},
		"background bash": {TranscriptPath: promiseTurn(t, toolCall("Bash", map[string]any{"command": "sleep 1800", "run_in_background": true}))},
		"watch":           {TranscriptPath: promiseTurn(t, bash("gh run watch 9 --exit-status"))},
		"wakeup":          {TranscriptPath: promiseTurn(t, toolCall("ScheduleWakeup", map[string]any{"delaySeconds": 1800}))},
		"task in flight":  {TranscriptPath: promiseTurn(t), BackgroundTasks: tasks},
		"scheduled wake":  {TranscriptPath: promiseTurn(t), SessionCrons: []json.RawMessage{json.RawMessage(`{"id":"c1"}`)}},
		"answers a block": {TranscriptPath: promiseTurn(t), StopHookActive: true},
	}
	for name, in := range cases {
		in.LastAssistantMessage = promiseMsg
		assert.Nil(t, waiterGate(in), name)
	}
	done := stopHookInput{TranscriptPath: promiseTurn(t), LastAssistantMessage: "모든 작업이 끝났습니다."}
	assert.Nil(t, waiterGate(done), "no promise")
}

// Only a readable Claude Code transcript shows what is in flight: Codex
// (turn_id), omp, OpenCode and agy (no transcript) and an unreadable path pass.
func TestWaiterGate_PromiseOnlyOnAClaudeTranscript(t *testing.T) {
	cases := map[string]stopHookInput{
		"no transcript": {},
		"codex turn":    {TranscriptPath: promiseTurn(t), TurnID: "t1"},
		"unreadable":    {TranscriptPath: "/nonexistent/s.jsonl"},
	}
	for name, in := range cases {
		in.LastAssistantMessage = promiseMsg
		assert.Nil(t, waiterGate(in), name)
	}
}

// Wired into the Stop hook through the payload's last_assistant_message.
func TestVerifyStop_BlocksAPromiseWithoutChanges(t *testing.T) {
	out := runStopPayload(t, map[string]any{"session_id": "promise-e2e", "cwd": t.TempDir(),
		"transcript_path": promiseTurn(t), "last_assistant_message": promiseMsg})
	assert.Equal(t, "block", out.Decision)
	assert.Contains(t, out.Reason, "promise")
}
