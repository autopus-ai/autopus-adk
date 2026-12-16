package harnessfb

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPlatformAgyTerminalMetrics(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "rollout.jsonl")
	const terminal = `{"event":"result","result":{"conversation_id":"secret-id","status":"SUCCESS","response":"secret-output","duration_seconds":2.75,"num_turns":1,"usage":{"input_tokens":10,"output_tokens":4,"thinking_tokens":2,"cache_read_tokens":1,"total_tokens":14}}}`
	// A replayed result contributes once. A resumed turn can reuse its conversation ID.
	data := `{"event":"init","conversation_id":"secret-id","init":{"cwd":"secret-path"}}
{"event":"step_update","step_update":{"step_type":"agent_response","state":"DONE","text_delta":"secret-output","usage":{"total_tokens":14}}}
` + terminal + "\n" + terminal + `
{"event":"result","result":{"conversation_id":"secret-id","status":"SUCCESS","num_turns":2,"duration_seconds":1.25,"usage":{"total_tokens":6}}}`
	require.NoError(t, os.WriteFile(source, []byte(data), 0600))
	end := time.Now().Truncate(time.Second)
	require.NoError(t, os.Chtimes(source, end, end))
	for _, name := range []string{"agy", "gemini", "antigravity-cli"} {
		s, err := ObservePlatform(t.Context(), root, "sample", source, name)
		require.NoError(t, err)
		require.Equal(t, "agy", s.Platform)
		require.Equal(t, 3, s.Turns)
		require.Equal(t, 4.0, s.ActiveSeconds)
		require.Equal(t, int64(20), *s.Tokens)
		require.True(t, s.End.Equal(end))
		require.True(t, s.Start.Equal(end.Add(-4*time.Second)))
		b, err := readFile(root, sessionRel(s.SessionID))
		require.NoError(t, err)
		require.NotContains(t, string(b), "secret-")
	}
	sessions, err := LoadSessions(root, time.Time{})
	require.NoError(t, err)
	require.Len(t, sessions, 1)
}

func TestPlatformAgyIncompleteResults(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "output.json")
	write := func(body string) {
		t.Helper()
		require.NoError(t, os.WriteFile(source, []byte(body), 0600))
	}
	observe := func() (Session, error) { return ObservePlatform(t.Context(), root, "sample", source, "agy") }
	write(`{"status":"SUCCESS","response":"example","num_turns":1,"duration_seconds":1.75,"usage":{"total_tokens":5}}`)
	s, err := observe()
	require.NoError(t, err)
	require.Equal(t, int64(5), *s.Tokens)
	for _, body := range []string{
		`{"event":"step_update","step_update":{"usage":{"total_tokens":22}}}`,
		`{"event":"result","result":{"status":"SUCCESS","usage":{"total_tokens":-1}}}`,
		`{"event":"result","result":`,
	} {
		write(body)
		_, err := observe()
		require.Error(t, err)
	}
	sessions, err := LoadSessions(root, time.Time{})
	require.NoError(t, err)
	require.Len(t, sessions, 1)
	require.Equal(t, int64(5), *sessions[0].Tokens)
	write(`{"event":"result","result":{"status":"FAILED","num_turns":1,"duration_seconds":0.1}}`)
	s, err = observe()
	require.NoError(t, err)
	require.Nil(t, s.Tokens)
}
