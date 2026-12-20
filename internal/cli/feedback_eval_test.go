//go:build !windows

package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/harneval/intake"
	"github.com/insajin/autopus-adk/pkg/learn"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

func TestFeedbackEvalPostCI(t *testing.T) {
	dir := newStopRepo(t, "")
	t.Chdir(dir)
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	head := writeAndCommit(t, dir, "fix.go", "package stopgate\n")
	putReview(t, dir, head, verdictPass)
	args := []string{"checklist", "record", "--source", "user", "--cause", "api:validation",
		"--pattern", "batch accepts invalid input", "--when-path", "api/**", "--missed-by", "unit",
		"--resolution", "shared validator", "--expected", "rejected"}
	_, err := runAuto(t, args...)
	require.Error(t, err)
	secret := "sk-" + "ant-" + strings.Repeat("Qx7", 8)
	out, err := runAuto(t, append(args, "--actual", secret+" accepted", "--repro", "touch should-never-run")...)
	require.NoError(t, err, out)
	lessons, err := feedbackLessons(dir)
	require.NoError(t, err)
	require.Len(t, lessons, 1)
	require.Equal(t, "[REDACTED_SECRET] accepted", lessons[0].Actual)
	require.Nil(t, lessons[0].Evidence, "a reproduction is never an executable checklist check")

	old := contextGH
	t.Cleanup(func() { contextGH = old })
	checks := "PENDING"
	contextGH = func(_ context.Context, args ...string) ([]byte, error) {
		switch args[0] + " " + args[1] {
		case "pr view":
			return []byte(fmt.Sprintf(`{"number":9,"headRefName":"fix","headRefOid":%q,"commits":[{"oid":%q}],"statusCheckRollup":[{"state":%q}]}`, head, head, checks)), nil
		case "run list":
			return []byte("[]"), nil
		}
		return nil, fmt.Errorf("unexpected call %v", args)
	}
	candidates := filepath.Join(dir, intake.IntakeDir)
	run := func(flag string) (string, error) { return runAuto(t, "harness", "feedback", flag, "--json") }
	_, err = run("--resume")
	require.Error(t, err)
	require.NoDirExists(t, candidates)
	checks = "SUCCESS"
	out, err = run("--resume")
	require.NoError(t, err, out)
	var report feedbackReport
	require.NoError(t, json.Unmarshal([]byte(out), &report), out)
	require.Len(t, report.Run.Eval, 1)
	row := report.Run.Eval[0]
	require.Equal(t, "created", row.Result)
	require.Equal(t, lessons[0].ID, row.LearningID)
	candidate := readCandidate(t, dir, row.CandidateID)
	require.Equal(t, "rejected", candidate["expected"])
	require.Equal(t, "[REDACTED_SECRET] accepted", candidate["actual"])
	require.Equal(t, "touch should-never-run", candidate["repro"])
	require.NoFileExists(t, filepath.Join(dir, "should-never-run"))
	require.NoDirExists(t, filepath.Join(dir, intake.SurfaceTaskDir))
	before := projectDigest(t, candidates)
	out, err = run("--refresh")
	require.NoError(t, err, out)
	require.Contains(t, out, "duplicate_candidate")
	require.Equal(t, before, projectDigest(t, candidates))
	_, err = intake.Reject(intake.RejectRequest{Root: dir, CandidateID: row.CandidateID, Reason: "not representative", Redactor: intakeRedactor})
	require.NoError(t, err)
	out, err = run("--refresh")
	require.NoError(t, err, out)
	require.Contains(t, out, "already_rejected")
	require.NoFileExists(t, filepath.Join(candidates, row.CandidateID+".json"))
}

func TestFeedbackEvalEvidenceAndRecovery(t *testing.T) {
	dir := newStopRepo(t, "")
	failed := reviewGitT(t, dir, "rev-parse", "HEAD")
	putReview(t, dir, failed, verdictPass)
	head := writeAndCommit(t, dir, "fix.go", "package stopgate\n")
	var pr feedbackPR
	require.NoError(t, json.Unmarshal([]byte(fmt.Sprintf(`{"number":7,"headRefName":"fix","headRefOid":%q,"commits":[{"oid":%q},{"oid":%q}],"statusCheckRollup":[{"state":"SUCCESS"}]}`, head, failed, head)), &pr))
	r := feedbackRun{Head: head, PR: 7, Collected: true, Findings: []projctx.CITransition{
		{Key: "12/1", Failed: failed, Passed: head, PassRun: 15, State: "recovered", Cause: "test:Owner"},
		{Key: "13/1", Failed: failed, Passed: failed, PassRun: 13, State: "rerun", Cause: "test:Rerun"},
		{Key: "14/1", Failed: failed, Passed: head, PassRun: 16, State: "recovered", Cause: "test:Missing"},
	}}
	lesson := func(id, source, cause, commit string) learn.LearningEntry {
		return learn.LearningEntry{ID: id, Type: learn.EntryTypeEscape, Pattern: cause, Resolution: "shared check",
			Expected: "consistent", Actual: "diverged", Escape: &learn.Escape{
				Source: source, Cause: cause, Commit: commit, MissedBy: "unit", WhenPaths: []string{"pkg/**"},
			}}
	}
	entries := []learn.LearningEntry{
		lesson("L-001", "ci", "test:Owner", failed),
		lesson("L-002", "ci", "test:Rerun", failed),
		lesson("L-003", "review", "parser", head),
		lesson("L-004", "user", "missing", head),
		lesson("L-005", "user", "unrelated", strings.Repeat("a", 40)),
		lesson("L-006", "review", "invalid", head),
	}
	entries[3].Expected = ""
	entries[5].Actual = "bad\x1b"
	run := func() error { return r.intakeFeedback(t.Context(), dir, pr, entries) }
	require.Error(t, run(), "a passing ancestor is insufficient")
	require.NoDirExists(t, filepath.Join(dir, intake.IntakeDir))
	putReview(t, dir, head, verdictPass)
	require.Error(t, run(), "the invalid row is reported even if another row was published")
	status := map[string]string{}
	for _, row := range r.Eval {
		status[row.LearningID] = row.Result
	}
	require.Equal(t, "created", status["L-001"])
	require.Equal(t, "deferred", status["L-002"])
	require.Equal(t, "created", status["L-003"])
	require.Equal(t, "deferred", status["L-004"])
	require.NotContains(t, status, "L-005")
	require.Equal(t, "skipped", status["L-006"])
	require.Equal(t, "deferred", status[""])
	entries[5].Actual = "wrong result"
	require.NoError(t, run())
	for _, row := range r.Eval {
		status[row.LearningID] = row.Result
	}
	require.Equal(t, "duplicate_candidate", status["L-001"])
	require.Equal(t, "created", status["L-006"])

	other := t.TempDir()
	linked := newStopRepo(t, "")
	linkedHead := writeAndCommit(t, linked, "linked.go", "package stopgate\n")
	putReview(t, linked, linkedHead, verdictPass)
	require.NoError(t, os.Symlink(other, filepath.Join(linked, "evals")))
	r.Head, pr.HeadRefOid, pr.Commits[1].Oid = linkedHead, linkedHead, linkedHead
	err := r.intakeFeedback(t.Context(), linked, pr, []learn.LearningEntry{lesson("L-007", "review", "rule", linkedHead)})
	require.ErrorContains(t, err, "path_unsafe")
	require.NoDirExists(t, filepath.Join(other, "harness"))
}
