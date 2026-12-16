package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The Stop hook starts the observation in the background and its own
// answer does not depend on it.
func TestVerifyStop_StartsHarnessObservation(t *testing.T) {
	dir := t.TempDir()
	useInflightDir(t, t.TempDir())
	var spawned []string
	old := harnessSpawn
	harnessSpawn = func(session, transcript, d string) error {
		spawned = append(spawned, session+" "+transcript+" "+d)
		return fmt.Errorf("spawn failed")
	}
	t.Cleanup(func() { harnessSpawn = old })
	t.Setenv("AUTOPUS_VERIFY_STOP", "off")
	t.Setenv("AUTOPUS_DISK_AUTO_RECLAIM", "off")

	stop := func() string {
		cmd := newVerifyStopCmd()
		payload, _ := json.Marshal(stopHookInput{SessionID: "s1", Cwd: dir, TranscriptPath: "/x/s1.jsonl"})
		cmd.SetIn(bytes.NewReader(payload))
		var out bytes.Buffer
		cmd.SetOut(&out)
		require.NoError(t, cmd.Execute())
		return out.String()
	}
	t.Setenv(harnessFeedbackEnv, "")
	on := stop()
	assert.Equal(t, []string{"s1 /x/s1.jsonl " + dir}, spawned)

	t.Setenv(harnessFeedbackEnv, "off")
	off := stop()
	assert.Len(t, spawned, 1, "off starts nothing")

	// Codex rollouts must go to the dedicated adapter.
	oldCodex := harnessSpawnCodex
	t.Cleanup(func() { harnessSpawnCodex = oldCodex })
	var codex []string
	harnessSpawnCodex = func(session, transcript, dir string) error { codex = append(codex, session+" "+transcript); return nil }
	t.Setenv(harnessFeedbackEnv, "")
	cmd := newVerifyStopCmd()
	payload, _ := json.Marshal(stopHookInput{SessionID: "s2", Cwd: dir, TranscriptPath: "/x/rollout.jsonl", TurnID: "t1"})
	cmd.SetIn(bytes.NewReader(payload))
	cmd.SetOut(&bytes.Buffer{})
	require.NoError(t, cmd.Execute())
	assert.Len(t, spawned, 1, "Codex never enters the Claude parser")
	assert.Equal(t, []string{"s2 /x/rollout.jsonl"}, codex)
	assert.Equal(t, off, on, "a failed spawn does not change the hook's answer")
}
