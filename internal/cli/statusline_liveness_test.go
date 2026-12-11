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
	base       string
	tasks      string
	transcript string
	cwd        string
	now        time.Time
}

func newLivenessFixture(t *testing.T) *livenessFixture {
	t.Helper()
	parent := t.TempDir()
	useInflightDir(t, filepath.Join(parent, "inflight"))
	base := filepath.Join(parent, "claude-tmp")
	prev := inflightTaskBase
	inflightTaskBase = func() string { return base }
	t.Cleanup(func() { inflightTaskBase = prev })
	f := &livenessFixture{t: t, base: base, tasks: filepath.Join(base, "-proj", "sess-dir", "tasks"),
		transcript: filepath.Join(parent, "projects", "sess.jsonl"), cwd: languageProject(t, "ko", nil), now: time.Now()}
	require.NoError(t, os.MkdirAll(f.tasks, 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(strings.TrimSuffix(f.transcript, ".jsonl"), "subagents"), 0o700))
	f.touch(f.transcript, "{}\n", f.now.Add(-time.Hour))
	return f
}

func (f *livenessFixture) touch(path, body string, at time.Time) {
	f.t.Helper()
	require.NoError(f.t, os.WriteFile(path, []byte(body), 0o600))
	require.NoError(f.t, os.Chtimes(path, at, at))
}

// shell writes a background shell's output file, ended or not, last written at.
func (f *livenessFixture) shell(id string, exited bool, at time.Time) {
	body := "running\n"
	if exited {
		body += "\n[exited with code 0]\n"
	}
	f.touch(filepath.Join(f.tasks, id+".output"), body, at)
}

// message is one transcript line.
func message(kind, stop string, content ...map[string]string) string {
	data, _ := json.Marshal(map[string]any{"type": kind, "message": map[string]any{"stop_reason": stop, "content": content}})
	return string(data) + "\n"
}

func text(s string) map[string]string { return map[string]string{"type": "text", "text": s} }

const hookLine = `{"type":"attachment","attachment":{"type":"hook_success"}}` + "\n"

// teammate writes a teammate's meta file and transcript.
func (f *livenessFixture) teammate(name, description, transcript string, at time.Time) {
	dir := filepath.Join(strings.TrimSuffix(f.transcript, ".jsonl"), "subagents")
	meta, _ := json.Marshal(map[string]string{"description": description, "taskKind": "in_process_teammate"})
	f.touch(filepath.Join(dir, "agent-"+name+".meta.json"), string(meta), at)
	f.touch(filepath.Join(dir, "agent-"+name+".jsonl"), transcript, at)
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
	f.shell("brun1", false, f.now.Add(-20*time.Minute))
	tasks := []stopBackgroundTask{shellTask("brun1", "tests")}

	first, second := f.draw(tasks, f.now), f.draw(tasks, f.now.Add(5*time.Second))
	assert.True(t, isSpinner(first), first)
	assert.Contains(t, first, "1 진행 중 · tests")
	assert.NotEqual(t, first[:strings.Index(first, " ")], second[:strings.Index(second, " ")], "the glyph moves between draws")

	// Nothing on disk for the task: the old static display.
	assert.True(t, strings.HasPrefix(f.draw([]stopBackgroundTask{shellTask("bnofile", "x")}, f.now), "⏳ 1 진행 중"))
}

func TestStatuslineLiveness_EndedShellsAreStalledNotInFlight(t *testing.T) {
	f := newLivenessFixture(t)
	tasks := []stopBackgroundTask{shellTask("bend1", "unit tests"), shellTask("bend2", "lint"), shellTask("bend3", "e2e")}
	for _, task := range tasks {
		f.shell(task.ID, true, f.now.Add(-5*time.Minute))
	}
	got := f.draw(tasks, f.now)
	assert.Equal(t, "⚠ 3 멈춤 · unit tests (30분)", got)
	assert.NotContains(t, got, "진행 중")

	// Two running and one ended: counted apart.
	f.shell("bend1", false, f.now)
	f.shell("bend2", false, f.now)
	got = f.draw(tasks, f.now)
	assert.True(t, isSpinner(got), got)
	assert.Contains(t, got, "2 진행 중 · unit tests (30분) · ⚠ 1 멈춤")
}

func TestStatuslineLiveness_RecheckedOnEveryDraw(t *testing.T) {
	f := newLivenessFixture(t)
	tasks := []stopBackgroundTask{shellTask("bre1", "build")}
	f.shell("bre1", false, f.now.Add(-10*time.Minute))
	require.Contains(t, f.draw(tasks, f.now), "1 진행 중")

	// It ends after the stop, with no new Stop hook: just ended is still in
	// flight while its notification may be on the way, then stalled.
	f.shell("bre1", true, f.now)
	assert.Contains(t, f.draw(tasks, f.now.Add(30*time.Second)), "1 진행 중")
	assert.Equal(t, "⚠ 1 멈춤 · build (33분)", f.draw(tasks, f.now.Add(3*time.Minute)))

	// The session wrote its transcript after the end: the result is being
	// handled, so the task is neither in flight nor stalled.
	f.touch(f.transcript, "{}\n", f.now.Add(time.Minute))
	assert.Equal(t, "", f.draw(tasks, f.now.Add(3*time.Minute)))
}

