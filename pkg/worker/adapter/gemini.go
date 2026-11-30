package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"

	"github.com/insajin/autopus-adk/pkg/telemetry"
)

// GeminiAdapter implements ProviderAdapter for the Gemini-family provider via AGY CLI.
type GeminiAdapter struct{}

// NewGeminiAdapter creates a new GeminiAdapter.
func NewGeminiAdapter() *GeminiAdapter {
	return &GeminiAdapter{}
}

// Name returns "gemini".
func (a *GeminiAdapter) Name() string { return "gemini" }

// BuildCommand constructs the exec.Cmd for the Antigravity AGY CLI.
func (a *GeminiAdapter) BuildCommand(ctx context.Context, task TaskConfig) *exec.Cmd {
	args := []string{"--print"}

	if task.Model != "" {
		slog.Warn("model override not supported by antigravity cli provider, using agy default model",
			"task_id", task.TaskID,
			"model", task.Model)
	}

	if task.SessionID != "" {
		slog.Info("session resume not supported by antigravity cli provider, starting a new conversation",
			"task_id", task.TaskID,
			"session_id", task.SessionID)
	}

	if task.ComputerUse {
		slog.Warn("computer_use not supported by gemini provider, ignoring",
			"task_id", task.TaskID)
	}

	return newTaskCommand(ctx, "agy", args, task)
}

// geminiResultEvent is the JSON structure of a Gemini-family result line.
type geminiResultEvent struct {
	Type       string  `json:"type"`
	Output     string  `json:"output,omitempty"`
	CostUSD    float64 `json:"cost_usd,omitempty"`
	DurationMS int64   `json:"duration_ms,omitempty"`
	SessionID  string  `json:"session_id,omitempty"`
}

// ParseEvent parses a single line of Gemini JSON output into a StreamEvent.
// Maps Gemini's "tool_call" type to the canonical EventToolCall type.
func (a *GeminiAdapter) ParseEvent(line []byte) (StreamEvent, error) {
	trimmed := strings.TrimSpace(string(line))
	if trimmed == "" {
		return StreamEvent{}, fmt.Errorf("gemini: empty output line")
	}
	if !strings.HasPrefix(trimmed, "{") {
		synthetic, err := json.Marshal(geminiResultEvent{
			Type:   "result",
			Output: trimmed,
		})
		if err != nil {
			return StreamEvent{}, fmt.Errorf("gemini synthesize result: %w", err)
		}
		return StreamEvent{
			Type:  "result",
			Data:  synthetic,
			Usage: []telemetry.UsageEnvelope{unboundGeminiUsage(nil)},
		}, nil
	}

	var raw struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal([]byte(trimmed), &raw); err != nil {
		return StreamEvent{}, fmt.Errorf("gemini parse: %w", err)
	}
	if raw.Type == "" {
		return StreamEvent{}, fmt.Errorf("gemini: missing type field")
	}

	typ, subtype := splitEventType(raw.Type)
	toolCalls := 0
	if typ == "tool_call" {
		toolCalls = 1
	}

	return StreamEvent{
		Type:      typ,
		Subtype:   subtype,
		Data:      json.RawMessage(append([]byte(nil), trimmed...)),
		Usage:     parseGeminiUsage([]byte(trimmed), raw.Type),
		ToolCalls: toolCalls,
	}, nil
}

// ExtractResult extracts the final task result from a Gemini result event.
func (a *GeminiAdapter) ExtractResult(event StreamEvent) TaskResult {
	var re geminiResultEvent
	if err := json.Unmarshal(event.Data, &re); err != nil {
		return TaskResult{Output: string(event.Data)}
	}
	return TaskResult{
		CostUSD:    re.CostUSD,
		DurationMS: re.DurationMS,
		SessionID:  re.SessionID,
		Output:     re.Output,
		Usage:      append([]telemetry.UsageEnvelope(nil), event.Usage...),
		ToolCalls:  event.ToolCalls,
	}
}

func parseGeminiUsage(data []byte, eventType string) []telemetry.UsageEnvelope {
	if eventType != "result" {
		return nil
	}
	var receipt struct {
		providerUsageIdentity
		CostUSD *float64 `json:"cost_usd"`
	}
	if json.Unmarshal(data, &receipt) != nil {
		return nil
	}
	return []telemetry.UsageEnvelope{unboundGeminiUsageWithIdentity(receipt.CostUSD, receipt.providerUsageIdentity)}
}

func unboundGeminiUsage(cost *float64) telemetry.UsageEnvelope {
	return unboundGeminiUsageWithIdentity(cost, providerUsageIdentity{})
}

func unboundGeminiUsageWithIdentity(cost *float64, identity providerUsageIdentity) telemetry.UsageEnvelope {
	var input telemetry.UsageInput
	applyUsageIdentity(&input, identity, "gemini", "agy.print.v1")
	input.ActualCostUSD = cost
	return normalizeProviderUsage(input)
}
