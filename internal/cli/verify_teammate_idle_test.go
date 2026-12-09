package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// teammateLine is one transcript entry of a teammate (all sidechain).
func teammateLine(t *testing.T, typ string, content any) string {
	t.Helper()
	data, err := json.Marshal(map[string]any{"type": typ, "isSidechain": true, "agentId": "aw1-abc",
		"message": map[string]any{"role": typ, "content": content}})
	require.NoError(t, err)
	return string(data)
}

func teammateText(t *testing.T, text string) string {
	return teammateLine(t, "assistant", []map[string]any{{"type": "text", "text": text}})
}

func teammateBash(t *testing.T, command string, background bool) string {
	return teammateLine(t, "assistant", []map[string]any{{"type": "tool_use", "name": "Bash",
		"input": map[string]any{"command": command, "run_in_background": background}}})
}

// teammateFixture writes a session transcript and the in-process teammate's
// own transcript, and returns the TeammateIdle payload for it.
func teammateFixture(t *testing.T, lines ...string) teammateIdleInput {
	t.Helper()
	useInflightDir(t, filepath.Join(t.TempDir(), "inflight"))
	t.Setenv("AUTOPUS_WAITER_STOP", "")
	dir := t.TempDir()
	session := filepath.Join(dir, "s1.jsonl")
	require.NoError(t, os.WriteFile(session, []byte("{}\n"), 0o600))
	sub := filepath.Join(dir, "s1", "subagents")
	require.NoError(t, os.MkdirAll(sub, 0o700))
	all := append([]string{teammateLine(t, "user", "<teammate-message teammate_id=\"team-lead\">run the tests</teammate-message>")}, lines...)
	require.NoError(t, os.WriteFile(filepath.Join(sub, "agent-aw1-abc.jsonl"), []byte(strings.Join(all, "\n")+"\n"), 0o600))
	return teammateIdleInput{SessionID: "s1", TranscriptPath: session, AgentID: "aw1-abc", TeammateName: "w1", TeamName: "team"}
}

func runTeammateIdleWith(t *testing.T, in teammateIdleInput, now time.Time) (bool, string) {
	t.Helper()
	data, err := json.Marshal(in)
	require.NoError(t, err)
	var stderr bytes.Buffer
	got := runTeammateIdle(bytes.NewReader(data), &stderr, now)
	return got, stderr.String()
}

const teammatePromise = "The cargo test round is running; I'll continue when it finishes."

func TestTeammateIdle_BlocksAPromiseWithNoWaiter(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		lines func(t *testing.T) []string
		block bool
	}{
		{"promise, no waiter", func(t *testing.T) []string {
			return []string{teammateBash(t, "cargo test", false), teammateText(t, teammatePromise)}
		}, true},
		{"promise with a background run", func(t *testing.T) []string {
			return []string{teammateBash(t, "cargo test", true), teammateText(t, teammatePromise)}
		}, false},
		{"no promise", func(t *testing.T) []string {
			return []string{teammateText(t, "Done: the tests pass and the branch is pushed.")}
		}, false},
		{"waiter in an earlier turn does not count", func(t *testing.T) []string {
			return []string{teammateBash(t, "cargo test", true),
				teammateLine(t, "user", "<teammate-message teammate_id=\"team-lead\">next</teammate-message>"),
				teammateText(t, teammatePromise)}
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := teammateFixture(t, tc.lines(t)...)
			got, stderr := runTeammateIdleWith(t, in, now)
			assert.Equal(t, tc.block, got)
			if tc.block {
				assert.Contains(t, stderr, "I'll continue when")
			} else {
				assert.Empty(t, stderr)
			}
		})
	}
}

func TestTeammateIdle_PassesWhatItCannotJudge(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	in := teammateFixture(t, teammateText(t, teammatePromise))
	got, _ := runTeammateIdleWith(t, in, now)
	require.True(t, got, "positive control: the fixture blocks")

	for name, mutate := range map[string]func(*teammateIdleInput){
		"switched off":     func(*teammateIdleInput) { t.Setenv("AUTOPUS_WAITER_STOP", "off") },
		"bad session id":   func(in *teammateIdleInput) { in.SessionID = "../x" },
		"no transcript":    func(in *teammateIdleInput) { in.TranscriptPath = "" },
		"unreadable files": func(in *teammateIdleInput) { in.TranscriptPath = filepath.Join(t.TempDir(), "none.jsonl") },
	} {
		t.Run(name, func(t *testing.T) {
			in := teammateFixture(t, teammateText(t, teammatePromise))
			mutate(&in)
			got, stderr := runTeammateIdleWith(t, in, now)
			assert.False(t, got)
			assert.Empty(t, stderr)
		})
	}
}

