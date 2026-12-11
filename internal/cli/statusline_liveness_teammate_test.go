package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestStatuslineLiveness_TeammatesByTheirOwnWork(t *testing.T) {
	f := newLivenessFixture(t)
	old := f.now.Add(-40 * time.Minute)
	waits := message("assistant", "end_turn", text("PR 236 결과가 나오면 머지하겠습니다."))
	f.output("bwatch", "", f.now)
	f.output("blost", "[exited with code 0]", old)
	f.output("bgot", "[exited with code 0]", old)
	f.teammate("w1", "Watching a PR", launched("bwatch")+waits, old)
	f.teammate("w2", "Lost its result", launched("blost")+waits, old)
	f.teammate("w3", "Got its result", launched("bgot")+notification("bgot")+waits, old)
	f.teammate("w4", "Idle and says so", message("assistant", "end_turn", text("아무것도 실행하지 않고 기다리겠습니다.")), old)
	f.teammate("w5", "Running a tool", message("assistant", "tool_use", toolUse), old)
	f.teammate("w6", "Model silent", message("user", "", map[string]string{"type": "tool_result"}), old)
	f.teammate("w8", "Hit the limit", `{"type":"assistant","isApiErrorMessage":true,"message":{"stop_reason":"stop_sequence","content":[{"type":"text","text":"You've hit your weekly limit"}]}}`+"\n", f.now)

	// A teammate waiting on a task it started that still runs is in flight,
	// whatever it said; one whose task ended and never reached it is stalled.
	got := f.draw([]stopBackgroundTask{teamTask("Watching a PR"), teamTask("Lost its result")}, f.now)
	assert.True(t, isSpinner(got), got)
	assert.Contains(t, got, "1 진행 중 · Watching a PR (30분) · ⚠ 1 멈춤")
	// Its result delivered, or nothing started: idle, left out.
	assert.Equal(t, "", f.draw([]stopBackgroundTask{teamTask("Got its result"), teamTask("Idle and says so")}, f.now))
	// A tool in progress works however long it takes; a tool result the model
	// never answered is stalled after ten minutes.
	assert.Contains(t, f.draw([]stopBackgroundTask{teamTask("Running a tool"), teamTask("Model silent")}, f.now),
		"1 진행 중 · Running a tool (30분) · ⚠ 1 멈춤")

	// Stopped by an API error (a usage limit): stalled at once.
	assert.Equal(t, "⚠ 1 멈춤 · Hit the limit (30분)", f.draw([]stopBackgroundTask{teamTask("Hit the limit")}, f.now))

	// A subagent with the same description is not the teammate; two teammates
	// with one description cannot be told apart and keep the static display.
	f.touch(filepath.Join(f.subagents, "agent-s1.meta.json"), `{"description":"Idle and says so","taskKind":"local_agent"}`, f.now)
	f.touch(filepath.Join(f.subagents, "agent-s1.jsonl"), message("assistant", "tool_use", toolUse), f.now)
	assert.Equal(t, "", f.draw([]stopBackgroundTask{teamTask("Idle and says so")}, f.now))
	f.teammate("w7", "Lost its result", message("assistant", "tool_use", toolUse), f.now)
	assert.True(t, strings.HasPrefix(f.draw([]stopBackgroundTask{teamTask("Lost its result")}, f.now), "⏳ 1 진행 중"))
}

func TestStatuslineLiveness_TasksTeammatesStartedAreJudgedByThem(t *testing.T) {
	f := newLivenessFixture(t)
	old := f.now.Add(-40 * time.Minute)
	f.output("bteam", "[exited with code 0]", old)
	// The session records a task a teammate started, and the teammate.
	tasks := []stopBackgroundTask{shellTask("bteam", "teammate watcher"), teamTask("Watcher owner")}
	queued := `{"type":"attachment","attachment":{"type":"queued_command","prompt":"<task-notification><task-id>bteam</task-id></task-notification>"}}` + "\n"

	// Its notification went to the teammate; the idle session never sees it.
	f.teammate("w1", "Watcher owner", launched("bteam")+queued+message("assistant", "end_turn", text("merged")), old)
	assert.Equal(t, "", f.draw(tasks, f.now))
	// Not delivered to it yet while it is inside a tool call: on its way.
	f.teammate("w1", "Watcher owner", launched("bteam")+message("assistant", "tool_use", toolUse), f.now)
	assert.Contains(t, f.draw(tasks, f.now), "2 진행 중")
	// Never delivered and the teammate idle: both stalled.
	f.teammate("w1", "Watcher owner", launched("bteam")+message("assistant", "end_turn", text("waiting")), old)
	assert.Equal(t, "⚠ 2 멈춤 · teammate watcher (30분)", f.draw(tasks, f.now))
	// Taken out of the session's queue for the teammate: delivered.
	f.session(message("assistant", "end_turn", text("idle"))+`{"type":"queue-operation","operation":"remove","content":"<task-notification><task-id>bteam</task-id></task-notification>"}`+"\n", f.now)
	assert.Equal(t, "⚠ 1 멈춤 · Watcher owner (30분)", f.draw(tasks, f.now), "the shell is handed over; the teammate's own transcript still lacks it")
	f.session(message("assistant", "end_turn", text("idle")), old)
	// Stopped by the teammate itself: no notification follows, so both are done.
	stop := `{"type":"assistant","message":{"stop_reason":"tool_use","content":[{"type":"tool_use","name":"TaskStop","input":{"task_id":"bteam"}}]}}` + "\n"
	f.teammate("w1", "Watcher owner", launched("bteam")+stop+message("assistant", "end_turn", text("stopped it")), old)
	assert.Equal(t, "", f.draw(tasks, f.now))
}

func TestStatuslineLiveness_OnlyAnnouncedTasksAreLaunched(t *testing.T) {
	f := newLivenessFixture(t)
	old := f.now.Add(-40 * time.Minute)
	f.output("bother", "[exited with code 0]", old)
	f.output("bmoved", "[exited with code 0]", old)
	result := func(s string) string {
		data, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{
			"content": []map[string]any{{"type": "tool_result", "content": []map[string]string{{"type": "text", "text": s}}}}}})
		return string(data) + "\n"
	}
	idle := message("assistant", "end_turn", text("done"))
	// A result that quotes another agent's launch line did not start that task.
	f.teammate("w1", "Reads logs", result("grep: Command running in background with ID: bother. Output")+idle, old)
	assert.Equal(t, "", f.draw([]stopBackgroundTask{teamTask("Reads logs")}, f.now))
	// A call moved to the background at its timeout did start one.
	f.teammate("w2", "Long test", result("Command did not complete within its 600s timeout and was moved to the background (ID: bmoved). Output")+idle, old)
	assert.Equal(t, "⚠ 1 멈춤 · Long test (30분)", f.draw([]stopBackgroundTask{teamTask("Long test")}, f.now))
}
