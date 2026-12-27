package verifygate

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Review M1: RunCharged hands the cached failures to the step. The step
// is a script that prints go test -json events (no compile, so the timing is
// the script's own): TestAFails fails at once, which this HEAD's cache
// file says HEAD failed an hour ago (past the 20-minute TTL). TestBSlow
// finishes between the 6s early cut and 9s deadline, with 1.5s on each side.
// Given the known failure the step is not cut, so it
// ends on its own instead of Partial.
func TestRunCharged_PassesKnownFailuresToTheStep(t *testing.T) {
	dir := useBaselineCache(t)
	root := redRepo(t, map[string]string{"go.mod": baseModule, "add.go": baseAdd}, map[string]string{"add.go": baseAddFix})
	writeEntries(t, cacheFile(t, dir, root), map[string]baselineEntry{
		"basegate.TestAFails": {Runs: []testRun{{Failed: true, Lines: brokenLines}, {Failed: true, Lines: brokenLines}},
			At: time.Now().Add(-time.Hour), Root: root}})
	script := `echo '{"Action":"run","Package":"basegate","Test":"TestAFails"}'
echo '{"Action":"output","Package":"basegate","Test":"TestAFails","Output":"    a_test.go:1: broken"}'
echo '{"Action":"fail","Package":"basegate","Test":"TestAFails"}'
echo '{"Action":"run","Package":"basegate","Test":"TestBSlow"}'
sleep 7.5
echo '{"Action":"pass","Package":"basegate","Test":"TestBSlow"}'
echo '{"Action":"fail","Package":"basegate"}'
exit 1
`
	step := Step{Name: "go test", Argv: []string{"sh", "-c", script}, Dir: root, GoTestJSON: true, BudgetBound: true,
		GoPackages: []string{"basegate"}}

	res := RunCharged(context.Background(), root, []string{"add.go"}, []Step{step}, 9*time.Second)
	assert.False(t, slices.ContainsFunc(res.Skipped, func(s Skip) bool { return s.Baseline }),
		"the step was cut early for a failure the cache already knew: %+v", res.Skipped)
	// No time is left to ask HEAD; the earlier HEAD answer with the same
	// failure line excuses it, and the step ran to its end (no partial skip).
	assert.Nil(t, res.Failure, "a failure HEAD was seen to share was charged because the budget ran out")
	assert.Equal(t, []string{"basegate.TestAFails"}, res.Recalled)
	assert.Empty(t, res.Skipped, "the step was cut before TestBSlow finished")
}
