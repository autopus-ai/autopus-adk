package harnessfb

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPlatformMetrics(t *testing.T) {
	root := t.TempDir()
	input := map[string]string{
		"codex": `{"timestamp":"2026-12-16T00:00:00Z","type":"response_item","payload":{"type":"function_call","call_id":"x","name":"exec_command","arguments":"{\"cmd\":\"go test ./...\"}"}}
{"timestamp":"2026-12-16T00:05:00Z","type":"response_item","payload":{"type":"function_call_output","call_id":"x","output":"secret-output"}}
`,
		"omp": `{"timestamp":"2026-12-16T00:00:00Z","type":"message","message":{"role":"assistant","content":[{"type":"toolCall","name":"bash","id":"x","arguments":{"command":"go test ./..."}}]}}
{"timestamp":"2026-12-16T00:05:00Z","type":"message","message":{"role":"toolResult","toolCallId":"x","content":[{"type":"text","text":"secret-output"}]}}
`,
		"opencode": `{"messages":[{"info":{"role":"assistant","time":{"created":1797379200000,"completed":1797379500000}},"parts":[{"type":"tool","tool":"bash","state":{"status":"completed","input":{"command":"go test ./..."},"time":{"start":1797379200000,"end":1797379500000},"output":"secret-output"}}]}]}`,
	}
	for platform, body := range input {
		f := filepath.Join(root, platform+".jsonl")
		require.NoError(t, os.WriteFile(f, []byte(body), 0600))
		for i := 0; i < 2; i++ {
			s, err := ObservePlatform(t.Context(), root, "id", f, platform)
			require.NoError(t, err)
			require.Equal(t, platform, s.Platform)
			require.Equal(t, 1, s.TestRuns)
			require.Equal(t, 300., s.TestWaitSeconds)
			data, err := readFile(root, sessionRel(s.SessionID))
			require.NoError(t, err)
			require.NotContains(t, string(data), "secret-output")
		}
	}
	sessions, err := LoadSessions(root, time.Time{})
	require.NoError(t, err)
	require.Len(t, sessions, 3)
	require.True(t, Detect(sessions)[0].Repeated)
}
