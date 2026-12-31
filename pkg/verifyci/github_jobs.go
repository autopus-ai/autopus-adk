package verifyci

import (
	"context"
	"errors"
	"fmt"

	"github.com/insajin/autopus-adk/pkg/cireport"
)

type githubJobPage struct {
	Total int `json:"total_count"`
	Jobs  []struct {
		cireport.Job
		HeadSHA string `json:"head_sha"`
	} `json:"jobs"`
}

// Consume the entire attempt even after all required checks have been seen.
// Another page may contain a second job claiming the same check name.
func verifyGitHubJobs(ctx context.Context, api cireport.API, p WorkflowTrust, run VerifiedRun) error {
	const pageSize = 100
	base := fmt.Sprintf("repos/%s/actions/runs/%d/attempts/%d/jobs", p.Repository, run.ID, run.Attempt)
	seen := make(map[int64]bool)
	checks := make(map[string]bool, len(p.Checks))
	for _, name := range p.Checks {
		checks[name] = false
	}
	total := 0
	for page := 1; ; page++ {
		var body githubJobPage
		endpoint := fmt.Sprintf("%s?per_page=%d&page=%d", base, pageSize, page)
		if err := githubRead(ctx, api, endpoint, "jobs", &body); err != nil {
			return err
		}
		if page == 1 {
			total = body.Total
		}
		if total <= 0 || body.Total != total || len(body.Jobs) != min(pageSize, total-len(seen)) {
			return errors.New("incomplete or inconsistent CI job list")
		}
		for _, job := range body.Jobs {
			if job.ID <= 0 || seen[job.ID] || job.RunID != run.ID || int64(job.RunAttempt) != run.Attempt || job.HeadSHA != run.SHA {
				return errors.New("duplicate CI job or job identity does not match the run attempt")
			}
			seen[job.ID] = true
			passed, required := checks[job.Name]
			if !required {
				continue
			}
			if passed {
				return fmt.Errorf("duplicate trusted CI check %q", job.Name)
			}
			if job.Status != "completed" || job.Conclusion != "success" {
				return fmt.Errorf("trusted CI check %q did not complete successfully", job.Name)
			}
			checks[job.Name] = true
		}
		if len(seen) == total {
			break
		}
	}
	for _, name := range p.Checks {
		if !checks[name] {
			return fmt.Errorf("missing trusted CI check %q", name)
		}
	}
	return nil
}
