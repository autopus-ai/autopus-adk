package verifygate

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// baseFlaky fails on every odd run, counted in the file FLAKE_COUNTER names:
// the change's run is run 1 (fails), HEAD's two runs are 2 (passes) and 3
// (fails).
const baseFlaky = "package basegate\n\nimport (\n\t\"os\"\n\t\"strconv\"\n\t\"testing\"\n)\n\n" +
	"func TestUnderLoad(t *testing.T) {\n\tp := os.Getenv(\"FLAKE_COUNTER\")\n\tdata, _ := os.ReadFile(p)\n" +
	"\tn, _ := strconv.Atoi(string(data))\n\tn++\n\tif err := os.WriteFile(p, []byte(strconv.Itoa(n)), 0o600); err != nil {\n" +
	"\t\tt.Fatal(err)\n\t}\n\tif n%2 == 1 {\n\t\tt.Fatalf(\"took 1.027s, bound 1s (run %d)\", n)\n\t}\n}\n"

// AC-11, AC-18: a failed test HEAD both fails and passes is reported as
// flaky on HEAD, with its time, and is still the change's failure: the
// ledger never excuses or skips it.
func TestRunCharged_ReportsATestFlakyOnHEAD(t *testing.T) {
	t.Setenv("FLAKE_COUNTER", filepath.Join(t.TempDir(), "count"))
	base := baselineBase()
	delete(base, "env_test.go")
	base["flaky_test.go"] = baseFlaky
	root := redRepo(t, base, map[string]string{"add.go": baseAddFix})
	res := runCharged(t, root)
	require.NotNil(t, res.Failure, "a flaky failure still fails the run")
	require.Len(t, res.Flaky, 1)
	f := res.Flaky[0]
	assert.Equal(t, "basegate.TestUnderLoad", f.Test)
	assert.Equal(t, 1, f.Failed)
	assert.Equal(t, 1, f.Passed)
}

// AC-12: a test HEAD fails every time is not flaky.
func TestRunCharged_AlwaysFailingOnHEADIsNotFlaky(t *testing.T) {
	root := redRepo(t, baselineBase(), map[string]string{"add.go": baseAddFix})
	res := runCharged(t, root)
	assert.Equal(t, []string{"basegate.TestNeedsTool"}, res.Preexisting)
	assert.Empty(t, res.Flaky)
}

func TestHeadResultFlaky_TopLevelMixedRunsOnly(t *testing.T) {
	h := headResult{runs: map[string][]testRun{
		"p.TestA":     {{Failed: true, Seconds: 1.03}, {Seconds: 0.9}},
		"p.TestA/sub": {{Failed: true}, {}},
		"p.TestB":     {{Failed: true}, {Failed: true}},
		"p.TestC":     {{Failed: true}, {}},
	}, decided: map[string]bool{"p.TestC": true}}
	got := h.flaky([]string{"p.TestA", "p.TestA/sub", "p.TestB", "p.TestC"})
	assert.Equal(t, []FlakyTest{{Test: "p.TestA", Failed: 1, Passed: 1, FailedSeconds: 1.03}}, got)
}

// testRuns keeps go test's elapsed time of each run.
func TestTestRuns_KeepsElapsed(t *testing.T) {
	out := []byte(`{"Action":"run","Package":"p","Test":"TestA"}` + "\n" +
		`{"Action":"fail","Package":"p","Test":"TestA","Elapsed":1.03}` + "\n")
	runs := testRuns(out)
	require.Len(t, runs["p.TestA"], 1)
	assert.InDelta(t, 1.03, runs["p.TestA"][0].Seconds, 1e-9)
}
