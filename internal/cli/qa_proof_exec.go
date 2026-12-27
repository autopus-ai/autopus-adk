package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
)

// verifyQAExecProof requires the entire current inventory, not just a
// successful subset or a matching summary count.
func verifyQAExecProof(ctx context.Context, root string) (string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "unverified", err
	}
	jobs, _, err := qaExecJobs(root)
	if err != nil {
		return "unverified", err
	}
	if len(jobs) == 0 {
		return "not_applicable", nil
	}
	var r qaExecReport
	if err := readQAState(root, qaRunFile, qaRunSchema, &r); err != nil {
		return "unverified", fmt.Errorf("run auto qa exec --all: %w", err)
	}
	scope, err := qaScope(ctx, root)
	if err != nil {
		return "unverified", err
	}
	if scope != r.Scope {
		return "unverified", errors.New("stale exec evidence")
	}
	var incomplete error
	pending := map[string]qaCaseResult{}
	for _, j := range jobs {
		if j.loadErr != nil {
			incomplete = j.loadErr
		}
		pending[j.result.key()] = j.result
	}
	if len(pending) != len(jobs) {
		return "unverified", errors.New("ambiguous exec inventory")
	}
	for _, row := range r.Cases {
		job, ok := pending[row.key()]
		if !ok || job.Spec != row.Spec || job.AC != row.AC || row.Finished.IsZero() {
			return "unverified", fmt.Errorf("unmatched exec evidence for %s", row.ID)
		}
		if row.Status == "failed" {
			return "failed", fmt.Errorf("exec case %s failed", row.ID)
		}
		if row.Status != "passed" || len(row.Fields) != 0 {
			incomplete = fmt.Errorf("exec case %s did not pass", row.ID)
		}
		delete(pending, row.key())
	}
	if incomplete != nil {
		return "unverified", incomplete
	}
	for _, j := range pending {
		return "unverified", fmt.Errorf("missing exec evidence for %s", j.ID)
	}
	if !r.Complete || r.Passed != len(jobs) || r.Broken != 0 || r.Failed != 0 {
		return "unverified", errors.New("incomplete exec run")
	}
	return "passed", nil
}
