package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

const (
	qaChangedRunFile   = "changed.json"
	qaChangedRunSchema = "autopus.qa-exec.changed.v1"
)

// Keep narrow evidence out of --resume, intent and Full QA, even if a
// changed run widened to all cases or someone copies the file into place.
func (o qaExecOptions) state() (file, schema string) {
	if o.changed {
		return qaChangedRunFile, qaChangedRunSchema
	}
	return qaRunFile, qaRunSchema
}

func changedQAJobs(ctx context.Context, root string, jobs []qaExecJob) ([]qaExecJob, *verifygate.QASelection) {
	paths := make([][]string, len(jobs))
	for i, job := range jobs {
		if job.loadErr != nil {
			return jobs, &verifygate.QASelection{Reason: "unreadable scenarios", Total: len(jobs), Selected: len(jobs)}
		}
		paths[i] = job.paths
	}
	selection := verifygate.ChangedQA(ctx, root, paths)
	if selection.Include == nil {
		return jobs, &selection
	}
	selected := make([]qaExecJob, 0, selection.Selected)
	for i, job := range jobs {
		if selection.Include[i] {
			selected = append(selected, job)
		}
	}
	return selected, &selection
}

func printQASelection(out io.Writer, s verifygate.QASelection, cases []qaCaseResult) {
	fmt.Fprintf(out, "qa exec --changed: %d/%d selected (%s, high risk=%t, user surface=%t)\n", s.Selected, s.Total, s.Reason, s.HighRisk, s.Surface)
	for _, file := range s.Unverified {
		fmt.Fprintf(out, "unverified: %q\n", file)
	}
	for _, c := range cases {
		fmt.Fprintf(out, "  %q %s: %s\n", c.File, c.ID, c.Status)
	}
}
