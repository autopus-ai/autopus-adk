package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// livenessFixture lays out what Claude Code leaves on disk: task output files
// under <base>/<project>/<session>/tasks and a session transcript with its
// subagents directory.
type livenessFixture struct {
	t          *testing.T
	tasks      string
	transcript string
	subagents  string
	cwd        string
	now        time.Time
}

func newLivenessFixture(t *testing.T) *livenessFixture {
	t.Helper()
	parent := t.TempDir()
	useInflightDir(t, filepath.Join(parent, "inflight"))
	base := filepath.Join(parent, "claude-tmp")
	projects := filepath.Join(parent, "projects")
	prevBase, prevProjects := inflightTaskBase, inflightProjectsDir
	inflightTaskBase = func() string { return base }
	inflightProjectsDir = func() string { return projects }
	t.Cleanup(func() { inflightTaskBase, inflightProjectsDir = prevBase, prevProjects })
	f := &livenessFixture{t: t, tasks: filepath.Join(base, "-proj", "other-session", "tasks"),
		transcript: filepath.Join(projects, "-proj", "live.jsonl"), cwd: languageProject(t, "ko", nil), now: time.Now()}
	f.subagents = filepath.Join(strings.TrimSuffix(f.transcript, ".jsonl"), "subagents")
	require.NoError(t, os.MkdirAll(f.tasks, 0o700))
	require.NoError(t, os.MkdirAll(f.subagents, 0o700))
	f.session(message("assistant", "end_turn", text("done for now")), f.now.Add(-time.Hour))
	return f
}

func (f *livenessFixture) touch(path, body string, at time.Time) {
	f.t.Helper()
	require.NoError(f.t, os.WriteFile(path, []byte(body), 0o600))
	require.NoError(f.t, os.Chtimes(path, at, at))
}

// session writes the session transcript.
func (f *livenessFixture) session(body string, at time.Time) { f.touch(f.transcript, body, at) }

// output writes a background task's output file, ended with end ("" while running).
func (f *livenessFixture) output(id, end string, at time.Time) {
	body := "running\n"
	if end != "" {
		body += "\n" + end + "\n"
	}
	f.touch(filepath.Join(f.tasks, id+".output"), body, at)
}

func message(kind, stop string, content ...map[string]string) string {
	data, _ := json.Marshal(map[string]any{"type": kind, "message": map[string]any{"stop_reason": stop, "content": content}})
	return string(data) + "\n"
}

func text(s string) map[string]string { return map[string]string{"type": "text", "text": s} }

var toolUse = map[string]string{"type": "tool_use"}

// notification is a task notification delivered as a user message.
func notification(id string) string {
	data, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user",
		"content": "<task-notification>\n<task-id>" + id + "</task-id>\n<status>completed</status>\n</task-notification>"}})
	return string(data) + "\n"
}

// launched is the tool result that announces a background task.
func launched(id string) string {
	data, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user",
		"content": []map[string]string{{"type": "tool_result", "content": "Command running in background with ID: " + id + ". Output is being written to: x"}}}})
	return string(data) + "\n"
}

func (f *livenessFixture) teammate(name, description, transcript string, at time.Time) {
	meta, _ := json.Marshal(map[string]string{"description": description, "taskKind": "in_process_teammate"})
	f.touch(filepath.Join(f.subagents, "agent-"+name+".meta.json"), string(meta), at)
	f.touch(filepath.Join(f.subagents, "agent-"+name+".jsonl"), transcript, at)
}

func (f *livenessFixture) draw(tasks []stopBackgroundTask, at time.Time) string {
	f.t.Helper()
	recordInflight(stopHookInput{SessionID: "live", BackgroundTasks: tasks}, f.now.Add(-30*time.Minute))
	payload, _ := json.Marshal(map[string]string{"session_id": "live", "cwd": f.cwd, "transcript_path": f.transcript})
	return statuslineInflight(strings.NewReader(string(payload)), "", at)
}

func shellTask(id, desc string) stopBackgroundTask {
	return stopBackgroundTask{ID: id, Type: "shell", Description: desc, Command: "go test ./..."}
}

func teamTask(desc string) stopBackgroundTask {
	return stopBackgroundTask{ID: "t" + strings.ToLower(strings.ReplaceAll(desc, " ", "")), Type: "teammate", Description: desc}
}

func isSpinner(s string) bool {
	for _, frame := range inflightSpinner {
		if strings.HasPrefix(s, frame+" ") {
			return true
		}
	}
	return false
}

