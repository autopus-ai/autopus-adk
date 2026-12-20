package projctx

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/secretscan"
)

// CITransition is an observation, not proof that a particular edit fixed
// the failure. The run and commit IDs allow independent inspection.
type CITransition struct {
	Key     string    `json:"attempt"`
	Cause   string    `json:"cause"`
	State   string    `json:"state"`
	Failed  string    `json:"failed"`
	Passed  string    `json:"passed,omitempty"`
	PassRun int64     `json:"pass_run,omitempty"`
	At      time.Time `json:"at"`
}

func failedLog(ctx context.Context, gh GH, run ghRun, attempt int) (string, error) {
	args := []string{"run", "view", strconv.FormatInt(run.ID, 10)}
	if attempt > 0 {
		args = append(args, "--attempt", strconv.Itoa(attempt))
	}
	c, cancel := context.WithTimeout(ctx, ciLogTimeout)
	defer cancel()
	data, err := gh(c, append(args, "--log-failed")...)
	if len(data) > ciLogBytes {
		var dst FailureLog
		_, _ = dst.Write(data)
		data = dst.Bytes()
	}
	return string(data), err
}

// CITransitions follows only commits in this PR. Ignore successes from a
// different workflow, an earlier revision or another branch with the same name.
func CITransitions(ctx context.Context, gh GH, branch string, commits []string) ([]CITransition, error) {
	scoped := func(c context.Context, a ...string) ([]byte, error) {
		return gh(c, append(a, "--branch", branch)...)
	}
	runs, err := listRuns(ctx, scoped, DefaultCIRuns)
	if err != nil {
		return nil, err
	}
	runs = slices.DeleteFunc(runs, func(r ghRun) bool {
		return r.HeadBranch != branch || !slices.Contains(commits, r.HeadSha) || r.ID <= 0 || r.WorkflowName == ""
	})
	var out []CITransition
	remaining := maxFailedLogs
	for i, r := range runs {
		if r.Conclusion != "success" && r.Conclusion != "failure" && r.Conclusion != "cancelled" {
			continue
		}
		last := max(1, r.Attempt)
		for a := last; a > 0; a-- {
			if a == last && r.Conclusion == "success" {
				continue
			}
			// A superseding push cancels unfinished jobs even after another job failed.
			if a == last && r.Conclusion == "cancelled" {
				data, err := gh(ctx, "run", "view", strconv.FormatInt(r.ID, 10), "--attempt", strconv.Itoa(a), "--json", "jobs")
				if err != nil {
					return out, err
				}
				var run struct{ Jobs []struct{ Conclusion string } }
				if err := json.Unmarshal(data, &run); err != nil {
					return out, err
				}
				if !slices.ContainsFunc(run.Jobs, func(j struct{ Conclusion string }) bool {
					return j.Conclusion == "failure" || j.Conclusion == "timed_out"
				}) {
					continue
				}
			}
			if remaining == 0 {
				return out, fmt.Errorf("CI history exceeds %d failed attempts", maxFailedLogs)
			}
			remaining--
			row := CITransition{Failed: r.HeadSha, Key: fmt.Sprintf("%d/%d", r.ID, a), State: "open"}
			row.At, _ = time.Parse(time.RFC3339, r.CreatedAt)
			for _, pass := range runs[i:] {
				if !pass.sameWorkflow(r) || pass.Conclusion != "success" || slices.Index(commits, pass.HeadSha) < slices.Index(commits, r.HeadSha) {
					continue
				}
				if pass.ID != r.ID && r.WorkflowID == 0 {
					continue
				}
				row.Passed, row.PassRun = pass.HeadSha, pass.ID
				row.State = "recovered"
				if pass.HeadSha == r.HeadSha {
					row.State = "rerun"
				}
				break
			}
			log, err := failedLog(ctx, gh, r, a)
			if err != nil {
				return out, fmt.Errorf("CI %s: %w", row.Key, err)
			}
			sigs := logSignatures(log)
			if tests := failedGoTests(log); len(tests) > 0 {
				sigs = nil
				for _, test := range tests {
					sigs = append(sigs, signature{"test", test.id()})
				}
			}
			if len(sigs) == 0 {
				sigs = []signature{{kind: "run", name: row.Key}}
			}
			for _, s := range sigs[:min(len(sigs), 50)] {
				// Untrusted CI output is never stored or executed. Keep an opaque
				// signature for errors and a bounded identifier for named tests.
				row.Cause = fmt.Sprintf("%s:%x", s.kind, sha256.Sum256([]byte(r.WorkflowName+"\x00"+s.name)))
				if clean, _ := secretscan.Redact(s.name); s.kind == "test" && clean == s.name && len(s.name) <= 114 && !strings.ContainsAny(s.name, " \r\n\t\x1b") {
					row.Cause = "test:" + s.name
				}
				out = append(out, row)
			}
		}
	}
	return out, nil
}
