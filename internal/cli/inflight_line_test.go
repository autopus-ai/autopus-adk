package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func inflightPayload(cwd string) stopHookInput {
	return stopHookInput{SessionID: "line1", Cwd: cwd,
		BackgroundTasks: []stopBackgroundTask{
			{ID: "w", Type: "shell", Command: "gh pr checks 434 --watch"},
			{ID: "r", Type: "subagent", AgentType: "reviewer"},
		},
		SessionCrons: []json.RawMessage{json.RawMessage(`{"id":"c","schedule":"*/5 * * * *","prompt":"x"}`)}}
}

// stopInflight is what one Claude Code stop does: record, then decorate.
func stopInflight(in stopHookInput, out stopHookOutput, now time.Time) stopHookOutput {
	return withInflight(in, recordInflightUnlessOff(in, now), out, now)
}

func TestWithInflight_TurnEndLineInConfiguredLanguage(t *testing.T) {
	useInflightDir(t, filepath.Join(t.TempDir(), "inflight"))
	t0 := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	ko := languageProject(t, "ko", nil)
	in := inflightPayload(ko)
	// The watcher was first seen 12 minutes before the reviewer started.
	stopInflight(stopHookInput{SessionID: in.SessionID, BackgroundTasks: in.BackgroundTasks[:1]}, stopHookOutput{}, t0)
	out := stopInflight(in, stopHookOutput{}, t0.Add(12*time.Minute))
	assert.Equal(t, "⏳ 진행 중 3개: gh pr checks 434 --watch (12분) · reviewer · 예약 깨우기 1개", out.SystemMessage)

	en := languageProject(t, "en", nil)
	in.Cwd = en
	out = stopInflight(in, stopHookOutput{SystemMessage: "auto verify stop: note"}, t0.Add(75*time.Minute))
	assert.Equal(t, "auto verify stop: note\n⏳ 3 in flight: gh pr checks 434 --watch (1h) · reviewer (1h) · 1 scheduled wakeup", out.SystemMessage)

	in.Cwd = t.TempDir() // no autopus.yaml: English
	out = stopInflight(in, stopHookOutput{}, t0.Add(75*time.Minute))
	assert.True(t, strings.HasPrefix(out.SystemMessage, "⏳ 3 in flight: "), out.SystemMessage)
}

func TestWithInflight_NoLineOnBlockOrWhenIdleOrOff(t *testing.T) {
	useInflightDir(t, filepath.Join(t.TempDir(), "inflight"))
	now := time.Now()
	in := inflightPayload(t.TempDir())

	// Positive control: the same payload, not blocked, gets the line.
	require.Contains(t, stopInflight(in, stopHookOutput{}, now).SystemMessage, "⏳")

	block := stopHookOutput{Decision: "block", Reason: "tests fail"}
	assert.Equal(t, block, stopInflight(in, block, now), "a block is not decorated")

	idle := stopHookInput{SessionID: "line1", Cwd: in.Cwd}
	assert.Equal(t, stopHookOutput{}, stopInflight(idle, stopHookOutput{}, now))
	assert.Equal(t, []inflightTask{}, loadInflight("line1").Tasks, "the idle stop still recorded an empty set")

	codex := in
	codex.TurnID = "t"
	assert.Equal(t, stopHookOutput{}, stopInflight(codex, stopHookOutput{}, now))

	t.Setenv("AUTOPUS_INFLIGHT", "off")
	in.SessionID = "off1"
	assert.Equal(t, stopHookOutput{}, stopInflight(in, stopHookOutput{}, now))
	assert.Nil(t, loadInflight("off1"), "the switch turns the record off too")
}

func TestInflightLine_CapsAtThreeItems(t *testing.T) {
	now := time.Now()
	rec := inflightRecord{Crons: []inflightCron{{}, {}}}
	for _, id := range []string{"a", "b", "c", "d"} {
		rec.Tasks = append(rec.Tasks, inflightTask{ID: id, Label: "job " + id, FirstSeen: now.Add(-30 * time.Second)})
	}
	assert.Equal(t, "⏳ 진행 중 6개: job a · job b · job c 외 3개", inflightLine(rec, true, now))
	assert.Equal(t, "⏳ 6 in flight: job a · job b · job c +3 more", inflightLine(rec, false, now))
	assert.Equal(t, "", inflightLine(inflightRecord{}, false, now))
}

func TestInflightElapsed(t *testing.T) {
	now := time.Now()
	assert.Equal(t, "", inflightElapsed(now.Add(-59*time.Second), now, true))
	assert.Equal(t, "1분", inflightElapsed(now.Add(-time.Minute), now, true))
	assert.Equal(t, "59m", inflightElapsed(now.Add(-59*time.Minute), now, false))
	assert.Equal(t, "2시간", inflightElapsed(now.Add(-150*time.Minute), now, true))
	assert.Equal(t, "", inflightElapsed(time.Time{}, now, false))
}

func runStatuslineInflight(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	cmd := newStatuslineCmd()
	cmd.SetArgs(append([]string{"inflight"}, args...))
	cmd.SetIn(strings.NewReader(stdin))
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.Execute())
	return out.String()
}

func TestStatuslineInflight_PrintsSegmentOrNothing(t *testing.T) {
	parent := t.TempDir()
	useInflightDir(t, filepath.Join(parent, "inflight"))
	ko := languageProject(t, "ko", nil)
	now := time.Now()
	in := inflightPayload(ko)
	in.SessionID = "sl1"
	recordInflight(stopHookInput{SessionID: "sl1", BackgroundTasks: in.BackgroundTasks[:1]}, now.Add(-5*time.Minute))
	recordInflight(in, now)
	payload := `{"session_id":"sl1","cwd":` + strings.ReplaceAll(`"`+ko+`"`, `\`, `\\`) + `,"model":{"display_name":"Opus"}}`

	assert.Equal(t, "⏳ 3 진행 중 · gh pr checks 434 --watch (5분)", runStatuslineInflight(t, payload))
	assert.Equal(t, "⏳ 3 in flight · gh pr checks 434 --watch (5m)", runStatuslineInflight(t, "", "--session", "sl1"))

	// Silence: unknown session, unsafe id, garbage, an empty set, a stale record, the switch.
	assert.Equal(t, "", runStatuslineInflight(t, `{"session_id":"nobody"}`))
	// A valid record sits where ../sl1 would reach; the id guard, not a
	// missing file, keeps it silent.
	data, err := os.ReadFile(filepath.Join(inflightDir, "sl1.json"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(parent, "sl1.json"), data, 0o600))
	assert.Equal(t, "", runStatuslineInflight(t, `{"session_id":"../sl1"}`))
	assert.Equal(t, "", runStatuslineInflight(t, `not json`))
	recordInflight(stopHookInput{SessionID: "empty"}, now)
	assert.Equal(t, "", runStatuslineInflight(t, `{"session_id":"empty"}`))
	recordInflight(stopHookInput{SessionID: "stale", BackgroundTasks: in.BackgroundTasks}, now.Add(-25*time.Hour))
	assert.Equal(t, "", runStatuslineInflight(t, `{"session_id":"stale"}`))
	t.Setenv("AUTOPUS_INFLIGHT", "off")
	assert.Equal(t, "", runStatuslineInflight(t, payload))
}

func TestStatuslineInflight_IsRegistered(t *testing.T) {
	cmd, _, err := NewRootCmd().Find([]string{"statusline", "inflight"})
	require.NoError(t, err)
	assert.Equal(t, "inflight", cmd.Name())
}
