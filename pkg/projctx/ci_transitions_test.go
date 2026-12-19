package projctx

import (
	"context"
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
