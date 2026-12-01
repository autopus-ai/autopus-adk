package harnessfb

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// launch is a reviewer agent's tool use and the result Claude Code writes
// for it, with the model it resolved.
func launch(id, text, status, model string) []string {
	return []string{
		`{"type":"assistant","timestamp":"TS","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"Agent","input":{"subagent_type":"reviewer","name":"rev"}}]}}`,
		`{"type":"user","timestamp":"TS","message":{"content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"` + text + `"}]},` +
			`"toolUseResult":{"status":"` + status + `","resolvedModel":"` + model + `"}}`,
	}
}

// AC-5, F4: the model a review ran on is the one Claude Code resolved for
// the reviewer: on a foreground review's result, on a background review's
// launch (its completion notice names none), and on a teammate's spawn. A
// context suffix is not part of the name; a review whose results name no
// model leaves it empty.
func TestReviewState_NamesTheModel(t *testing.T) {
	fg := append([]string{rvEdit}, launch("r1", "Verdict: APPROVE", "completed", "claude-opus-5-5")...)
	assert.Equal(t, "claude-opus-5-5", reviewStateOf(t, fg...).Model)

	bg := append([]string{rvEdit}, launch("r2", "Async agent launched successfully. agentId: a1", "async_launched", "claude-fable-5-2[1m]")...)
	bg = append(bg, `{"type":"user","timestamp":"TS","message":{"role":"user","content":"<task-notification>\n<task-id>a1</task-id>\n`+
		`<tool-use-id>r2</tool-use-id>\n<status>completed</status>\n<result>Verdict: APPROVE</result>\n</task-notification>"}}`)
	st := reviewStateOf(t, bg...)
	assert.Equal(t, 1, st.Reviews)
	assert.Equal(t, "claude-fable-5-2", st.Model)

	mate := append([]string{rvEdit}, launch("r3", `Spawned successfully.\nagent_id: rev@team\nname: rev`, "teammate_spawned", "claude-opus-5-5")...)
	mate = append(mate, `{"type":"user","timestamp":"TS","message":{"role":"user","content":"Another Claude session sent a message:\n`+
		`<teammate-message teammate_id=\"rev\">\nVerdict: APPROVE\n</teammate-message>"}}`)
	st = reviewStateOf(t, mate...)
	assert.Equal(t, 1, st.Reviews)
	assert.Equal(t, "claude-opus-5-5", st.Model)

	none := append([]string{rvEdit}, review("r4", "APPROVE")...)
	st = reviewStateOf(t, none...)
	assert.Equal(t, 1, st.Reviews)
	assert.Empty(t, st.Model)
}
