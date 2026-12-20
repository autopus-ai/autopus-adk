package projctx

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCITransitions(t *testing.T) {
	runs := `[
 {"databaseId":8,"headBranch":"b","headSha":"new","workflowName":"CI","workflowDatabaseId":11,"conclusion":"success","attempt":2,"createdAt":"2026-12-03T00:00:00Z"},
 {"databaseId":7,"headBranch":"b","headSha":"old","workflowName":"CI","workflowDatabaseId":22,"conclusion":"failure","createdAt":"2026-12-02T00:00:00Z"},
 {"databaseId":6,"headBranch":"b","headSha":"old","workflowName":"CI","workflowDatabaseId":11,"conclusion":"failure","createdAt":"2026-12-02T00:00:00Z"},
 {"databaseId":5,"headBranch":"b","headSha":"other","workflowName":"CI","workflowDatabaseId":11,"conclusion":"failure","createdAt":"2026-12-01T00:00:00Z"}]`
	gh := func(_ context.Context, args ...string) ([]byte, error) {
		if args[1] == "list" {
			return []byte(runs), nil
		}
		if args[2] == "5" {
			t.Fatal("read unrelated run")
		}
		return []byte("ci\tunit\t2026-12-01T00:00:00Z --- FAIL: TestShared (0.3s)\nprivate log"), nil
	}
	rows, err := CITransitions(t.Context(), gh, "b", []string{"old", "new"})
	require.NoError(t, err)
	states := map[string]string{}
	for _, r := range rows {
		states[r.Key] = r.State
		require.Equal(t, "test:TestShared", r.Cause)
	}
	require.Equal(t, map[string]string{"7/1": "open", "6/1": "recovered", "8/1": "rerun"}, states)
	_, err = CITransitions(t.Context(), func(c context.Context, a ...string) ([]byte, error) {
		if strings.Contains(strings.Join(a, " "), "--log-failed") {
			return nil, errors.New("offline")
		}
		return gh(c, a...)
	}, "b", []string{"old", "new"})
	require.ErrorContains(t, err, "offline")
}

func TestCITransitionLongLog(t *testing.T) {
	big := strings.Repeat("ordinary\n", ciLogBytes/8)
	out, err := failedLog(t.Context(), func(context.Context, ...string) ([]byte, error) {
		return []byte("--- FAIL: TestFirst (0.1s)\n" + big + "--- FAIL: TestLast (0.2s)\nFAIL\texample/late\t1.0s\n"), nil
	}, ghRun{ID: 7}, 1)
	require.NoError(t, err)
	require.LessOrEqual(t, len(out), ciLogBytes)
	require.Contains(t, out, "TestFirst")
	require.Contains(t, out, "TestLast")
	require.Contains(t, out, "example/late")
}

func TestCITransitionsSuperseded(t *testing.T) {
	gh := func(_ context.Context, args ...string) ([]byte, error) {
		if args[1] == "list" {
			return []byte(`[
 {"databaseId":1,"workflowDatabaseId":9,"workflowName":"CI","headBranch":"b","headSha":"first","conclusion":"cancelled","createdAt":"2026-12-01T00:00:00Z"},
 {"databaseId":2,"workflowDatabaseId":9,"workflowName":"CI","headBranch":"b","headSha":"next","conclusion":"cancelled","createdAt":"2026-12-02T00:00:00Z"},
 {"databaseId":3,"workflowDatabaseId":9,"workflowName":"CI","headBranch":"b","headSha":"last","conclusion":"success","createdAt":"2026-12-03T00:00:00Z"}]`), nil
		}
		if args[2] == "2" {
			return []byte(`{"jobs":[{"conclusion":"cancelled"}]}`), nil
		}
		if args[len(args)-1] == "jobs" {
			return []byte(`{"jobs":[{"conclusion":"failure"},{"conclusion":"cancelled"}]}`), nil
		}
		return []byte("--- FAIL: TestShared (0.1s)"), nil
	}
	rows, err := CITransitions(t.Context(), gh, "b", []string{"first", "next", "last"})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "first", rows[0].Failed)
	require.Equal(t, "last", rows[0].Passed)
	require.Equal(t, "test:TestShared", rows[0].Cause)
}

func TestCITransitionsCancellationBudget(t *testing.T) {
	// A long-lived PR may supersede many healthy jobs before one fails.
	var runs []ghRun
	for i := range 22 {
		r := ghRun{ID: int64(i + 1), HeadSha: "abc", HeadBranch: "b", WorkflowName: "CI", WorkflowID: 9, Conclusion: "cancelled"}
		if i == 21 {
			r.Conclusion = "failure"
		}
		runs = append(runs, r)
	}
	gh := func(_ context.Context, a ...string) ([]byte, error) {
		if a[1] == "list" {
			return json.Marshal(runs)
		}
		if a[len(a)-1] == "jobs" {
			return []byte(`{"jobs":[{"conclusion":"cancelled"}]}`), nil
		}
		return []byte("--- FAIL: TestLate (0.2s)"), nil
	}
	rows, err := CITransitions(t.Context(), gh, "b", []string{"abc"})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "22/1", rows[0].Key)
	for i := range runs {
		runs[i].Conclusion = "failure"
	}
	_, err = CITransitions(t.Context(), gh, "b", []string{"abc"})
	require.ErrorContains(t, err, "failed attempts")
}
