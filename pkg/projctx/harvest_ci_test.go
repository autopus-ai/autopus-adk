package projctx

import (
	"context"
	"errors"
	"fmt"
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

func ghRunJSON(id int, sha, branch, wf, at, conclusion string) string {
	return fmt.Sprintf(`{"databaseId":%d,"headSha":%q,"headBranch":%q,"workflowName":%q,"createdAt":%q,"conclusion":%q}`,
		id, sha, branch, wf, at, conclusion)
}

func runList(rows ...string) string { return "[" + strings.Join(rows, ",") + "]" }

const flakyLog = "test\tRun tests\t2026-11-30T01:00:01Z --- FAIL: TestFlakyServer (3.2s)\n" +
	"test\tRun tests\t2026-11-30T01:00:02Z ##[error]Process completed with exit code 1.\n"

// AC-4, F4: a failure CI shows is not a change's own — it failed and passed
// on the same commit — becomes a pending proposal saying so, with the runs.
func TestHarvestCI_FlakyOnTheSameCommit(t *testing.T) {
	s := gitRepo(t, nil)
	list := runList(ghRunJSON(11, "aaaaaaa1", "main", "ci", "2026-11-30T01:00:00Z", "failure"),
		ghRunJSON(12, "aaaaaaa1", "main", "ci", "2026-11-30T01:30:00Z", "success"))
	var calls []string
	res := s.HarvestCI(t.Context(), fakeGH(list, map[string]string{"11": flakyLog}, &calls), 10, HarvestParams{Now: day})
	require.Equal(t, []string{"ci-failure-test-testflakyserver"}, ids(res.Proposed.Recorded))
	f := res.Proposed.Recorded[0]
	assert.Equal(t, SourceCI, f.Source)
	assert.Contains(t, f.Claim, "failed and then passed on the same commit")
	assert.Contains(t, strings.Join(f.Evidence, "\n"), "failed: ci run 11 (aaaaaaa, ci, main)")
	assert.Contains(t, strings.Join(f.Evidence, "\n"), "passed: ci run 12 (aaaaaaa, ci, main)")
	for _, c := range calls {
		assert.True(t, strings.HasPrefix(c, "run list ") || strings.HasPrefix(c, "run view "), c)
	}
	approved, _ := s.Approved()
	assert.Empty(t, approved)
}

// F4: failing on two branches with a passing run between is intermittent;
// the claim does not tell the agent to ignore it.
func TestHarvestCI_IntermittentAcrossBranches(t *testing.T) {
	s := gitRepo(t, nil)
	list := runList(ghRunJSON(11, "aaaaaaa1", "main", "ci", "2026-11-30T01:00:00Z", "failure"),
		ghRunJSON(12, "bbbbbbb2", "pr-7", "ci", "2026-11-30T02:00:00Z", "success"),
		ghRunJSON(13, "ccccccc3", "pr-8", "ci", "2026-11-30T03:00:00Z", "failure"))
	var calls []string
	res := s.HarvestCI(t.Context(), fakeGH(list, map[string]string{"11": flakyLog, "13": flakyLog}, &calls), 10, HarvestParams{Now: day})
	require.Len(t, res.Proposed.Recorded, 1)
	assert.Contains(t, res.Proposed.Recorded[0].Claim, "check whether it fails on the base branch")
	assert.NotContains(t, res.Proposed.Recorded[0].Claim, "not evidence against")
}

// F4: one branch failing the same way on new commits is that branch's own
// failure, and two different findings of one step are two causes: neither
// is a fact.
func TestHarvestCI_OwnFailuresAreNotFacts(t *testing.T) {
	s := gitRepo(t, nil)
	parse := "test\tRun tests\t2026-11-30T01:00:01Z --- FAIL: TestParseConfig (0.0s)\n" +
		"test\tRun tests\t2026-11-30T01:00:01Z     config_test.go:9: want port 8080, got 0\n"
	lint := func(finding string) string {
		return "lint\tLint\t2026-11-30T03:00:01Z ##[error]" + finding + "\nlint\tLint\t2026-11-30T03:00:02Z ##[error]Process completed with exit code 1.\n"
	}
	list := runList(ghRunJSON(101, "aaaaaaa1", "feature-x", "ci", "2026-11-30T01:00:00Z", "failure"),
		ghRunJSON(102, "bbbbbbb2", "feature-x", "ci", "2026-11-30T02:00:00Z", "failure"),
		ghRunJSON(103, "ccccccc3", "main", "lint", "2026-11-30T03:00:00Z", "failure"),
		ghRunJSON(104, "ddddddd4", "main", "lint", "2026-11-30T04:00:00Z", "success"),
		ghRunJSON(105, "eeeeeee5", "main", "lint", "2026-11-30T05:00:00Z", "failure"))
	logs := map[string]string{"101": parse, "102": parse, "103": lint("a.go:3: unused variable x"), "105": lint("b.go:9: shadowed err")}
	var calls []string
	res := s.HarvestCI(t.Context(), fakeGH(list, logs, &calls), 10, HarvestParams{Now: day})
	assert.True(t, res.Available)
	assert.Empty(t, res.Proposed.Recorded)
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

// An older gh rejects the unknown attempt field; the run list must still be
// read without it instead of failing the whole CI harvest.
func TestListRuns_OldGHWithoutAttemptField(t *testing.T) {
	var queries []string
	gh := func(_ context.Context, args ...string) ([]byte, error) {
		q := args[len(args)-1]
		queries = append(queries, q)
		if strings.Contains(q, "attempt") {
			return nil, errors.New(`Unknown JSON field: "attempt"`)
		}
		return []byte(`[{"databaseId":7,"headSha":"abc","conclusion":"failure","createdAt":"2026-12-01T00:00:00Z"}]`), nil
	}
	runs, err := listRuns(context.Background(), gh, 5)
	require.NoError(t, err)
	require.Len(t, runs, 1)
	assert.Equal(t, int64(7), runs[0].ID)
	assert.Len(t, queries, 2)

	// Positive control: a gh that fails for every query still reports the error.
	_, err = listRuns(context.Background(), func(context.Context, ...string) ([]byte, error) {
		return nil, errors.New("gh: not logged in")
	}, 5)
	assert.Error(t, err)
}
