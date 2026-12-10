package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
)

func runDebtCheckArgs(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	t.Chdir(dir)
	cmd := newDebtCheckCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	cmd.SetContext(context.Background())
	err := cmd.Execute()
	return out.String(), err
}

const candidateA = "package queue\n\ntype Candidate struct {\n\tID string\n\tState string\n\tCreated int\n\tDecided int\n\tLesson string\n}\n"
const candidateB = "package harness\n\ntype Candidate struct {\n\tID string\n\tState string\n\tCreated int\n\tDecided int\n\tPattern string\n}\n"

// `check --keys` prints rows a person completes with a reason; the rows
// clear the check, and once the code behind them is gone the check and the
// Stop hook report the stale rows.
func TestDebtCheck_FalsePositiveRowsFromKeys(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	writeFile(t, dir, "queue/a.go", candidateA)
	writeFile(t, dir, "harness/b.go", candidateB)
	out, err := runDebtCheckArgs(t, dir, "--keys")
	require.Error(t, err, "positive control: the parallel pair is new")
	assert.Contains(t, out, "new: harness/b.go:3 parallel")
	assert.Contains(t, out, debt.FalsePositivesPath)
	var rows []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, `parallel\u0000`) {
			rows = append(rows, l+"wire type vs domain type")
		}
	}
	require.Len(t, rows, 2, out)
	writeFile(t, dir, debt.FalsePositivesPath, debt.FalsePositivesHeader+"\n"+strings.Join(rows, "\n")+"\n")
	out, err = runDebtCheckArgs(t, dir)
	require.NoError(t, err, out)
	assert.Contains(t, out, "no new technical debt")

	require.NoError(t, os.Remove(filepath.Join(dir, "harness", "b.go")))
	out, err = runDebtCheckArgs(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "new: "+debt.FalsePositivesPath+":2 bad-declaration false positive parallel")
	assert.Contains(t, out, "A row whose item is gone is removed")

	session := "stale-false-positive"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "debt")) })
	block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"harness/b.go"})
	require.NotNil(t, block, "a stale row blocks the session that made it stale")
	assert.Contains(t, block.Reason, debt.FalsePositivesPath)
}
