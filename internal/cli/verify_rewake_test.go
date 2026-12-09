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

// fakeRewakeClock advances on every sleep and calls onSleep with the new time.
type fakeRewakeClock struct {
	now     time.Time
	start   time.Time
	sleeps  int
	onSleep func(now time.Time)
}

func newFakeRewakeClock() *fakeRewakeClock {
	t0 := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	return &fakeRewakeClock{now: t0, start: t0}
}

func (c *fakeRewakeClock) clock() rewakeClock {
	return rewakeClock{now: func() time.Time { return c.now }, sleep: func(d time.Duration) {
		c.sleeps++
		c.now = c.now.Add(d)
		if c.onSleep != nil {
			c.onSleep(c.now)
		}
	}}
}

// rewakeFixture isolates the state directory and returns an idle transcript.
func rewakeFixture(t *testing.T) string {
	t.Helper()
	useInflightDir(t, filepath.Join(t.TempDir(), "inflight"))
	t.Setenv("AUTOPUS_REWAKE", "")
	t.Setenv("AUTOPUS_REWAKE_AFTER", "")
	t.Setenv("AUTOPUS_REWAKE_MINUTES", "")
	t.Setenv("CLAUDE_CODE_ENTRYPOINT", "cli")
	t.Setenv("CLAUDE_CODE_SESSION_ATTENDED", "1")
	path := filepath.Join(t.TempDir(), "s.jsonl")
	require.NoError(t, os.WriteFile(path, []byte("{}\n"), 0o600))
	old := time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)
	require.NoError(t, os.Chtimes(path, old, old))
	return path
}

func rewakePayload(t *testing.T, in stopHookInput) *bytes.Buffer {
	t.Helper()
	data, err := json.Marshal(in)
	require.NoError(t, err)
	return bytes.NewBuffer(data)
}

var buildTask = stopBackgroundTask{ID: "b1", Type: "shell", Command: "auto disk lease -- cargo test"}

func TestRewake_ArmsOnlyWhenSomethingIsLeftToWaitFor(t *testing.T) {
	cron := json.RawMessage(`{"schedule":"*/5 * * * *","prompt":"check"}`)
	cases := []struct {
		name string
		in   stopHookInput
		env  string
		wake bool
	}{
		{name: "shell task wakes", in: stopHookInput{BackgroundTasks: []stopBackgroundTask{buildTask}}, wake: true},
		{name: "promise wakes", in: stopHookInput{LastAssistantMessage: "Waiting for the build; I'll continue when it finishes."}, wake: true},
		{name: "nothing in flight"},
		{name: "promise to the user", in: stopHookInput{LastAssistantMessage: "Let me know once you decide and I'll continue."}},
		{name: "scheduled wakeup", in: stopHookInput{BackgroundTasks: []stopBackgroundTask{buildTask}, SessionCrons: []json.RawMessage{cron}}},
		{name: "teammates only", in: stopHookInput{BackgroundTasks: []stopBackgroundTask{{ID: "t1", Type: "teammate", Description: "w1"}}}},
		{name: "codex turn", in: stopHookInput{TurnID: "x", BackgroundTasks: []stopBackgroundTask{buildTask}}},
		{name: "switched off", in: stopHookInput{BackgroundTasks: []stopBackgroundTask{buildTask}}, env: "off"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.SessionID, tc.in.TranscriptPath = "s1", rewakeFixture(t)
			t.Setenv("AUTOPUS_REWAKE", tc.env)
			c := newFakeRewakeClock()
			var stderr bytes.Buffer
			got := runRewake(rewakePayload(t, tc.in), &stderr, c.clock())
			assert.Equal(t, tc.wake, got)
			if tc.wake {
				assert.Equal(t, rewakeDefaultAfter, c.now.Sub(c.start))
				assert.Contains(t, stderr.String(), "nothing has woken it since")
				return
			}
			assert.Zero(t, c.sleeps, "a stop with nothing to wait on must return at once")
			assert.Empty(t, stderr.String())
		})
	}
}

func TestRewake_InvalidSessionIDNeverArms(t *testing.T) {
	path := rewakeFixture(t)
	for _, id := range []string{"../x", "", "s1"} {
		c := newFakeRewakeClock()
		in := stopHookInput{SessionID: id, TranscriptPath: path, BackgroundTasks: []stopBackgroundTask{buildTask}}
		got := runRewake(rewakePayload(t, in), &bytes.Buffer{}, c.clock())
		// "s1" is the positive control: the same payload with a valid id wakes.
		assert.Equal(t, id == "s1", got, id)
	}
}

