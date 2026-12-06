package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/qa/intent"
)

func runQAIntentAnswerCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := NewRootCmd()
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(append([]string{"qa", "intent", "answer"}, args...))
	err := root.Execute()
	return out.String(), err
}

func TestQAIntentAnswerCmd_NumbersOptionsFromOne(t *testing.T) {
	dir := t.TempDir()
	path := intent.QuestionsPath(dir, "INTENT-words")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(`[
  {"id":"Q1","criterion":"AC-3","question":"Spelling?","options":["lowercase","first seen"],"recommended":0},
  {"id":"Q2","criterion":"AC-1","question":"Layout?","options":["word count","count word"],"recommended":0}
]`), 0o644))

	// Not a terminal (as when an agent runs it): the pick is the agent's.
	probe := composeTTYProbe
	t.Cleanup(func() { composeTTYProbe = probe })
	composeTTYProbe = func() bool { return false }
	out, err := runQAIntentAnswerCLI(t, "INTENT-words", "Q2=2", "--project-dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "Q2 (AC-1) 2. count word (agent)")
	assert.Contains(t, out, "still open: Q1")

	out, err = runQAIntentAnswerCLI(t, "INTENT-words", "--recommended", "--project-dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "Q1 (AC-3) 1. lowercase (recommended)")
	assert.Contains(t, out, "Q2 (AC-1) 2. count word (agent)")
	assert.Contains(t, out, "next: auto qa go INTENT-words")

	for _, bad := range [][]string{{"INTENT-words", "Q1=3"}, {"INTENT-words", "Q1"}, {"INTENT-words", "Q1=x"}, {"INTENT-words"}} {
		_, err := runQAIntentAnswerCLI(t, append(bad, "--project-dir", dir)...)
		assert.Equal(t, intent.CodeAnswerInvalid, intent.ErrorCode(err), "%v", bad)
	}
}

// A person answering at a terminal is recorded as the user; the same command
// from a non-terminal caller is recorded as an agent (positive control).
func TestQAIntentAnswerCmd_RecordsWhoAnswered(t *testing.T) {
	dir := t.TempDir()
	path := intent.QuestionsPath(dir, "INTENT-who")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(`[
  {"id":"Q1","criterion":"AC-1","question":"Which?","options":["a","b"],"recommended":0}
]`), 0o644))

	probe := composeTTYProbe
	t.Cleanup(func() { composeTTYProbe = probe })

	composeTTYProbe = func() bool { return false }
	out, err := runQAIntentAnswerCLI(t, "INTENT-who", "Q1=2", "--project-dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "2. b (agent)")

	// An agent relaying the person's choice from the question tool says so.
	out, err = runQAIntentAnswerCLI(t, "INTENT-who", "--asked", "Q1=1", "--project-dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "1. a (user)")

	composeTTYProbe = func() bool { return true }
	out, err = runQAIntentAnswerCLI(t, "INTENT-who", "Q1=2", "--project-dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "2. b (user)")
}
