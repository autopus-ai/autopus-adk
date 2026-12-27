package cireport

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// JobEvidence binds optional observations from the project's own execution
// records to a specific GitHub job attempt. Labels and names cannot tell us
// which tests a dynamic selector ran. No workflow code or logs are executed.
type JobEvidence struct {
	PackageSeconds   map[string]*float64 `json:"package_seconds,omitempty"`
	TestSeconds      map[string]*float64 `json:"test_seconds,omitempty"`
	CacheTrials      []CacheTrial        `json:"cache_trials,omitempty"`
	JobID            int64               `json:"job_id"`
	Role             string              `json:"role,omitempty"`
	Scope            string              `json:"scope,omitempty"`
	Environment      string              `json:"environment,omitempty"`
	StepNumber       *int                `json:"step_number,omitempty"`
	ResourceWaitSec  *float64            `json:"resource_wait_sec"`
	RetryPassedTests []string            `json:"retry_passed_tests"`
}

// ReadEvidence accepts a JSON array, rejecting ambiguous or inconsistent
// records. Other windows may share the file; only sampled IDs are reported.
func (ds *Dataset) ReadEvidence(r io.Reader) error {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var rows []JobEvidence
	if err := dec.Decode(&rows); err != nil {
		return fmt.Errorf("job evidence: %w", err)
	}
	if rows == nil || dec.Decode(new(any)) != io.EOF {
		return fmt.Errorf("expected one job evidence array")
	}
	evidence := make(map[int64]JobEvidence, len(rows))
	for _, row := range rows {
		id := row.JobID
		if _, exists := evidence[id]; exists || id <= 0 {
			return fmt.Errorf("duplicate or invalid job_id %d", id)
		}
		switch row.Role {
		case "verification":
			if strings.TrimSpace(row.Scope) == "" || strings.TrimSpace(row.Environment) == "" {
				return fmt.Errorf("job %d: verification needs scope and environment", id)
			}
		case "reuse", "push-only", "":
			if row.Scope != "" || row.Environment != "" || row.StepNumber != nil {
				return fmt.Errorf("job %d: only verification uses scope, environment or step_number", id)
			}
		default:
			return fmt.Errorf("job %d: unknown role %q", id, row.Role)
		}
		if (row.StepNumber != nil && *row.StepNumber <= 0) || (row.ResourceWaitSec != nil && *row.ResourceWaitSec < 0) {
			return fmt.Errorf("job %d: invalid step or wait", id)
		}
		for _, test := range row.RetryPassedTests {
			if strings.TrimSpace(test) == "" {
				return fmt.Errorf("job %d: missing test identity", id)
			}
		}
		if err := row.validateTimings(); err != nil {
			return fmt.Errorf("job %d: %w", id, err)
		}
		evidence[id] = row
	}
	for _, jobs := range ds.Jobs {
		for _, j := range jobs {
			row, ok := evidence[j.ID]
			if !ok {
				continue
			}
			if row.ResourceWaitSec != nil && *row.ResourceWaitSec > j.RunSeconds() {
				return fmt.Errorf("job %d: wait exceeds duration", j.ID)
			}
			if j.Conclusion == "skipped" && (row.ResourceWaitSec != nil || len(row.RetryPassedTests)+len(row.PackageSeconds)+len(row.TestSeconds)+len(row.CacheTrials) > 0) {
				return fmt.Errorf("job %d: skipped job has runtime observations", j.ID)
			}
		}
	}
	ds.evidence = evidence
	return nil
}

// RunTiming keeps elapsed and aggregate job seconds separate. A rerun's
// original creation time does not measure its queue delay.
type RunTiming struct {
	FailedJobs []string `json:"failed_jobs,omitempty"`
	HeadSHA    string   `json:"head_sha"`
	WorkflowID int64    `json:"workflow_id"`
	Conclusion string   `json:"conclusion"`
	RunID      int64    `json:"run_id"`
	Attempt    int      `json:"run_attempt"`
	Event      string   `json:"event"`
	QueueSec   *float64 `json:"queue_sec"`
	ElapsedSec *float64 `json:"elapsed_sec"`
	JobSec     *float64 `json:"job_sec"`
}

func runTiming(run Run, jobs []Job, incomplete bool) RunTiming {
	row := RunTiming{RunID: run.ID, Attempt: run.RunAttempt, Event: run.Event,
		HeadSHA: run.HeadSHA, WorkflowID: run.WorkflowID, Conclusion: run.Conclusion}
	if !run.RunStartedAt.IsZero() {
		if run.RunAttempt == 1 && !run.CreatedAt.IsZero() && !run.RunStartedAt.Before(run.CreatedAt) {
			sec := run.RunStartedAt.Sub(run.CreatedAt).Seconds()
			row.QueueSec = &sec
		}
		if sec, ok := endToEnd(run, jobs); ok && !incomplete {
			row.ElapsedSec = &sec
		}
	}
	if !incomplete {
		for _, j := range jobs {
			if j.RunAttempt == run.RunAttempt && (j.Conclusion == "failure" || j.Conclusion == "timed_out") && j.Name != "" {
				row.FailedJobs = append(row.FailedJobs, j.Name)
			}
		}
	}
	if len(jobs) == 0 || incomplete {
		return row
	}
	var total float64
	found := false
	for _, j := range jobs {
		if j.RunAttempt != run.RunAttempt {
			continue
		}
		found = true
		if j.Conclusion == "skipped" {
			continue
		}
		if j.StartedAt.IsZero() || j.CompletedAt.Before(j.StartedAt) {
			return row
		}
		total += j.RunSeconds()
	}
	if found {
		row.JobSec = &total
	}
	return row
}
