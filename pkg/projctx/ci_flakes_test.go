package projctx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The fixtures under testdata/cireruns are real gh output: `gh run list
// --json databaseId,headSha,headBranch,workflowName,createdAt,conclusion,attempt`
// and `gh run view <id> --attempt 1 --log-failed` of runs rerun to success
// (cut to the lines around the failure).
func cirerunGH(t *testing.T, calls *[]string) GH {
	dir := filepath.Join("testdata", "cireruns")
	return func(_ context.Context, args ...string) ([]byte, error) {
		*calls = append(*calls, strings.Join(args, " "))
		switch {
		case args[0] == "run" && args[1] == "list":
			return os.ReadFile(filepath.Join(dir, "runlist.json"))
		case args[0] == "run" && args[1] == "view" && len(args) == 6 && args[3] == "--attempt" && args[5] == "--log-failed":
			data, err := os.ReadFile(filepath.Join(dir, args[2]+"-"+args[4]+".log"))
			if errors.Is(err, os.ErrNotExist) {
				return nil, errors.New("no log")
			}
			return data, err
		}
		t.Errorf("unexpected gh call: %v", args)
		return nil, errors.New("unexpected")
	}
}

// AC-14: a test that failed in attempt 1 and passed in the rerun is a CI
// flake with its package, timing and commit; a run never rerun is not read.
func TestScanCIFlakes_RerunsFromRealGHOutput(t *testing.T) {
	var calls []string
	res := ScanCIFlakes(t.Context(), cirerunGH(t, &calls), 50)
	require.True(t, res.Available)
	assert.Equal(t, 5, res.Runs)
	assert.Equal(t, 4, res.Checked, "only the four reruns' first attempts are read")
	require.Len(t, res.Flakes, 4)
	byKey := map[string]CIFlake{}
	for _, f := range res.Flakes {
		byKey[f.Key] = f
	}
	debt := byKey["46649701076/1"]
	assert.Equal(t, "github.com/insajin/autopus-adk/pkg/debt.TestLists_LongBraceLineIsLinear", debt.Test)
	assert.InDelta(t, 1.03, debt.Seconds, 1e-9)
	assert.Equal(t, "4aff5435bdd8bf0250072375e35ea37af6417791", debt.Commit)
	assert.Contains(t, debt.Ref, "attempt 2 passed")
	for _, k := range []string{"46364387171/1", "46110182312/1"} {
		assert.Equal(t, "github.com/insajin/autopus-adk/pkg/adapter/omp.TestOMPNativeTaskHubLiveSmoke", byKey[k].Test, k)
	}
	// A test binary that timed out is the package's flake, with its time;
	// the test still running then is not named.
	timeout := byKey["45988271807/1"]
	assert.Equal(t, "github.com/insajin/autopus-adk/internal/companionmanifest", timeout.Test)
	assert.InDelta(t, 480.222, timeout.Seconds, 1e-9)
	for _, c := range calls {
		assert.NotContains(t, c, "46656304246", "a run with one attempt has nothing to compare")
	}
}

// AC-15: without gh (or offline) the scan says so and finds nothing.
func TestScanCIFlakes_WithoutGH(t *testing.T) {
	gh := func(context.Context, ...string) ([]byte, error) {
		return nil, errors.New("exec: \"gh\": executable file not found")
	}
	res := ScanCIFlakes(t.Context(), gh, 10)
	assert.False(t, res.Available)
	assert.Contains(t, res.Note, "CI 재실행을 확인하지 않았습니다")
	assert.Empty(t, res.Flakes)
}

// A failed run is read when another run of its workflow passed on the
// same commit; a subtest line and a test of another job keep their own
// package.
func TestScanCIFlakes_FailedRunWithPassOnSameCommit(t *testing.T) {
	list := runList(ghRunJSON(11, "aaaaaaa1", "main", "ci", "2026-11-30T01:00:00Z", "failure"),
		ghRunJSON(12, "aaaaaaa1", "main", "ci", "2026-11-30T01:30:00Z", "success"),
		ghRunJSON(13, "bbbbbbb2", "main", "ci", "2026-11-30T02:00:00Z", "failure"))
	log := "a\ttest\t2026-11-30T01:00:01Z --- FAIL: TestX (0.50s)\n" +
		"a\ttest\t2026-11-30T01:00:01Z     --- FAIL: TestX/sub (0.40s)\n" +
		"b\ttest\t2026-11-30T01:00:01Z --- FAIL: TestY (2.00s)\n" +
		"a\ttest\t2026-11-30T01:00:02Z FAIL\texample.com/m/a\t3.1s\n" +
		"b\ttest\t2026-11-30T01:00:02Z FAIL\texample.com/m/b\t4.2s\n"
	var calls []string
	res := ScanCIFlakes(t.Context(), fakeGH(list, map[string]string{"11": log, "13": flakyLog}, &calls), 10)
	require.Len(t, res.Flakes, 2)
	assert.Equal(t, "example.com/m/a.TestX", res.Flakes[0].Test)
	assert.Equal(t, "example.com/m/b.TestY", res.Flakes[1].Test)
	assert.Equal(t, "11/1", res.Flakes[0].Key)
	assert.Equal(t, 1, res.Checked, "run 13 has no passing run on its commit")
}