func TestRewake_NewerStopTakesTheWakeOver(t *testing.T) {
	for _, newer := range []bool{false, true} {
		path := rewakeFixture(t)
		c := newFakeRewakeClock()
		c.onSleep = func(now time.Time) {
			if newer && now.Sub(c.start) >= 5*time.Minute {
				require.NoError(t, os.WriteFile(filepath.Join(inflightDir, "s1.rewake"), []byte("other"), 0o600))
			}
		}
		in := stopHookInput{SessionID: "s1", TranscriptPath: path, BackgroundTasks: []stopBackgroundTask{buildTask}}
		got := runRewake(rewakePayload(t, in), &bytes.Buffer{}, c.clock())
		assert.Equal(t, !newer, got, "newer=%v", newer)
		if newer {
			assert.Less(t, c.now.Sub(c.start), 6*time.Minute, "the older wait ends at its next poll")
		}
	}
}

func TestRewake_NothingInFlightEndsTheOlderWait(t *testing.T) {
	path := rewakeFixture(t)
	c := newFakeRewakeClock()
	c.onSleep = func(now time.Time) {
		if now.Sub(c.start) == 2*time.Minute {
			in := stopHookInput{SessionID: "s1", TranscriptPath: path}
			assert.False(t, runRewake(rewakePayload(t, in), &bytes.Buffer{}, newFakeRewakeClock().clock()))
		}
	}
	in := stopHookInput{SessionID: "s1", TranscriptPath: path, BackgroundTasks: []stopBackgroundTask{buildTask}}
	assert.False(t, runRewake(rewakePayload(t, in), &bytes.Buffer{}, c.clock()))
	assert.Less(t, c.now.Sub(c.start), 3*time.Minute)
}

func TestRewake_ActiveTranscriptPostpones(t *testing.T) {
	for _, active := range []bool{false, true} {
		path := rewakeFixture(t)
		c := newFakeRewakeClock()
		c.onSleep = func(now time.Time) {
			if active && now.Sub(c.start) == 19*time.Minute+30*time.Second {
				require.NoError(t, os.Chtimes(path, now, now))
			}
		}
		in := stopHookInput{SessionID: "s1", TranscriptPath: path, BackgroundTasks: []stopBackgroundTask{buildTask}}
		require.True(t, runRewake(rewakePayload(t, in), &bytes.Buffer{}, c.clock()))
		want := rewakeDefaultAfter
		if active {
			want += rewakeActiveWindow
		}
		assert.Equal(t, want, c.now.Sub(c.start), "active=%v", active)
	}
}

func TestRewake_AlwaysActiveSessionEndsAtTheHardStop(t *testing.T) {
	path := rewakeFixture(t)
	c := newFakeRewakeClock()
	c.onSleep = func(now time.Time) { require.NoError(t, os.Chtimes(path, now, now)) }
	in := stopHookInput{SessionID: "s1", TranscriptPath: path, BackgroundTasks: []stopBackgroundTask{buildTask}}
	assert.False(t, runRewake(rewakePayload(t, in), &bytes.Buffer{}, c.clock()))
	assert.Equal(t, rewakeHardStop, c.now.Sub(c.start))
	assert.Less(t, rewakeHardStop, 3600*time.Second)
}

func TestRewake_WakesOncePerSetOfWork(t *testing.T) {
	path := rewakeFixture(t)
	run := func(tasks ...stopBackgroundTask) bool {
		in := stopHookInput{SessionID: "s1", TranscriptPath: path, BackgroundTasks: tasks}
		return runRewake(rewakePayload(t, in), &bytes.Buffer{}, newFakeRewakeClock().clock())
	}
	require.True(t, run(buildTask))
	assert.False(t, run(buildTask), "the same set already woke the session")
	other := stopBackgroundTask{ID: "b2", Type: "shell", Command: "gh run watch 7"}
	assert.True(t, run(buildTask, other), "a new set wakes again")
	assert.False(t, run())
	assert.True(t, run(buildTask), "a stop with nothing in flight resets the guard")
}

func TestRewake_MessageNamesTheWorkInTheConfiguredLanguage(t *testing.T) {
	path := rewakeFixture(t)
	project := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(project, "autopus.yaml"),
		[]byte("mode: full\nproject_name: lang\nplatforms: [claude-code]\nlanguage:\n  comments: en\n  commits: en\n  ai_responses: ko\n"), 0o600))
	in := stopHookInput{SessionID: "s1", TranscriptPath: path, Cwd: project, BackgroundTasks: []stopBackgroundTask{buildTask}}
	var stderr bytes.Buffer
	require.True(t, runRewake(rewakePayload(t, in), &stderr, newFakeRewakeClock().clock()))
	assert.Contains(t, stderr.String(), "auto disk lease -- cargo test")
	assert.Contains(t, stderr.String(), "20분 전에")

	in.SessionID, in.Cwd = "s2", ""
	stderr.Reset()
	require.True(t, runRewake(rewakePayload(t, in), &stderr, newFakeRewakeClock().clock()))
	assert.Contains(t, stderr.String(), "20 min ago waiting on auto disk lease -- cargo test")
	assert.Equal(t, "45 s", rewakeAgo(45*time.Second, false))
	assert.Equal(t, "45초", rewakeAgo(45*time.Second, true))
}

