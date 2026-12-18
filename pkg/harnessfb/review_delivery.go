package harnessfb

import (
	"encoding/json"
	"strings"
	"time"
)

// Codex returns a routing address when a reviewer starts. Keep the span
// open across observations until the corresponding final message arrives.
func (s *Session) codexDispatch(id string, raw json.RawMessage) bool {
	sp, ok := s.Open[id]
	if !ok || sp.Kind != "review" {
		return false
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		raw = json.RawMessage(text)
	}
	var reply struct {
		Task  string `json:"task_name"`
		Agent string `json:"agent_id"`
	}
	if json.Unmarshal(raw, &reply) != nil {
		return false
	}
	key := reply.Task
	if key == "" {
		key = reply.Agent
	}
	if key == "" || len(key) > 180 {
		return false
	}
	delete(s.Open, id)
	s.Open["codex:"+key] = sp
	return true
}

func (s *Session) codexReport(author string, raw json.RawMessage, at time.Time) {
	id := "codex:" + author
	if s.Open[id].Kind != "review" {
		return
	}
	var parts []block
	if json.Unmarshal(raw, &parts) != nil {
		return
	}
	var b strings.Builder
	for _, part := range parts {
		if part.Type == "input_text" {
			b.WriteString(part.Text)
		}
	}
	text := b.String()
	if !strings.HasPrefix(text, "Message Type: FINAL_ANSWER\n") {
		return
	}
	_, report, ok := strings.Cut(text, "\nPayload:\n")
	if !ok {
		return
	}
	data, _ := json.Marshal(report)
	s.result(block{ToolUseID: id, Content: data}, at)
}

func structureVerdict(report string, classes map[string]int) string {
	if classes["symptom-fix"] > 0 {
		return "fail"
	}
	fenced := false
	result := ""
	for _, line := range strings.Split(report, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		switch line {
		case "Structure: FAIL":
			return "fail"
		case "Structure: PASS":
			if result == "" {
				result = "pass"
			}
		case "Structure: N/A":
			result = "unknown"
		}
	}
	if result == "unknown" {
		return ""
	}
	return result
}
