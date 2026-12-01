package harnessfb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// AC-5: the model a finished review ran on, as Claude Code records it in
// the tool result, is part of the review state; a review without it says
// nothing.
func TestReviewState_NamesTheModel(t *testing.T) {
	x := (&tx{}).prompt(0, "go").
		use(1, "e1", "Edit", map[string]any{"file_path": "a.go"}).
		use(2, "r1", "Agent", map[string]any{"subagent_type": "reviewer", "description": "review the change"})
	x.add(60, map[string]any{"type": "user", "message": map[string]any{"content": []any{
		map[string]any{"type": "tool_result", "tool_use_id": "r1", "content": "Verdict: APPROVE"}}},
		"toolUseResult": map[string]any{"status": "completed", "resolvedModel": "claude-opus-5-5"}})
	p := filepath.Join(t.TempDir(), "s.jsonl")
	require.NoError(t, os.WriteFile(p, []byte(x.text()), 0o600))
	st := CurrentReviewState(t.TempDir(), "s1", p)
	require.True(t, st.Known)
	assert.Equal(t, 1, st.Reviews)
	assert.Equal(t, "claude-opus-5-5", st.Model)

	y := (&tx{}).prompt(0, "go").use(2, "r1", "Agent", map[string]any{"subagent_type": "reviewer", "description": "review"}).
		result(60, "r1", "Verdict: APPROVE")
	q := filepath.Join(t.TempDir(), "s.jsonl")
	require.NoError(t, os.WriteFile(q, []byte(y.text()), 0o600))
	st = CurrentReviewState(t.TempDir(), "s2", q)
	require.Equal(t, 1, st.Reviews)
	assert.Empty(t, st.Model)
}