func TestStatuslineLiveness_RunningShellTurns(t *testing.T) {
	f := newLivenessFixture(t)
	f.output("brun1", "", f.now.Add(-20*time.Minute))
	tasks := []stopBackgroundTask{shellTask("brun1", "tests")}

	first, second := f.draw(tasks, f.now), f.draw(tasks, f.now.Add(5*time.Second))
	assert.True(t, isSpinner(first), first)
	assert.Contains(t, first, "1 진행 중 · tests")
	assert.NotEqual(t, first[:strings.Index(first, " ")], second[:strings.Index(second, " ")], "the glyph moves between draws")

	// Nothing on disk for the task, or an output file that cannot be read:
	// the old static display.
	assert.True(t, strings.HasPrefix(f.draw([]stopBackgroundTask{shellTask("bnofile", "x")}, f.now), "⏳ 1 진행 중"))
	f.output("blocked", "[exited with code 0]", f.now.Add(-time.Hour))
	require.NoError(t, os.Chmod(filepath.Join(f.tasks, "blocked.output"), 0))
	if readTail(filepath.Join(f.tasks, "blocked.output"), 8) == nil { // root reads anything
		assert.True(t, strings.HasPrefix(f.draw([]stopBackgroundTask{shellTask("blocked", "x")}, f.now), "⏳ 1 진행 중"))
	}
}

func TestStatuslineLiveness_EndedShellsWhoseResultNeverArrived(t *testing.T) {
	f := newLivenessFixture(t)
	tasks := []stopBackgroundTask{shellTask("bend1", "unit tests"), shellTask("bend2", "lint"), shellTask("bend3", "e2e")}
	f.output("bend1", "[exited with code 0]", f.now.Add(-5*time.Minute))
	f.output("bend2", "[exited with code 1]", f.now.Add(-5*time.Minute))
	f.output("bend3", "[killed]", f.now.Add(-5*time.Minute))
	// The session wrote after they ended, but none of their notifications
	// reached it: a queued but never delivered one is not a delivery.
	f.session(message("assistant", "end_turn", text("idle"))+`{"type":"queue-operation","operation":"enqueue","content":"<task-notification><task-id>bend1</task-id></task-notification>"}`+"\n", f.now)
	assert.Equal(t, "⚠ 3 멈춤 · unit tests (30분)", f.draw(tasks, f.now))

	// Two running again and one ended: counted apart.
	f.output("bend1", "", f.now)
	f.output("bend2", "", f.now)
	got := f.draw(tasks, f.now)
	assert.True(t, isSpinner(got), got)
	assert.Contains(t, got, "2 진행 중 · unit tests (30분) · ⚠ 1 멈춤")
}

func TestStatuslineLiveness_DeliveryAndBusySession(t *testing.T) {
	f := newLivenessFixture(t)
	tasks := []stopBackgroundTask{shellTask("bre1", "build")}
	f.output("bre1", "", f.now.Add(-10*time.Minute))
	require.Contains(t, f.draw(tasks, f.now), "1 진행 중")

	// It ends after the stop with no new Stop hook: in flight for a short
	// grace, then stalled while the session sits idle.
	f.output("bre1", "[exited with code 0]", f.now)
	assert.Contains(t, f.draw(tasks, f.now.Add(30*time.Second)), "1 진행 중")
	assert.Equal(t, "⚠ 1 멈춤 · build (33분)", f.draw(tasks, f.now.Add(3*time.Minute)))

	// Inside a long tool call the notification waits in the queue: in flight.
	f.session(message("assistant", "tool_use", toolUse), f.now)
	assert.Contains(t, f.draw(tasks, f.now.Add(9*time.Minute)), "1 진행 중")

	// Delivered as a user message, or as a queued command during a turn: done.
	f.session(notification("bre1")+message("assistant", "end_turn", text("ok")), f.now)
	assert.Equal(t, "", f.draw(tasks, f.now.Add(3*time.Minute)))
	f.session(`{"type":"attachment","attachment":{"type":"queued_command","prompt":"<task-notification><task-id>bre1</task-id></task-notification>"}}`+"\n"+
		message("assistant", "end_turn", text("ok")), f.now)
	assert.Equal(t, "", f.draw(tasks, f.now.Add(3*time.Minute)))
}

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

