package cli

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/insajin/autopus-adk/pkg/telemetry"
	"github.com/stretchr/testify/require"
)

func TestTelemetryTasksSeparatesCallsAndUnknowns(t *testing.T) {
	root := t.TempDir()
	input, output, cost := int64(17), int64(3), 0.04
	u := telemetry.NormalizeUsage(telemetry.UsageInput{RunID: "r", CallID: "c", Source: telemetry.UsageSourceProvider, InputTokensTotal: &input, OutputTokensTotal: &output, ActualCostUSD: &cost})
	a := telemetry.AgentRun{RunID: "r", TaskID: "work", CallID: "c", Provider: "codex", Model: "m", Status: "PASS", Duration: 2 * time.Second, Attempt: 2, Usage: []telemetry.UsageEnvelope{u}}
	for _, r := range []telemetry.AgentRun{a, a, {RunID: "r", TaskID: "missing", Status: "FAIL"}} {
		require.NoError(t, telemetry.AppendAgentRun(root, r))
	}
	cmd := NewRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"telemetry", "tasks", "--dir", root, "--json"})
	require.NoError(t, cmd.Execute())
	var result struct {
		Tasks []struct {
			Task    string   `json:"task_id"`
			Tokens  *int64   `json:"tokens"`
			USD     *float64 `json:"cost_usd"`
			Retries int
			Seconds float64
		}
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &result))
	require.Len(t, result.Tasks, 2)
	require.Equal(t, "missing", result.Tasks[0].Task)
	require.Nil(t, result.Tasks[0].USD)
	require.Equal(t, input+output, *result.Tasks[1].Tokens)
	require.Equal(t, cost, *result.Tasks[1].USD)
	require.Equal(t, 1, result.Tasks[1].Retries)
	require.Equal(t, 2., result.Tasks[1].Seconds)
}

func TestTelemetryTasksIncompleteCost(t *testing.T) {
	in, out, usd := int64(10), int64(5), 0.05
	one := telemetry.NormalizeUsage(telemetry.UsageInput{RunID: "run", CallID: "one", Source: telemetry.UsageSourceProvider, InputTokensTotal: &in, OutputTokensTotal: &out, ActualCostUSD: &usd})
	two := one
	two.CallID = "two"
	group := []telemetry.AgentRun{{Usage: []telemetry.UsageEnvelope{one, two}}}
	row, err := summarizeTask(taskUsageKey{}, group)
	require.NoError(t, err)
	require.Equal(t, 0.10, *row.USD)
	group[0].Usage[1].ActualCostUSD = nil
	row, err = summarizeTask(taskUsageKey{}, group)
	require.NoError(t, err)
	require.Equal(t, int64(30), *row.Tokens)
	require.Nil(t, row.USD)
}