func TestStatuslineLiveness_Teammates(t *testing.T) {
	f := newLivenessFixture(t)
	old := f.now.Add(-40 * time.Minute)
	f.teammate("w1", "Waiting on tests", message("assistant", "end_turn", text("테스트 결과가 나오면 머지하겠습니다."))+hookLine, old)
	f.teammate("w2", "Finished work", message("assistant", "end_turn", text("Done: the fix is pushed."))+hookLine, old)
	f.teammate("w3", "Running a tool", message("assistant", "tool_use", map[string]string{"type": "tool_use"}), old)
	f.teammate("w4", "Model silent", message("user", "", map[string]string{"type": "tool_result"}), old)
	team := func(desc string) stopBackgroundTask {
		return stopBackgroundTask{ID: "t" + strings.ReplaceAll(strings.ToLower(desc), " ", ""), Type: "teammate", Description: desc}
	}

	// A subagent with the same description is not the teammate.
	dir := filepath.Join(strings.TrimSuffix(f.transcript, ".jsonl"), "subagents")
	f.touch(filepath.Join(dir, "agent-s1.meta.json"), `{"description":"Waiting on tests","taskKind":"local_agent"}`, f.now)
	f.touch(filepath.Join(dir, "agent-s1.jsonl"), message("assistant", "tool_use", map[string]string{"type": "tool_use"}), f.now)

	// A promise with nothing since: stalled. Idle with nothing pending: left out.
	assert.Equal(t, "⚠ 1 멈춤 · Waiting on tests (30분)", f.draw([]stopBackgroundTask{team("Waiting on tests"), team("Finished work")}, f.now))
	// A tool in progress is working however long it takes; a tool result the
	// model never answered is stalled after ten minutes.
	got := f.draw([]stopBackgroundTask{team("Running a tool"), team("Model silent")}, f.now)
	assert.True(t, isSpinner(got), got)
	assert.Contains(t, got, "1 진행 중 · Running a tool (30분) · ⚠ 1 멈춤")
	// The same promise made a moment ago is still in flight.
	f.teammate("w1", "Waiting on tests", message("assistant", "end_turn", text("테스트 결과가 나오면 머지하겠습니다.")), f.now)
	assert.Contains(t, f.draw([]stopBackgroundTask{team("Waiting on tests")}, f.now), "1 진행 중")
}

func TestStatuslineLiveness_FinishedSubagentNobodyPickedUp(t *testing.T) {
	f := newLivenessFixture(t)
	agent := filepath.Join(strings.TrimSuffix(f.transcript, ".jsonl"), "subagents", "agent-a1.jsonl")
	f.touch(agent, message("assistant", "end_turn", text("Review done: no findings.")), f.now.Add(-5*time.Minute))
	require.NoError(t, os.Symlink(agent, filepath.Join(f.tasks, "a1.output")))
	task := []stopBackgroundTask{{ID: "a1", Type: "subagent", AgentType: "reviewer", Description: "review"}}
	assert.Equal(t, "⚠ 1 멈춤 · reviewer: review (30분)", f.draw(task, f.now))

	f.touch(agent, message("assistant", "tool_use", map[string]string{"type": "tool_use"}), f.now)
	assert.Contains(t, f.draw(task, f.now), "1 진행 중 · reviewer: review")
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

func TestStatuslineLiveness_TurnEndLineDropsIdleTeammates(t *testing.T) {
	f := newLivenessFixture(t)
	old := f.now.Add(-40 * time.Minute)
	f.teammate("w1", "Waiting on tests", message("assistant", "end_turn", text("테스트 결과가 나오면 머지하겠습니다.")), old)
	f.teammate("w2", "Finished work", message("assistant", "end_turn", text("Done.")), old)
	f.shell("brun9", false, f.now)
	in := stopHookInput{SessionID: "turnend", Cwd: f.cwd, TranscriptPath: f.transcript, BackgroundTasks: []stopBackgroundTask{
		{ID: "tw1", Type: "teammate", Description: "Waiting on tests"},
		{ID: "tw2", Type: "teammate", Description: "Finished work"},
		shellTask("brun9", "tests"),
	}}
	out := withInflight(in, nil, stopHookOutput{}, f.now)
	assert.Equal(t, "⏳ 진행 중 1개: tests\n⚠ 멈춤 1개: Waiting on tests", out.SystemMessage)

	// Only idle teammates: no line at all.
	in.BackgroundTasks = in.BackgroundTasks[1:2]
	assert.Equal(t, "", withInflight(in, nil, stopHookOutput{}, f.now).SystemMessage)
}
