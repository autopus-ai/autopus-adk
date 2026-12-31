package verifyci

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"

	"github.com/insajin/autopus-adk/pkg/cireport"
)

var githubObjectID = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

type githubRepo struct {
	FullName string `json:"full_name"`
}

type githubRun struct {
	cireport.Run
	Repository     githubRepo `json:"repository"`
	HeadRepository githubRepo `json:"head_repository"`
}

// Latest verifies the newest push on the configured workflow and branch. Never
// filter by success: an older green run cannot replace an unfinished or failed one.
func Latest(ctx context.Context, api cireport.API, p WorkflowTrust) (VerifiedRun, error) {
	if len(p.Checks) == 0 {
		return VerifiedRun{}, errors.New("no trusted CI checks configured")
	}
	repo := "repos/" + p.Repository
	query := url.Values{"branch": {p.Branch}, "event": {"push"}, "per_page": {"1"}}
	endpoint := repo + "/actions/workflows/" + url.PathEscape(path.Base(p.Workflow)) + "/runs?" + query.Encode()
	var payload struct {
		Runs []githubRun `json:"workflow_runs"`
	}
	if err := githubRead(ctx, api, endpoint, "workflow run", &payload); err != nil {
		return VerifiedRun{}, err
	}
	if len(payload.Runs) != 1 {
		return VerifiedRun{}, errors.New("expected one latest CI workflow run")
	}
	r := payload.Runs[0]
	switch {
	case r.Repository.FullName != p.Repository || r.HeadRepository.FullName != p.Repository:
		return VerifiedRun{}, errors.New("CI repository or head repository is not trusted")
	case r.Path != p.Workflow:
		return VerifiedRun{}, errors.New("CI workflow path is not trusted")
	case r.HeadBranch != p.Branch || r.Event != "push":
		return VerifiedRun{}, errors.New("CI run is not a push to the trusted branch")
	case r.ID <= 0 || r.RunAttempt <= 0 || !githubObjectID.MatchString(r.HeadSHA):
		return VerifiedRun{}, errors.New("invalid CI run identity, attempt or head SHA")
	case r.Status != "completed":
		return VerifiedRun{}, errors.New("latest CI run has not completed")
	case r.Conclusion != "success":
		return VerifiedRun{}, errors.New("latest CI run did not succeed")
	}

	var commit struct {
		SHA  string `json:"sha"`
		Tree struct {
			SHA string `json:"sha"`
		} `json:"tree"`
	}
	if err := githubRead(ctx, api, repo+"/git/commits/"+r.HeadSHA, "commit", &commit); err != nil {
		return VerifiedRun{}, err
	}
	if commit.SHA != r.HeadSHA || !githubObjectID.MatchString(commit.Tree.SHA) {
		return VerifiedRun{}, errors.New("CI commit does not match the run or lacks a valid tree SHA")
	}
	run := VerifiedRun{ID: r.ID, Attempt: int64(r.RunAttempt), SHA: r.HeadSHA, Tree: commit.Tree.SHA}
	if err := verifyGitHubJobs(ctx, api, p, run); err != nil {
		return VerifiedRun{}, err
	}
	return run, nil
}

// GitHub errors may contain credentials, request URLs, or untrusted response text.
func githubRead(ctx context.Context, api cireport.API, endpoint, resource string, dest any) error {
	body, err := api.Get(ctx, endpoint)
	if err != nil {
		return fmt.Errorf("could not retrieve CI %s from GitHub", resource)
	}
	if json.Unmarshal(body, dest) != nil {
		return fmt.Errorf("invalid GitHub CI %s response", resource)
	}
	return nil
}
