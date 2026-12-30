package agentexec

import (
	"encoding/json"
	"errors"
	"strings"
)

// ScreenImage is an ephemeral observation of a local test app. Its filename
// is relative to the private working directory of the generation request.
type ScreenImage struct {
	Filename string
	PNG      []byte
}

func attachScreen(plan *Plan, req Request) error {
	if req.Mode != ModeGenerate {
		return errors.New("screens are only allowed during generation")
	}
	switch req.Target {
	case TargetCodex:
		plan.Argv = append([]string{"codex", "exec", "--image", req.Screen.Filename}, plan.Argv[2:]...)
	case TargetClaude:
		// Keep page content out of argv, disable tools and isolate machine output.
		plan.Argv = []string{"claude", "-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose", "--max-budget-usd", BudgetUSD(), "--strict-mcp-config", "--tools=", "--settings", `{"env":{"AUTOPUS_VERIFY_STOP":"off"}}`}
		body, err := json.Marshal(map[string]any{"type": "user", "message": map[string]any{
			"role": "user", "content": []any{
				map[string]any{"type": "image", "source": map[string]any{"type": "base64", "media_type": "image/png", "data": req.Screen.PNG}},
				map[string]any{"type": "text", "text": req.Prompt},
			},
		}})
		if err != nil {
			return err
		}
		plan.Stdin = string(body) + "\n"
	}
	return nil
}

func screenAnswer(out string) (string, error) {
	for line := range strings.SplitSeq(out, "\n") {
		var msg struct {
			Type   string `json:"type"`
			Result string `json:"result"`
			Error  bool   `json:"is_error"`
		}
		if json.Unmarshal([]byte(line), &msg) == nil && msg.Type == "result" && !msg.Error && msg.Result != "" {
			return msg.Result, nil
		}
	}
	return "", errors.New("agent returned no visual decision")
}
