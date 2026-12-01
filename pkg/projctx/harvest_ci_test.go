package projctx

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeGH answers gh's read commands from canned output and records them.
func fakeGH(list string, logs map[string]string, calls *[]string) GH {
	return func(_ context.Context, args ...string) ([]byte, error) {
		*calls = append(*calls, strings.Join(args, " "))
		if args[0] == "run" && args[1] == "list" {
			return []byte(list), nil
		}
		if args[0] == "run" && args[1] == "view" {
			return []byte(logs[args[2]]), nil
		}
		return nil, errors.New("unexpected")
	}
}

// AC-4: a cause that failed CI on two different commits becomes a pending
// proposal whose evidence names the runs; one commit's failures do not.
func TestHarvestCI_RecurringCauses(t *testing.T) {
	s := gitRepo(t, nil)
	list := `[{"databaseId":11,"headSha":"aaaaaaa1","headBranch":"main","workflowName":"ci","createdAt":"2026-11-30T01:00:00Z"},
	{"databaseId":12,"headSha":"bbbbbbb2","headBranch":"pr-7","workflowName":"ci","createdAt":"2026-11-30T02:00:00Z"},
	{"databaseId":13,"headSha":"ccccccc3","headBranch":"pr-8","workflowName":"ci","createdAt":"2026-11-30T03:00:00Z"},
	{"databaseId":14,"headSha":"ccccccc3","headBranch":"pr-8","workflowName":"ci","createdAt":"2026-11-30T04:00:00Z"}]`
	flaky := "test\tRun tests\t2026-11-30T01:00:01Z --- FAIL: TestFlakyServer (3.2s)\ntest\tRun tests\t2026-11-30T01:00:02Z ##[error]Process completed with exit code 1.\n"
	once := "lint\tLint\t2026-11-30T03:00:01Z ##[error]Process completed with exit code 1.\n"
	slow := "seal\tRun\t2026-11-30T04:00:01Z ##[error]The job running on runner r has exceeded the maximum execution time of 40 minutes.\n"
	var calls []string
	gh := fakeGH(list, map[string]string{"11": flaky, "12": flaky, "13": once + slow, "14": once + slow}, &calls)
	res := s.HarvestCI(t.Context(), gh, 10, HarvestParams{Now: day})
	assert.True(t, res.Available)
	assert.Equal(t, 4, res.Runs)
	require.Equal(t, []string{"ci-failure-test-testflakyserver"}, ids(res.Proposed.Recorded), "lint and the timeout failed on one commit only")
	f := res.Proposed.Recorded[0]
	assert.Equal(t, SourceCI, f.Source)
	assert.Contains(t, strings.Join(f.Evidence, "\n"), "ci run 11 (aaaaaaa, ci, main)")
	assert.Contains(t, strings.Join(f.Evidence, "\n"), "ci run 12 (bbbbbbb, ci, pr-7)")
	assert.Equal(t, RungEliminate, f.Rung)
	for _, c := range calls {
		assert.True(t, strings.HasPrefix(c, "run list --status failure") || strings.HasPrefix(c, "run view "), c)
	}
	approved, _ := s.Approved()
	assert.Empty(t, approved)
}

// Without gh (or offline) the harvest says so and proposes nothing.
func TestHarvestCI_WithoutGH(t *testing.T) {
	s := gitRepo(t, nil)
	gh := func(context.Context, ...string) ([]byte, error) {
		return nil, errors.New("exec: \"gh\": executable file not found")
	}
	res := s.HarvestCI(t.Context(), gh, 5, HarvestParams{Now: day})
	assert.False(t, res.Available)
	assert.Contains(t, res.Note, "gh")
	assert.Empty(t, res.Proposed.Recorded)
}
