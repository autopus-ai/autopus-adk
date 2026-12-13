package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// appendEntry appends one transcript line and keeps the file looking idle.
func appendEntry(t *testing.T, path, entry string, idleSince time.Time) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = f.WriteString(entry + "\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())
	require.NoError(t, os.Chtimes(path, idleSince, idleSince))
}

// Regression for #482: Claude Code flushes the turn's last reply up to 100 ms
// after the async hook measured the transcript. That reply is stamped before
// the stop and must not end the wait; a reply stamped after it still does.
func TestRewake_LateFlushedReplyOfTheStoppedTurnIsNotAWake(t *testing.T) {
	for _, after := range []bool{false, true} {
		path := rewakeFixture(t)
		c := newFakeRewakeClock()
		stamp := c.start.Add(-80 * time.Millisecond)
		if after {
			stamp = c.start.Add(time.Second)
		}
		c.onSleep = func(now time.Time) {
			if now.Sub(c.start) == 30*time.Second {
				appendEntry(t, path, `{"type":"assistant","timestamp":"`+stamp.Format(time.RFC3339Nano)+
					`","message":{"content":[{"type":"text","text":"Waiting on cargo test."}]}}`, c.start.Add(-time.Hour))
			}
		}
		in := stopHookInput{SessionID: "s1", TranscriptPath: path, BackgroundTasks: []stopBackgroundTask{buildTask}}
		assert.Equal(t, !after, runRewake(rewakePayload(t, in), &bytes.Buffer{}, c.clock()), "stamped after the stop: %v", after)
	}
}

// teamRewake sets up a lead whose teammates are judged from files on disk.
type teamRewake struct {
	*livenessFixture
	old time.Time
}

func newTeamRewake(t *testing.T) teamRewake {
	rewakeFixture(t)
	f := newLivenessFixture(t)
	return teamRewake{f, f.now.Add(-40 * time.Minute)}
}

// stalled gives the teammate a run that ended long ago and never reached it.
func (f teamRewake) stalled(name, desc, task string) {
	f.output(task, "[exited with code 0]", f.old)
	f.teammate(name, desc, launched(task)+message("assistant", "end_turn", text("waiting for cargo test")), f.old)
}

func (f teamRewake) run(tasks ...stopBackgroundTask) (bool, string, time.Duration) {
	c := &fakeRewakeClock{now: f.now, start: f.now}
	var stderr bytes.Buffer
	in := stopHookInput{SessionID: "s1", TranscriptPath: f.transcript, BackgroundTasks: tasks}
	got := runRewake(rewakePayload(f.t, in), &stderr, c.clock())
	return got, stderr.String(), c.now.Sub(c.start)
}

func TestRewake_StalledTeammateWakesTheLead(t *testing.T) {
	f := newTeamRewake(t)
	f.stalled("w1", "Run the phase 1 gate", "bgate")
	f.output("bbusy", "", f.now)
	f.teammate("w2", "Busy builder", launched("bbusy")+message("assistant", "end_turn", text("waiting")), f.old)
	woke, msg, waited := f.run(teamTask("Run the phase 1 gate"), teamTask("Busy builder"))
	require.True(t, woke)
	assert.Equal(t, rewakeTeamDefaultAfter, waited)
	assert.Contains(t, msg, "Run the phase 1 gate")
	assert.NotContains(t, msg, "Busy builder")
}

// Review finding F3: a teammate that finished, is working, or waits on a
// run still going never wakes the lead.
func TestRewake_TeammatesThatAreNotStalledNeverWakeTheLead(t *testing.T) {
	f := newTeamRewake(t)
	f.output("bbusy", "", f.now)
	f.teammate("w1", "Done and idle", message("assistant", "end_turn", text("finished, nothing pending")), f.old)
	f.teammate("w2", "In a tool call", message("assistant", "tool_use", toolUse), f.old)
	f.teammate("w3", "Waits on a live run", launched("bbusy")+message("assistant", "end_turn", text("waiting")), f.old)
	woke, _, waited := f.run(teamTask("Done and idle"), teamTask("In a tool call"), teamTask("Waits on a live run"))
	assert.False(t, woke)
	assert.Equal(t, rewakeHardStop, waited)
}

// Review finding F2: the session's own work, already woken for, does not
// keep a stalled teammate from waking the lead.
func TestRewake_StalledTeammateWakesDespiteOwnWorkAlreadyWokenFor(t *testing.T) {
	f := newTeamRewake(t)
	monitor := stopBackgroundTask{ID: "m1", Type: "monitor", Description: "live updates"}
	woke, msg, _ := f.run(monitor)
	require.True(t, woke)
	require.Contains(t, msg, "live updates")
	f.stalled("w1", "Run the phase 1 gate", "bgate")
	woke, msg, _ = f.run(monitor, teamTask("Run the phase 1 gate"))
	require.True(t, woke)
	assert.Contains(t, msg, "Run the phase 1 gate")
}

