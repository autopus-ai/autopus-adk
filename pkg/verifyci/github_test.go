package verifyci

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	githubHead   = "04c8347561091bd32cab0640aa902c47007c6951"
	githubTree   = "7e353ce8fa7c34d2aa45250c9b59110a10850576"
	githubRuns   = "repos/acme/project/actions/workflows/ci.yaml/runs?branch=feature%2Ftest&event=push&per_page=1"
	githubCommit = "repos/acme/project/git/commits/" + githubHead
	githubJobs   = "repos/acme/project/actions/runs/42/attempts/2/jobs?per_page=100&page="
)

type githubReplies map[string]string

func (r githubReplies) Get(_ context.Context, path string) ([]byte, error) {
	if s, ok := r[path]; ok {
		return []byte(s), nil
	}
	return nil, errors.New("sensitive upstream token")
}

func githubJob(id int, name string) string {
	return fmt.Sprintf(`{"id":%d,"run_id":42,"run_attempt":2,"head_sha":"%s","name":%q,"status":"completed","conclusion":"success"}`, id, githubHead, name)
}

func githubFixture() (WorkflowTrust, githubReplies) {
	return WorkflowTrust{Repository: "acme/project", Workflow: ".github/workflows/ci.yaml", Branch: "feature/test", Checks: []string{"test", "lint"}}, githubReplies{
		githubRuns:       `{"total_count":26,"workflow_runs":[{"id":42,"run_attempt":2,"head_sha":"` + githubHead + `","head_branch":"feature/test","path":".github/workflows/ci.yaml","event":"push","repository":{"full_name":"acme/project"},"head_repository":{"full_name":"acme/project"},"status":"completed","conclusion":"success"}]}`,
		githubCommit:     `{"sha":"` + githubHead + `","tree":{"sha":"` + githubTree + `"}}`,
		githubJobs + "1": `{"total_count":2,"jobs":[` + githubJob(1, "test") + "," + githubJob(2, "lint") + `]}`,
	}
}

func TestLatestVerifiesRunAndAttempt(t *testing.T) {
	p, valid := githubFixture()
	got, err := Latest(t.Context(), valid, p)
	require.NoError(t, err)
	require.Equal(t, VerifiedRun{ID: 42, Attempt: 2, SHA: githubHead, Tree: githubTree}, got)
	for _, tc := range []struct{ name, endpoint, before, after string }{
		{"repository", githubRuns, "acme/project", "other/project"},
		{"fork", githubRuns, `"head_repository":{"full_name":"acme/project"}`, `"head_repository":{"full_name":"other/project"}`},
		{"PR", githubRuns, "push", "pull_request"},
		{"workflow", githubRuns, "ci.yaml", "other.yaml"},
		{"branch", githubRuns, "feature/test", "main"},
		{"attempt", githubRuns, `"run_attempt":2`, `"run_attempt":0`},
		{"in progress", githubRuns, "completed", "in_progress"},
		{"cancelled", githubRuns, "success", "cancelled"},
		{"invalid hash", githubRuns, githubHead, "invalid"},
		{"different commit", githubCommit, githubHead, githubTree},
		{"short tree", githubCommit, githubTree, githubTree[:8]},
		{"invalid hex", githubCommit, githubTree, strings.Repeat("z", 40)},
		{"check failed", githubJobs + "1", "success", "failure"},
		{"check incomplete", githubJobs + "1", "completed", "queued"},
		{"wrong attempt", githubJobs + "1", `"run_attempt":2`, `"run_attempt":1`},
		{"wrong run", githubJobs + "1", `"run_id":42`, `"run_id":41`},
		{"wrong commit", githubJobs + "1", githubHead, githubTree},
		{"check prefix", githubJobs + "1", `"test"`, `"test-other"`},
		{"duplicate job", githubJobs + "1", `"id":2`, `"id":1`},
		{"truncated page", githubJobs + "1", `"total_count":2`, `"total_count":3`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, r := githubFixture()
			r[tc.endpoint] = strings.Replace(r[tc.endpoint], tc.before, tc.after, 1)
			result, err := Latest(t.Context(), r, p)
			require.Error(t, err)
			require.Equal(t, VerifiedRun{}, result)
		})
	}
}

func TestLatestChecksEntireJobList(t *testing.T) {
	p, r := githubFixture()
	jobs := []string{githubJob(1, "test")}
	for id := 2; id <= 100; id++ {
		jobs = append(jobs, githubJob(id, fmt.Sprintf("shard %d", id)))
	}
	r[githubJobs+"1"] = `{"total_count":101,"jobs":[` + strings.Join(jobs, ",") + `]}`
	_, err := Latest(t.Context(), r, p)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "sensitive")
	r[githubJobs+"2"] = `{"total_count":101,"jobs":[` + githubJob(101, "lint") + `]}`
	got, err := Latest(t.Context(), r, p)
	require.NoError(t, err)
	require.Equal(t, githubTree, got.Tree)
	p.Checks = []string{"test"}
	r[githubJobs+"2"] = `{"total_count":101,"jobs":[` + githubJob(101, "test") + `]}`
	_, err = Latest(t.Context(), r, p)
	require.ErrorContains(t, err, "test")
}

func TestLatestHidesAPIAndParseFailures(t *testing.T) {
	for _, endpoint := range []string{githubRuns, githubCommit, githubJobs + "1"} {
		p, r := githubFixture()
		delete(r, endpoint)
		_, err := Latest(t.Context(), r, p)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "sensitive")
		r[endpoint] = `~sensitive upstream response`
		_, err = Latest(t.Context(), r, p)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "~")
	}
}