func TestStatuslineLiveness_Subagents(t *testing.T) {
	f := newLivenessFixture(t)
	agent := filepath.Join(f.subagents, "agent-a1.jsonl")
	write := func(body, meta string, at time.Time) {
		f.touch(agent, body, at)
		f.touch(filepath.Join(f.subagents, "agent-a1.meta.json"), meta, at)
	}
	require.NoError(t, os.Symlink(agent, filepath.Join(f.tasks, "a1.output")))
	task := []stopBackgroundTask{{ID: "a1", Type: "subagent", AgentType: "reviewer", Description: "review"}}

	// Handed back through a tool and finished: its last line is a tool result,
	// which is not an unanswered call. Not delivered to an idle session: stalled.
	handback := message("assistant", "tool_use", toolUse) + message("user", "", map[string]string{"type": "tool_result"})
	write(handback, `{"finished":true}`, f.now.Add(-5*time.Minute))
	assert.Equal(t, "⚠ 1 멈춤 · reviewer: review (30분)", f.draw(task, f.now))
	write(handback+`{"type":"attachment","attachment":{"type":"hook_success","hookEvent":"SubagentStop"}}`+"\n", `{}`, f.now.Add(-20*time.Minute))
	assert.Equal(t, "⚠ 1 멈춤 · reviewer: review (30분)", f.draw(task, f.now))
	// Delivered: done.
	f.session(notification("a1")+message("assistant", "end_turn", text("ok")), f.now)
	assert.Equal(t, "", f.draw(task, f.now))

	// Still working.
	write(message("assistant", "tool_use", toolUse), `{}`, f.now)
	assert.Contains(t, f.draw(task, f.now), "1 진행 중 · reviewer: review")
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

func TestStatuslineLiveness_QuotedNotificationIsNotADelivery(t *testing.T) {
	f := newLivenessFixture(t)
	f.output("bq", "[exited with code 0]", f.now.Add(-time.Hour))
	quoted, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"content": []map[string]string{
		{"type": "tool_result", "content": "cat out: <task-notification><task-id>bq</task-id></task-notification>"}}}})
	f.session(string(quoted)+"\n"+message("assistant", "end_turn", text("idle")), f.now.Add(-time.Hour))
	assert.Equal(t, "⚠ 1 멈춤 · quoted (30분)", f.draw([]stopBackgroundTask{shellTask("bq", "quoted")}, f.now))
}

func TestStatuslineLiveness_SessionFlagFindsTheTranscript(t *testing.T) {
	f := newLivenessFixture(t)
	f.teammate("w1", "Idle", message("assistant", "end_turn", text("done")), f.now.Add(-time.Hour))
	f.output("brun", "", f.now)
	recordInflight(stopHookInput{SessionID: "live", BackgroundTasks: []stopBackgroundTask{teamTask("Idle"), shellTask("brun", "tests")}}, f.now)
	got := statuslineInflight(strings.NewReader(""), "live", f.now)
	assert.Contains(t, got, "1 in flight · tests", "the idle teammate is judged through the transcript found by session id")
}

func TestStatuslineLiveness_TurnEndLineDropsIdleTeammates(t *testing.T) {
	f := newLivenessFixture(t)
	old := f.now.Add(-40 * time.Minute)
	f.output("blost", "[exited with code 0]", old)
	f.teammate("w1", "Lost its result", launched("blost")+message("assistant", "end_turn", text("waiting")), old)
	f.teammate("w2", "Finished work", message("assistant", "end_turn", text("Done.")), old)
	f.output("brun9", "", f.now)
	in := stopHookInput{SessionID: "turnend", Cwd: f.cwd, TranscriptPath: f.transcript, BackgroundTasks: []stopBackgroundTask{
		teamTask("Lost its result"), teamTask("Finished work"), shellTask("brun9", "tests"),
	}}
	out := withInflight(in, nil, stopHookOutput{}, f.now)
	assert.Equal(t, "⏳ 진행 중 1개: tests\n⚠ 멈춤 1개: Lost its result", out.SystemMessage)

	// Only idle teammates: no line at all.
	in.BackgroundTasks = in.BackgroundTasks[1:2]
	assert.Equal(t, "", withInflight(in, nil, stopHookOutput{}, f.now).SystemMessage)
}

// The statusline script shows a segment only when it starts with a marker it
// knows; every glyph the segment can start with must be in that list.
func TestStatuslineLiveness_ScriptKnowsEveryMarker(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "content", "statusline.sh"))
	require.NoError(t, err)
	var cases string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, `"⏳ "*`) {
			cases = line
		}
	}
	require.NotEmpty(t, cases, "the script's marker case")
	for _, marker := range append([]string{"⏳", "⚠"}, inflightSpinner...) {
		assert.Contains(t, cases, `"`+marker+` "*`, marker)
	}
}
