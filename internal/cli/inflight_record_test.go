package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// useInflightDir points the in-flight records at dir for one test.
func useInflightDir(t *testing.T, dir string) {
	t.Helper()
	saved := inflightDir
	inflightDir = dir
	t.Cleanup(func() { inflightDir = saved })
}

func inflightInput(session string, tasks ...stopBackgroundTask) stopHookInput {
	return stopHookInput{SessionID: session, BackgroundTasks: tasks}
}

func TestInflightRecord_KeepsFirstSeenPerTaskID(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "inflight")
	useInflightDir(t, dir)
	t0 := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(12 * time.Minute)

	first := recordInflight(inflightInput("s1", stopBackgroundTask{ID: "a", Type: "shell", Command: "gh pr checks 434 --watch"}), t0)
	require.NotNil(t, first)
	assert.Equal(t, t0, first.Tasks[0].FirstSeen)

	second := recordInflight(inflightInput("s1",
		stopBackgroundTask{ID: "a", Type: "shell", Command: "gh pr checks 434 --watch"},
		stopBackgroundTask{ID: "b", Type: "subagent", AgentType: "reviewer", Description: "Review the change"}), t1)
	require.NotNil(t, second)
	require.Len(t, second.Tasks, 2)
	assert.Equal(t, t0, second.Tasks[0].FirstSeen, "a task seen before keeps its first sighting")
	assert.Equal(t, t1, second.Tasks[1].FirstSeen, "a new task starts now")
	assert.Equal(t, "reviewer: Review the change", second.Tasks[1].Label)

	loaded := loadInflight("s1")
	require.NotNil(t, loaded)
	assert.True(t, loaded.RecordedAt.Equal(t1))
	assert.True(t, loaded.Tasks[0].FirstSeen.Equal(t0))

	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, "s1.json"))
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
		info, err = os.Stat(dir)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())
	}

	// An id that is stored cleaned (too long, inner spaces) keeps its first sighting too.
	long := stopBackgroundTask{ID: strings.Repeat("t", 130) + "  x", Type: "shell", Command: "sleep 1"}
	recordInflight(inflightInput("s2", long), t0)
	again := recordInflight(inflightInput("s2", long), t1)
	require.NotNil(t, again)
	assert.Equal(t, t0, again.Tasks[0].FirstSeen)

	// The task finished: a later stop drops it, and an empty set is still written.
	third := recordInflight(inflightInput("s1"), t1.Add(time.Minute))
	require.NotNil(t, third)
	data, err := os.ReadFile(filepath.Join(dir, "s1.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), `"tasks":[]`)
	assert.Contains(t, string(data), `"crons":[]`)
}

func TestInflightRecord_RefusesUnsafeSessionIDs(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "inflight")
	useInflightDir(t, dir)
	task := stopBackgroundTask{ID: "a", Type: "shell", Command: "sleep 60"}
	for _, id := range []string{"../x", "a/b", "", "x.y", "..", strings.Repeat("a", 129), "a b"} {
		assert.Nil(t, recordInflight(inflightInput(id, task), time.Now()), id)
	}
	_, err := os.Stat(dir)
	assert.True(t, os.IsNotExist(err), "nothing was written for a refused id")
	_, err = os.Stat(filepath.Join(root, "x.json"))
	assert.True(t, os.IsNotExist(err), "../x did not escape the directory")

	// Positive control: a well-formed id in the same setup is recorded.
	require.NotNil(t, recordInflight(inflightInput("ok-1_A", task), time.Now()))
	_, err = os.Stat(filepath.Join(dir, "ok-1_A.json"))
	assert.NoError(t, err)

	// A Codex stop (turn_id set) is not recorded either.
	codex := inflightInput("codex1", task)
	codex.TurnID = "t1"
	assert.Nil(t, recordInflight(codex, time.Now()))
	_, err = os.Stat(filepath.Join(dir, "codex1.json"))
	assert.True(t, os.IsNotExist(err))
}

