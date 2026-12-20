package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/learn"
)

func (r *feedbackRun) finish(ctx context.Context, dir, git string, watch bool, pr feedbackPR) error {
	// Serialize candidate allocation across concurrent PRs in linked worktrees.
	lock, err := filelock.Acquire(ctx, filepath.Join(git, "autopus-feedback-candidates.lock"), 0)
	if err != nil {
		return r.save(git, "candidates", err)
	}
	defer func() { _ = lock.Unlock() }()
	root := harnessfb.ProjectRoot(ctx, dir)
	entries, err := feedbackLessons(dir)
	if err != nil {
		return r.save(git, "lessons", err)
	}
	if err = r.intakeFeedback(ctx, dir, pr, entries); err != nil {
		return r.save(git, "eval-intake", err)
	}
	if !r.Checklist {
		if err = r.recordReruns(git); err != nil {
			return r.save(git, "reruns", err)
		}
		if len(entries) > 0 {
			if _, _, err = checklist.Propose(dir, entries, harnessNow()); err != nil {
				return r.save(git, "checklist", err)
			}
		}
		r.Checklist = true
		if err = r.save(git, "proposing", nil); err != nil {
			return err
		}
	}
	old, set := os.LookupEnv(harnessFeedbackEnv)
	_ = os.Setenv(harnessFeedbackEnv, "off")
	defer func() {
		if set {
			_ = os.Setenv(harnessFeedbackEnv, old)
		} else {
			_ = os.Unsetenv(harnessFeedbackEnv)
		}
	}()
	patterns, err := feedbackPatterns(root, git, entries)
	if err != nil {
		return r.save(git, "patterns", err)
	}
	candidates, err := harnessfb.LoadCandidates(root)
	if err != nil {
		return r.save(git, "candidates", err)
	}
	say := func(msg string) { _ = harnessfb.AppendLog(root, harnessNow(), msg) }
	if err = processPatterns(ctx, root, patterns, candidates, say, watch, true); err != nil {
		return r.save(git, "proposals", err)
	}
	return r.save(git, "complete", nil)
}

func (r *feedbackRun) recordReruns(git string) error {
	var events []fieldmetrics.Event
	for _, row := range r.Findings {
		if row.State == "rerun" && strings.HasPrefix(row.Cause, "test:") {
			events = append(events, fieldmetrics.FlakeEvent(row.At, strings.TrimPrefix(row.Cause, "test:"), row.Failed, fieldmetrics.FlakeCI, row.Key, fmt.Sprintf("CI rerun passed %d", row.PassRun), 0))
		}
	}
	return fieldmetrics.Record(git, events...)
}

func feedbackPatterns(root, git string, entries []learn.LearningEntry) ([]harnessfb.Pattern, error) {
	since := harnessNow().Add(-harnessWindow)
	sessions, err := harnessfb.LoadSessions(root, since)
	if err != nil {
		return nil, err
	}
	rows, err := feedbackHistory(git)
	if err != nil {
		return nil, err
	}
	var evidence []harnessfb.CauseEvidence
	for _, row := range rows {
		if row.State != "recovered" || row.At.Before(since) {
			continue
		}
		evidence = append(evidence, harnessfb.CauseEvidence{Cause: row.Cause, Commit: row.Failed, At: row.At, Summary: fmt.Sprintf("CI %s failed %s and passed on %s", row.Key, row.Cause, row.Passed)})
	}
	for _, l := range entries {
		if l.Escape != nil && l.Resolution != "" && !l.Timestamp.Before(since) && validCommit(l.Escape.Commit) {
			evidence = append(evidence, harnessfb.CauseEvidence{Cause: l.Escape.Cause, Commit: l.Escape.Commit, At: l.Timestamp, Summary: l.Pattern + " / " + l.Resolution})
		}
	}
	return harnessfb.DetectWithEvidence(sessions, evidence), nil
}

// Use the same draft and refutation gates as manual proposals. A resumable
// run also revisits pending refutations without paying for another draft.
func processPatterns(ctx context.Context, root string, patterns []harnessfb.Pattern, cands []harnessfb.Candidate, say func(string), auto, resumable bool) error {
	var pending []harnessfb.Candidate
	if resumable {
		ids := map[string]bool{}
		for _, p := range patterns {
			if p.Repeated {
				ids[p.ID] = true
			}
		}
		for _, c := range cands {
			if c.State == harnessfb.StatePendingRefutation && ids[c.Pattern] {
				pending = append(pending, c)
			}
		}
	}
	missing := harnessfb.Unproposed(patterns, cands)
	if len(missing) == 0 && len(pending) == 0 {
		return nil
	}
	providers, err := harnessProviders()
	if err != nil || len(providers) == 0 {
		if err == nil {
			err = errors.New("no available review provider")
		}
		if auto && !resumable {
			say("review provider unavailable")
			return nil
		}
		return err
	}
	created, errs := harnessfb.Propose(ctx, root, patterns, providers, harnessAsker(root), harnessNow(), harnessfb.Options{Auto: auto})
	failed := 0
	for _, e := range errs {
		say("후보 작성 실패: " + e.Error())
		if !resumable || !errors.Is(e, harnessfb.ErrNoCommonMistake) {
			failed++
		}
	}
	if resumable && len(created)+len(errs) < len(missing) {
		failed++
	}
	for _, c := range created {
		say(fmt.Sprintf("%s 후보 작성 (%s, 세션 %d개)", c.ID, c.Pattern, len(c.Evidence)))
	}
	for _, c := range append(pending, created...) {
		got, e := harnessfb.Refute(ctx, root, c, providers, harnessAsker(root), harnessNow())
		if e != nil || got.State == harnessfb.StatePendingRefutation {
			say(fmt.Sprintf("%s 반증 대기: %v", c.ID, e))
			if resumable {
				failed++
			}
			continue
		}
		say(fmt.Sprintf("%s %s", got.ID, got.State.Label()))
	}
	if failed > 0 && (!auto || resumable) {
		return fmt.Errorf("후보 %d개를 만들지 못했습니다", failed)
	}
	return nil
}
