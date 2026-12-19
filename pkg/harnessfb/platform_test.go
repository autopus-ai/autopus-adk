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

func TestCodexReviewDelivery(t *testing.T) {
	root := t.TempDir()
	f := filepath.Join(root, "review.jsonl")
	start := `{"timestamp":"2026-12-19T00:00:00Z","type":"response_item","payload":{"type":"function_call","name":"spawn_agent","arguments":"{\"agent_type\":\"reviewer\"}","call_id":"x"}}
{"timestamp":"2026-12-19T00:00:01Z","type":"response_item","payload":{"type":"function_call_output","call_id":"x","output":"{\"task_name\":\"/root/check\"}"}}
`
	require.NoError(t, os.WriteFile(f, []byte(start), 0600))
	read := func() Session {
		s, err := ObservePlatform(t.Context(), root, "id", f, "codex")
		require.NoError(t, err)
		return s
	}
	require.Zero(t, read().Reviews)
	end := `{"timestamp":"2026-12-19T00:00:02Z","type":"response_item","payload":{"type":"agent_message","author":"/root/other","content":[{"type":"input_text","text":"Message Type: FINAL_ANSWER\nPayload:\nVerdict: APPROVE"}]}}
{"timestamp":"2026-12-19T00:00:03Z","type":"response_item","payload":{"type":"agent_message","author":"/root/check","content":[{"type":"input_text","text":"Message Type: FINAL_ANSWER\nPayload:\nVerdict: REQUEST_CHANGES\npkg/api.go:4 class: symptom-fix"}]}}
`
	require.NoError(t, os.WriteFile(f, []byte(start+end), 0600))
	s := read()
	require.Equal(t, 1, s.Reviews)
	require.Len(t, s.Reviewed, 1)
	require.Equal(t, 1, s.Reviewed[0].Classes["symptom-fix"])
	require.Empty(t, read().Reviewed)
}

func TestCodexFollowupReview(t *testing.T) {
	root := t.TempDir()
	f := filepath.Join(root, "follow.jsonl")
	data := `{"timestamp":"2026-12-19T00:00:00Z","type":"response_item","payload":{"type":"function_call","name":"spawn_agent","arguments":"{\"agent_type\":\"reviewer\"}","call_id":"x"}}
{"timestamp":"2026-12-19T00:00:01Z","type":"response_item","payload":{"type":"function_call_output","call_id":"x","output":"{\"task_name\":\"/root/check\"}"}}
{"timestamp":"2026-12-19T00:00:02Z","type":"response_item","payload":{"type":"agent_message","author":"/root/check","content":[{"type":"input_text","text":"Message Type: FINAL_ANSWER\nPayload:\nVerdict: REQUEST_CHANGES\nStructure: FAIL"}]}}
`
	read := func() Session {
		require.NoError(t, os.WriteFile(f, []byte(data), 0600))
		s, err := ObservePlatform(t.Context(), root, "id", f, "codex")
		require.NoError(t, err)
		require.Len(t, s.Reviewed, 1)
		return s
	}
	require.Equal(t, "fail", read().Reviewed[0].Structure)
	data += `{"timestamp":"2026-12-19T00:00:03Z","type":"response_item","payload":{"type":"function_call","name":"followup_task","arguments":"{\"target\":\"check\"}","call_id":"y"}}
{"timestamp":"2026-12-19T00:00:04Z","type":"response_item","payload":{"type":"agent_message","author":"/root/check","content":[{"type":"input_text","text":"Message Type: MESSAGE\nPayload:\nVerdict: REJECT"}]}}
{"timestamp":"2026-12-19T00:00:05Z","type":"response_item","payload":{"type":"agent_message","author":"/root/check","content":[{"type":"input_text","text":"Message Type: FINAL_ANSWER\nPayload:\nVerdict: APPROVE\nStructure: PASS"}]}}
`
	s := read()
	require.Equal(t, "pass", s.Reviewed[0].Structure)
	require.Equal(t, 2, s.Reviews)
}