func TestTeammateIdle_LoopGuard(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	in := teammateFixture(t, teammateText(t, teammatePromise))
	got, _ := runTeammateIdleWith(t, in, now)
	require.True(t, got)
	got, _ = runTeammateIdleWith(t, in, now.Add(time.Minute))
	assert.False(t, got, "the same last message blocks once")

	// Distinct messages block until three blocks in the hour.
	write := func(text string) {
		path := filepath.Join(strings.TrimSuffix(in.TranscriptPath, ".jsonl"), "subagents", "agent-aw1-abc.jsonl")
		require.NoError(t, os.WriteFile(path, []byte(teammateText(t, text)+"\n"), 0o600))
	}
	write("Waiting for the second build; I'll continue when it finishes.")
	got, _ = runTeammateIdleWith(t, in, now.Add(2*time.Minute))
	assert.True(t, got)
	write("Waiting for the third build; I'll continue when it finishes.")
	got, _ = runTeammateIdleWith(t, in, now.Add(3*time.Minute))
	assert.True(t, got)
	write("Waiting for the fourth build; I'll continue when it finishes.")
	got, _ = runTeammateIdleWith(t, in, now.Add(4*time.Minute))
	assert.False(t, got, "three blocks per hour")
	got, _ = runTeammateIdleWith(t, in, now.Add(61*time.Minute))
	assert.True(t, got, "the hour has passed")

	// Another teammate of the same session has its own guard.
	other := in
	other.AgentID = "aw2-def"
	sub := filepath.Join(strings.TrimSuffix(in.TranscriptPath, ".jsonl"), "subagents", "agent-aw2-def.jsonl")
	require.NoError(t, os.WriteFile(sub, []byte(teammateText(t, teammatePromise)+"\n"), 0o600))
	got, _ = runTeammateIdleWith(t, other, now.Add(4*time.Minute))
	assert.True(t, got)
}

func TestTeammateIdle_OwnProcessTeammateReadsTheSessionTranscript(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	useInflightDir(t, filepath.Join(t.TempDir(), "inflight"))
	t.Setenv("AUTOPUS_WAITER_STOP", "")
	path := filepath.Join(t.TempDir(), "s9.jsonl")
	line := strings.Replace(teammateText(t, teammatePromise), `"isSidechain":true`, `"isSidechain":false`, 1)
	require.NoError(t, os.WriteFile(path, []byte(line+"\n"), 0o600))
	got, _ := runTeammateIdleWith(t, teammateIdleInput{SessionID: "s9", TranscriptPath: path, TeammateName: "w1", TeamName: "team"}, now)
	assert.True(t, got)
}

func TestTeammateIdle_AgentIDWithoutItsTranscriptIsNotJudged(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	in := teammateFixture(t, teammateText(t, "Done."))
	// The lead's own transcript ends on a promise.
	require.NoError(t, os.WriteFile(in.TranscriptPath, []byte(strings.Replace(teammateText(t, teammatePromise),
		`"isSidechain":true`, `"isSidechain":false`, 1)+"\n"), 0o600))
	for _, id := range []string{"../../../etc/x", "a/b", "missing-1234"} {
		in.AgentID = id
		got, _ := runTeammateIdleWith(t, in, now)
		assert.False(t, got, "%q must not be judged on the lead's transcript", id)
	}
	in.AgentID = ""
	got, _ := runTeammateIdleWith(t, in, now)
	assert.True(t, got, "positive control: with no agent id the session transcript is the teammate's")
}

func TestTeammateIdle_ConcurrentTeammatesKeepTheirOwnGuard(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	in := teammateFixture(t)
	sub := filepath.Join(strings.TrimSuffix(in.TranscriptPath, ".jsonl"), "subagents")
	const n = 12
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("w%02d-abc", i)
		require.NoError(t, os.WriteFile(filepath.Join(sub, "agent-"+ids[i]+".jsonl"), []byte(teammateText(t, teammatePromise)+"\n"), 0o600))
	}
	round := func() int {
		var wg sync.WaitGroup
		var blocked atomic.Int32
		for _, id := range ids {
			wg.Add(1)
			go func(id string) {
				defer wg.Done()
				one := in
				one.AgentID = id
				if got, _ := runTeammateIdleWith(t, one, now); got {
					blocked.Add(1)
				}
			}(id)
		}
		wg.Wait()
		return int(blocked.Load())
	}
	assert.Equal(t, n, round(), "every teammate is blocked once")
	assert.Zero(t, round(), "no teammate is blocked again on the same message")
}