// Review finding F1: one wake per stall, keyed when it fires; a teammate
// that worked and stalled again wakes the lead again.
func TestRewake_StalledTeammateWakesOncePerStall(t *testing.T) {
	f := newTeamRewake(t)
	f.stalled("w1", "Run the phase 1 gate", "bgate")
	woke, _, _ := f.run(teamTask("Run the phase 1 gate"))
	require.True(t, woke)
	woke, _, _ = f.run(teamTask("Run the phase 1 gate"))
	assert.False(t, woke, "the lead was already woken for this stall")
	f.old = f.old.Add(5 * time.Minute)
	f.stalled("w1", "Run the phase 1 gate", "bgate2")
	woke, _, _ = f.run(teamTask("Run the phase 1 gate"))
	assert.True(t, woke, "it worked and stalled on a new run")
	_, err := os.Stat(filepath.Join(inflightDir, "s1.rewoke-team"))
	require.NoError(t, err)
	woke, _, _ = f.run()
	assert.False(t, woke)
	_, err = os.Stat(filepath.Join(inflightDir, "s1.rewoke-team"))
	assert.True(t, os.IsNotExist(err), "a stop with no teammates clears the team guard")
}

func TestRewakeTeamAfter_ReadsTheEnvironment(t *testing.T) {
	for _, tc := range []struct {
		minutes string
		want    time.Duration
	}{
		{"", rewakeTeamDefaultAfter},
		{"5", 5 * time.Minute},
		{"500", rewakeMaxAfter},
		{"-1", rewakeTeamDefaultAfter},
		{"NaN", rewakeTeamDefaultAfter},
	} {
		t.Setenv("AUTOPUS_REWAKE_TEAM_MINUTES", tc.minutes)
		assert.Equal(t, tc.want, rewakeTeamAfter(), tc.minutes)
	}
}

// runAt runs one stop of the lead with a fake clock starting at f.now and an
// optional hook called after every sleep.
func (f teamRewake) runAt(onSleep func(c *fakeRewakeClock, now time.Time), tasks ...stopBackgroundTask) (bool, time.Duration) {
	c := &fakeRewakeClock{now: f.now, start: f.now}
	if onSleep != nil {
		c.onSleep = func(now time.Time) { onSleep(c, now) }
	}
	in := stopHookInput{SessionID: "s1", TranscriptPath: f.transcript, BackgroundTasks: tasks}
	got := runRewake(rewakePayload(f.t, in), &bytes.Buffer{}, c.clock())
	return got, c.now.Sub(c.start)
}

// Review finding F1, in the shape it takes: the teammate works at the stop,
// goes idle during the wait and loses its run's result then. The guard is
// keyed at the wake, so the next stop with the same stall stays quiet.
func TestRewake_StallThatBeginsDuringTheWaitWakesOnce(t *testing.T) {
	f := newTeamRewake(t)
	f.output("bgate", "", f.now)
	f.teammate("w1", "Gate", message("assistant", "tool_use", toolUse), f.now)
	stage := 0
	woke, waited := f.runAt(func(c *fakeRewakeClock, now time.Time) {
		if stage == 0 && now.Sub(c.start) >= 5*time.Minute {
			stage = 1
			f.teammate("w1", "Gate", launched("bgate")+message("assistant", "end_turn", text("waiting")), now)
		}
		if stage == 1 && now.Sub(c.start) >= 6*time.Minute {
			stage = 2
			f.output("bgate", "[exited with code 0]", now)
		}
	}, teamTask("Gate"))
	require.True(t, woke)
	f.now = f.now.Add(waited + time.Minute)
	woke, _ = f.runAt(nil, teamTask("Gate"))
	assert.False(t, woke, "the same stall does not wake the lead twice")
}

// A teammate stopped by an API error or with an unanswered tool result is
// stalled for the statusline, but no run result of it is lost: the lead is
// not told to deliver one.
func TestRewake_StallsWithoutALostRunDoNotWakeTheLead(t *testing.T) {
	for name, body := range map[string]string{
		"api error":    `{"type":"assistant","isApiErrorMessage":true,"message":{"stop_reason":"stop_sequence","content":[{"type":"text","text":"You've hit your weekly limit"}]}}` + "\n",
		"model silent": message("user", "", map[string]string{"type": "tool_result"}),
	} {
		f := newTeamRewake(t)
		f.teammate("w1", "Plain worker", body, f.old)
		f.stalled("w2", "Lost its run", "blost") // positive control in the same team
		woke, msg, _ := f.run(teamTask("Plain worker"), teamTask("Lost its run"))
		require.True(t, woke, name)
		assert.NotContains(t, msg, "Plain worker", name)
	}
}