func TestRewakeAfter_ReadsTheEnvironment(t *testing.T) {
	for _, tc := range []struct {
		after, minutes string
		want           time.Duration
	}{
		{"", "", rewakeDefaultAfter},
		{"5s", "", 5 * time.Second},
		{"", "1.5", 90 * time.Second},
		{"", "500", rewakeMaxAfter},
		{"junk", "-3", rewakeDefaultAfter},
		{"", "1e300", rewakeMaxAfter},
		{"", "inf", rewakeMaxAfter},
		{"", "NaN", rewakeDefaultAfter},
	} {
		t.Setenv("AUTOPUS_REWAKE_AFTER", tc.after)
		t.Setenv("AUTOPUS_REWAKE_MINUTES", tc.minutes)
		assert.Equal(t, tc.want, rewakeAfter(), "%q %q", tc.after, tc.minutes)
	}
}

func TestRewake_PrintModeNeverWaits(t *testing.T) {
	for _, tc := range []struct {
		entrypoint, attended string
		wake                 bool
	}{
		{"cli", "1", true},
		{"claude-vscode", "1", true},
		{"", "", true},
		{"sdk-cli", "0", false},
		{"sdk-ts", "", false},
		{"cli", "0", false},
	} {
		path := rewakeFixture(t)
		t.Setenv("CLAUDE_CODE_ENTRYPOINT", tc.entrypoint)
		t.Setenv("CLAUDE_CODE_SESSION_ATTENDED", tc.attended)
		c := newFakeRewakeClock()
		in := stopHookInput{SessionID: "s1", TranscriptPath: path, BackgroundTasks: []stopBackgroundTask{buildTask}}
		assert.Equal(t, tc.wake, runRewake(rewakePayload(t, in), &bytes.Buffer{}, c.clock()), "%+v", tc)
		if !tc.wake {
			assert.Zero(t, c.sleeps, "%+v: an inline hook must not wait", tc)
		}
	}
}

func TestRewake_PromiseKeyIsItsClause(t *testing.T) {
	path := rewakeFixture(t)
	run := func(message string) (bool, string) {
		var stderr bytes.Buffer
		in := stopHookInput{SessionID: "s1", TranscriptPath: path, LastAssistantMessage: message}
		return runRewake(rewakePayload(t, in), &stderr, newFakeRewakeClock().clock()), stderr.String()
	}
	woke, msg := run("Waiting for the cargo build; I'll continue when it finishes.")
	require.True(t, woke)
	assert.Contains(t, msg, `"Waiting for the cargo build"`)
	woke, _ = run("Waiting for the cargo build; I'll continue when it finishes.")
	assert.False(t, woke, "the same promise woke the session already")
	woke, msg = run("Build passed. Waiting for the Railway deploy; I'll verify it then.")
	assert.True(t, woke, "a new promise with the same opening words is new work")
	assert.Contains(t, msg, "Railway deploy")
}

func TestRewake_SessionThatWokeIsNotWokenAgain(t *testing.T) {
	for _, entry := range []string{"", `{"type":"attachment","attachment":{"type":"hook_success"}}`,
		`{"type":"user","message":{"content":"<task-notification>done</task-notification>"}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash"}]}}`} {
		path := rewakeFixture(t)
		c := newFakeRewakeClock()
		c.onSleep = func(now time.Time) {
			if entry != "" && now.Sub(c.start) == 30*time.Second {
				f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
				require.NoError(t, err)
				_, err = f.WriteString(entry + "\n")
				require.NoError(t, err)
				require.NoError(t, f.Close())
				old := c.start.Add(-time.Hour)
				require.NoError(t, os.Chtimes(path, old, old))
			}
		}
		in := stopHookInput{SessionID: "s1", TranscriptPath: path, BackgroundTasks: []stopBackgroundTask{buildTask}}
		got := runRewake(rewakePayload(t, in), &bytes.Buffer{}, c.clock())
		woke := entry != "" && !strings.Contains(entry, "attachment")
		assert.Equal(t, !woke, got, "entry %q", entry)
		if woke {
			assert.Less(t, c.now.Sub(c.start), time.Minute, "the wait ends at the next poll")
		}
	}
}
