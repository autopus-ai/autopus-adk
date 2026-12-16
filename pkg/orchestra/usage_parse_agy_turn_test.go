package orchestra

import (
	"testing"

	"github.com/insajin/autopus-adk/pkg/telemetry"
	"github.com/stretchr/testify/require"
)

func TestAgyTerminalTurn(t *testing.T) {
	const result = `{"event":"result","result":{"status":"SUCCESS","response":"done","usage":{"input_tokens":8,"output_tokens":4,"thinking_tokens":2,"total_tokens":14}}}`
	u := telemetry.UsageInput{RunID: "run", CallID: "call", Source: telemetry.UsageSourceProvider}
	body, diagnostic, denied := ReadAgyTurn(result, &u)
	require.Equal(t, "done", body)
	require.Empty(t, diagnostic)
	require.False(t, denied)
	require.Equal(t, int64(14), *telemetry.NormalizeUsage(u).RawTotalTokens)
	for _, raw := range []string{
		result + "\n" + result,
		`{"event":"result","result":{"status":"SUCCESS","response":"partial","denied_actions":[{"action":"write_file"}]}}`,
	} {
		answer, _, denial := ReadAgyTurn(raw, &u)
		require.True(t, denial)
		require.Empty(t, answer)
	}
	for _, raw := range []string{
		`{"event":"step_update","step_update":{"text_delta":"done"}}`,
		`{"event":"result","result":{"status":"ERROR","error":"rate limit"}}`,
		`{"event":"result","result":{"status":"SUCCESS"}}`,
	} {
		answer, reason, _ := ReadAgyTurn(raw, &u)
		require.Empty(t, answer)
		require.NotEmpty(t, reason)
	}
}