func TestInflightRecord_LabelsAndCrons(t *testing.T) {
	long := strings.Repeat("가", 120)
	in := stopHookInput{SessionID: "s", BackgroundTasks: []stopBackgroundTask{
		{ID: "1", Type: "shell", Command: "go test ./...\n\x1b[31m  -run X"},
		{ID: "2", Type: "monitor", Description: "wait for CI"},
		{ID: "3", Type: "workflow", Name: "release", Description: "ignored"},
		{ID: "4", Type: "MCP task", Server: "srv", Tool: "t", Description: "index repo‮"},
		{ID: "5", Type: "teammate", Description: long},
		{ID: "6", Type: "subagent", AgentType: "explorer"},
	}, SessionCrons: []json.RawMessage{json.RawMessage(`{"id":"c1","schedule":"*/5 * * * *","recurring":true,"prompt":"check\nCI"}`)}}
	rec := buildInflightRecord(in, nil, time.Now())
	var labels []string
	for _, task := range rec.Tasks {
		labels = append(labels, task.Label)
	}
	require.Len(t, labels, 6)
	assert.Equal(t, "go test ./... [31m -run X", labels[0])
	assert.Equal(t, "wait for CI", labels[1])
	assert.Equal(t, "release", labels[2])
	assert.Equal(t, "index repo", labels[3])
	assert.Equal(t, 80, utf8.RuneCountInString(labels[4]))
	assert.True(t, strings.HasSuffix(labels[4], "…"))
	assert.Equal(t, "explorer", labels[5])
	require.Len(t, rec.Crons, 1)
	assert.Equal(t, inflightCron{Schedule: "*/5 * * * *", Recurring: true, Label: "check CI"}, rec.Crons[0])
}

// A field of an unexpected type must not break the decode of the payload
// the rest of the gate reads.
func TestStopBackgroundTask_DecodesLeniently(t *testing.T) {
	var in stopHookInput
	_ = json.Unmarshal([]byte(`{"session_id":"s","background_tasks":[{"id":"a","type":"shell","status":3,"command":"x"}],"cwd":"/w"}`), &in) // the error is ignored, as runVerifyStop does
	assert.Equal(t, "/w", in.Cwd)
	require.Len(t, in.BackgroundTasks, 1)
	assert.Equal(t, stopBackgroundTask{ID: "a", Type: "shell", Command: "x"}, in.BackgroundTasks[0])
}

func TestInflightRecord_PrunesWeekOldRecords(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "inflight")
	useInflightDir(t, dir)
	now := time.Now()
	require.NotNil(t, recordInflight(inflightInput("old"), now))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("x"), 0o600))
	old := now.Add(-8 * 24 * time.Hour)
	for _, name := range []string{"old.json", "keep.txt"} {
		require.NoError(t, os.Chtimes(filepath.Join(dir, name), old, old))
	}
	require.NotNil(t, recordInflight(inflightInput("fresh"), now))

	_, err := os.Stat(filepath.Join(dir, "old.json"))
	assert.True(t, os.IsNotExist(err), "a week-old record is removed")
	for _, name := range []string{"fresh.json", "keep.txt"} {
		_, err := os.Stat(filepath.Join(dir, name))
		assert.NoError(t, err, "%s is kept", name)
	}
}

func TestInflightRecord_PrunesRewakeAndTeammateState(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "inflight")
	useInflightDir(t, dir)
	now := time.Now()
	require.NotNil(t, recordInflight(inflightInput("s1"), now))
	old := now.Add(-8 * 24 * time.Hour)
	stale := []string{"s0.rewake", "s0.rewoke", "s0.rewoke-team", "s0.0123456789abcdef.teammate"}
	kept := []string{"s0.notes", "s0.0123.teammate", "s0.rewake.bak"}
	for _, name := range append(append([]string{}, stale...), kept...) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600))
		require.NoError(t, os.Chtimes(filepath.Join(dir, name), old, old))
	}
	require.NotNil(t, recordInflight(inflightInput("s2"), now))
	for _, name := range stale {
		assert.NoFileExists(t, filepath.Join(dir, name), "a week-old %s is removed", name)
	}
	for _, name := range kept {
		assert.FileExists(t, filepath.Join(dir, name), "%s is not a state file name", name)
	}
}

// Claude Code sends a description with every shell task; a command that
// opens with `cd <long path> &&` must not hide it (seen in a real wake on
// 2026-12-10, which named only the cd prefix three times).
func TestInflightLabel_ShellPrefersDescription(t *testing.T) {
	cmd := "cd /Users/someone/work/project/.claude/worktrees/agent-1 && cargo test --workspace"
	assert.Equal(t, "Run the workspace tests", stopBackgroundTask{Type: "shell", Command: cmd, Description: "Run the workspace tests"}.label())
	// A Monitor tool watch arrives as a shell task with its until loop.
	assert.Equal(t, "Wait for CI", stopBackgroundTask{Type: "shell", Command: "until gh run view 7; do sleep 30; done", Description: "Wait for CI"}.label())
	assert.Contains(t, stopBackgroundTask{Type: "shell", Command: cmd}.label(), "cd /Users/someone")
}
