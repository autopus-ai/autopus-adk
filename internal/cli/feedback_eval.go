package cli

import (
	"context"
	"errors"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/harneval/intake"
	"github.com/insajin/autopus-adk/pkg/learn"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

// intakeFeedback runs under the feedback candidate lock. The quarantine
// itself is the durable deduplication record, including after a crash
// between publishing candidates and saving the feedback receipt.
func (r *feedbackRun) intakeFeedback(ctx context.Context, dir string, pr feedbackPR, lessons []learn.LearningEntry) error {
	r.Eval = nil
	if !r.Collected || r.PR < 1 || r.PR != pr.Number || !pr.green(r.Head) ||
		len(pr.Commits) == 0 || pr.Commits[len(pr.Commits)-1].Oid != r.Head {
		return errors.New("eval intake requires successful checks on the collected PR head")
	}
	commits := make(map[string]int, len(pr.Commits))
	for i, c := range pr.Commits {
		if !validCommit(c.Oid) || commits[c.Oid] != 0 {
			return errors.New("invalid PR history for eval intake")
		}
		commits[c.Oid] = i + 1
	}
	req := intake.Request{Root: dir, Redactor: intakeRedactor}
	conflicts := map[string]bool{}
	for _, conflict := range learn.IDConflicts(lessons) {
		conflicts[conflict.ID] = true
	}
	ci := confirmedRecoveries(r.Findings, commits)
	linked := map[int]bool{}
	for _, l := range lessons {
		e := l.Escape
		if e == nil || l.Type != learn.EntryTypeEscape || commits[e.Commit] == 0 || !learn.IsValidEntryID(l.ID) {
			continue
		}
		reason := incompleteIncident(l)
		if conflicts[l.ID] {
			reason = "ambiguous_learning_id"
		}
		if e.Source == "ci" {
			matched := false
			for i, row := range ci {
				if row.Cause == e.Cause && (row.Failed == e.Commit || row.Passed == e.Commit) {
					matched, linked[i] = true, true
				}
			}
			if !matched {
				reason = "unconfirmed_ci_recovery"
			}
		}
		if reason != "" {
			r.Eval = append(r.Eval, intake.Row{LearningID: l.ID, Result: "deferred", Reason: reason})
			continue
		}
		req.Entries = append(req.Entries, toIntakeEntry(l))
		req.LearningIDs = append(req.LearningIDs, l.ID)
	}
	for i, row := range ci {
		if !linked[i] {
			r.Eval = append(r.Eval, intake.Row{Result: "deferred", Match: row.Key, Reason: "missing_ci_lesson"})
		}
	}
	if len(req.Entries) == 0 {
		return nil
	}
	// Restrict the normal review gate to HEAD itself. A small follow-up
	// commit can be mergeable under an ancestor's review, but that review
	// did not verify this exact revision for automatic intake.
	cmd := &cobra.Command{}
	cmd.SetContext(ctx)
	check, err := reviewCheck(cmd, dir, r.Head, r.Head)
	if err != nil || !check.OK || check.ReviewedCommit != r.Head {
		return errors.New("eval intake requires a passing review of the exact PR head")
	}
	if current, err := reviewGit(ctx, dir, "rev-parse", "HEAD"); err != nil || current != r.Head {
		return errors.New("checkout moved before eval intake")
	}
	result, err := intake.Run(req)
	if err != nil {
		return err
	}
	r.Eval = append(r.Eval, result.Rows...)
	if result.ExitCode() != 0 {
		return intakeRowsSkipped{}
	}
	return nil
}

func incompleteIncident(l learn.LearningEntry) string {
	e := l.Escape
	if !learn.ValidCause(e.Cause) || (e.Source != "user" && e.Source != "review" && e.Source != "ci") ||
		strings.TrimSpace(l.Pattern) == "" || strings.TrimSpace(l.Resolution) == "" ||
		strings.TrimSpace(e.MissedBy) == "" || len(e.WhenPaths)+len(e.WhenKeywords) == 0 {
		return "missing_correction"
	}
	expected, actual := strings.TrimSpace(l.Expected), strings.TrimSpace(l.Actual)
	if expected == "" || actual == "" {
		return intake.ReasonMissingExpectedActual
	}
	if expected == actual {
		return "no_observed_difference"
	}
	return ""
}

// CI proves an observed transition, never the user's intended behavior.
// A same-commit rerun or an open failure is not evidence of a correction.
func confirmedRecoveries(rows []projctx.CITransition, commits map[string]int) []projctx.CITransition {
	var confirmed []projctx.CITransition
	for _, row := range rows {
		if row.State == "recovered" && row.PassRun > 0 && row.Key != "" && learn.ValidCause(row.Cause) &&
			commits[row.Failed] > 0 && commits[row.Passed] > commits[row.Failed] {
			confirmed = append(confirmed, row)
		}
	}
	return confirmed
}
