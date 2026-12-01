package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// optInMutation lets the Stop hook run the mutation step in this test.
func optInMutation(t *testing.T) {
	t.Helper()
	mutationOptIns.Store(t.Name(), true)
	t.Cleanup(func() { mutationOptIns.Delete(t.Name()) })
}

const addCapped = "package stopgate\n\nfunc Add(a, b int) int {\n\tif a > 100 {\n\t\treturn 100\n\t}\n\treturn a + b\n}\n"

// addRunsTest calls Add and checks nothing about what it returns.
const addRunsTest = "package stopgate\n\nimport \"testing\"\n\nfunc TestAddRuns(t *testing.T) {\n\t_ = Add(500, 1)\n}\n"

// The survivors ride on the verification round, so the reviewer it starts
// gets them, and `auto verify stop --last` prints them again. The stop is
// not blocked by them: the round is the only block.
func TestVerifyStop_MutationSurvivorsReachTheReviewRound(t *testing.T) {
	optInFollowup(t, "")
	optInMutation(t)
	session := "mutation-round"
	t.Cleanup(func() { resetStopState(session) })
	dir := newStopRepo(t, addCapped)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "runs_test.go"), []byte(addRunsTest), 0o644))

	got := runStopReply(t, dir, session, "Add에 상한을 넣었습니다.")
	require.Equal(t, "block", got.Decision, got.SystemMessage)
	assert.Contains(t, got.Reason, "add.go:4: flip comparison: `a > 100` -> `a <= 100`")
	assert.Contains(t, got.Reason, "the changed tests (TestAddRuns) still pass")
	assert.Contains(t, got.Reason, "add.go:5: return zero value: `100` -> `0`")
	assert.Contains(t, got.Reason, "Hand the survivors")
	assert.Contains(t, got.Reason, "give them to the reviewer")

	wd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(wd) })
	cmd := newVerifyStopCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--last"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "add.go:4: flip comparison")
}

// Off by environment: the same tree gets no mutation note.
func TestVerifyStop_MutationStepOffByDefaultInTests(t *testing.T) {
	session := "mutation-off"
	t.Cleanup(func() { resetStopState(session) })
	dir := newStopRepo(t, addCapped)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "runs_test.go"), []byte(addRunsTest), 0o644))
	got := runStopReply(t, dir, session, "Add에 상한을 넣었습니다.")
	assert.NotContains(t, got.Reason+got.SystemMessage, "auto verify mutate")
}

// A strong changed test: the stop reports every mutant killed, one line.
func TestVerifyStop_MutationAllKilledIsOneLine(t *testing.T) {
	optInMutation(t)
	session := "mutation-killed"
	t.Cleanup(func() { resetStopState(session) })
	dir := newStopRepo(t, addCapped)
	strong := "package stopgate\n\nimport \"testing\"\n\nfunc TestAddCap(t *testing.T) {\n" +
		"\tif Add(500, 1) != 100 || Add(100, 1) != 101 || Add(101, 0) != 100 {\n\t\tt.Fatal(\"cap\")\n\t}\n}\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "cap_test.go"), []byte(strong), 0o644))
	got := runStopReply(t, dir, session, "Add에 상한을 넣었습니다.")
	assert.Empty(t, got.Decision, got.Reason)
	assert.Contains(t, got.SystemMessage, "the changed tests killed all")
	assert.NotContains(t, got.SystemMessage, "Survived")
}

// A change over the stop's line cap is not mutated in the hook: one line
// asks the agent to run it, and no result is claimed.
func TestVerifyStop_MutationOverTheLineCapIsOneLine(t *testing.T) {
	optInMutation(t)
	session := "mutation-cap"
	t.Cleanup(func() { resetStopState(session) })
	dir := newStopRepo(t, addCapped)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "runs_test.go"), []byte(addRunsTest), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "autopus.yaml"),
		[]byte("mode: full\nproject_name: p\nplatforms: [claude-code]\nverify:\n  mutation: {stop_max_lines: 2}\n"), 0o644))
	got := runStopReply(t, dir, session, "Add에 상한을 넣었습니다.")
	msg := got.Reason + got.SystemMessage
	assert.Contains(t, msg, "not run in the Stop hook: the change adds or edits 6 Go lines, over the stop's limit of 2")
	assert.NotContains(t, msg, "Survived")
	assert.NotContains(t, msg, "killed all")
}
