package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Half-wired code is a report: `auto debt` lists it apart and never as new
// against the baseline, while a parallel pair added in the same setup is.
func TestDebt_OrphansAreNotNewAgainstTheBaseline(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	writeFile(t, dir, "util/unused.go", "package util\n\nfunc NeverCalled() int { return 1 }\n")
	writeFile(t, dir, "queue/a.go", candidateA)
	writeFile(t, dir, "harness/b.go", candidateB)

	out, err := runCobra(t, dir, newDebtCmd(), "--no-churn")
	require.NoError(t, err, out)
	assert.Contains(t, out, "util/unused.go:3 uncalled-code NeverCalled", "the orphan is measured and listed")
	var newLines []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "  new: ") {
			newLines = append(newLines, l)
		}
	}
	joined := strings.Join(newLines, "\n")
	assert.Contains(t, joined, "harness/b.go:3 parallel", "positive control: a real new item is new")
	assert.NotContains(t, joined, "orphan", out)

	// `check` (and the Stop hook) never measure orphans: the same setup
	// blocks on the parallel pair alone.
	out, err = runDebtCheckArgs(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "harness/b.go:3 parallel")
	assert.NotContains(t, out, "orphan")
}
