package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPostCIChecks(t *testing.T) {
	for _, tc := range []struct {
		head, checks string
		want         bool
	}{
		{"abc", `{"status":"COMPLETED","conclusion":"SUCCESS"},{"state":"SUCCESS"}`, true},
		{"def", `{"state":"SUCCESS"}`, false},
		{"abc", `{"state":"SUCCESS"},{"status":"IN_PROGRESS"}`, false},
		{"abc", `{"state":"SUCCESS"},{"status":"COMPLETED","conclusion":"FAILURE"}`, false},
		{"abc", `{"status":"COMPLETED","conclusion":"SKIPPED"}`, false},
		{"abc", "", false},
	} {
		data := fmt.Sprintf(`{"headRefOid":%q,"statusCheckRollup":[%s]}`, tc.head, tc.checks)
		var pr feedbackPR
		require.NoError(t, json.Unmarshal([]byte(data), &pr))
		require.Equal(t, tc.want, pr.green("abc"), data)
	}
}

func TestPostCIReviewDelivery(t *testing.T) {
	dir := newStopRepo(t, "")
	reviewGitT(t, dir, "remote", "add", "origin", "https://github.com/example/repo.git")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	head := writeAndCommit(t, dir, "x.go", "package stopgate\n")
	t.Chdir(dir)
	t.Setenv(harnessFeedbackEnv, "")
	old := launchFeedback
	t.Cleanup(func() { launchFeedback = old })
	var launched string
	launchFeedback = func(dir, sha string) error { launched = sha; return nil }
	_, code := checkReview(t, dir)
	require.Equal(t, 3, code)
	require.Empty(t, launched)
	putReview(t, dir, head, verdictPass)
	_, code = checkReview(t, dir)
	require.Equal(t, 0, code)
	require.Equal(t, head, launched)
}

func TestPostCIResume(t *testing.T) {
	dir := newStopRepo(t, "")
	t.Chdir(dir)
	t.Setenv(harnessFeedbackEnv, "")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	head := writeAndCommit(t, dir, "x.go", "package stopgate\n")
	putReview(t, dir, head, verdictPass)
	saved := contextGH
	t.Cleanup(func() { contextGH = saved })
	checks := "PENDING"
	offline := true
	lists := 0
	contextGH = func(_ context.Context, args ...string) ([]byte, error) {
		switch args[0] + " " + args[1] {
		case "pr view":
			return []byte(fmt.Sprintf(`{"headRefOid":"%s","headRefName":"b","number":7,"commits":[{"oid":"%s"}],"statusCheckRollup":[{"state":"%s"}]}`, head, head, checks)), nil
		case "run list":
			lists++
			if offline {
				return nil, fmt.Errorf("network failure")
			}
			return []byte("[]"), nil
		}
		return nil, fmt.Errorf("unexpected command %v", args)
	}
	run := func() (string, error) { return runAuto(t, "harness", "feedback", "--resume", "--json") }
	_, err := run()
	require.Error(t, err)
	out, err := runAuto(t, "harness", "feedback", "--json")
	require.NoError(t, err)
	require.Contains(t, out, "waiting")
	require.NotContains(t, out, "\"complete\"")
	checks = "SUCCESS"
	_, err = run()
	require.Error(t, err)
	offline = false
	out, err = run()
	require.NoError(t, err)
	require.Contains(t, out, "\"complete\"")
	n := lists
	require.Positive(t, n)
	_, err = run()
	require.NoError(t, err)
	require.Equal(t, n, lists)
}
