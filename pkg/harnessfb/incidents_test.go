package harnessfb

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The incidents of a read are the memory writes (not the memory index) and
// the Stop blocks; they are not saved with the session record.
func TestIncidents_MemoryWritesAndStopBlocks(t *testing.T) {
	mem := "/home/u/.claude/projects/-work-repo/memory/"
	x := (&tx{}).prompt(0, "go").
		use(1, "w1", "Write", map[string]any{"file_path": mem + "e2e-needs-binary.md", "content": "---\nname: e2e\n---\nbody\n"}).
		use(2, "w2", "Write", map[string]any{"file_path": mem + "MEMORY.md", "content": "- index"}).
		use(3, "w3", "Edit", map[string]any{"file_path": mem + "other.md", "old_string": "a", "new_string": "b"}).
		use(4, "w4", "Write", map[string]any{"file_path": "/work/repo/notes/memory/x.md", "content": "not a memory"}).
		stopBlock(5, "Verification failed: `go test ./a` (did not finish).")
	p := filepath.Join(t.TempDir(), "s.jsonl")
	require.NoError(t, os.WriteFile(p, []byte(x.text()), 0o600))
	var s Session
	require.NoError(t, ReadClaudeTranscript(p, &s))
	require.Len(t, s.Incidents, 3)
	assert.Equal(t, IncidentMemory, s.Incidents[0].Kind)
	assert.Equal(t, mem+"e2e-needs-binary.md", s.Incidents[0].Path)
	assert.Contains(t, s.Incidents[0].Content, "name: e2e")
	assert.Equal(t, mem+"other.md", s.Incidents[1].Path)
	assert.Empty(t, s.Incidents[1].Content, "an edit is read from disk")
	assert.Equal(t, IncidentStopBlock, s.Incidents[2].Kind)
	assert.Contains(t, s.Incidents[2].Reason, "did not finish")
	assert.Equal(t, "language", s.Incidents[2].BlockKind)

	data, err := json.Marshal(s)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "e2e-needs-binary", "incidents are not persisted")
	s.Incidents = nil
	require.NoError(t, ReadClaudeTranscript(p, &s))
	assert.Empty(t, s.Incidents, "a second read of the same bytes finds nothing new")
}
