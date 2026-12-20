package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/cireport"
	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/harneval/intake"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

const feedbackDir = "autopus/feedback"

type feedbackRun struct {
	Eval      []intake.Row           `json:"eval,omitempty"`
	Head      string                 `json:"head"`
	PR        int                    `json:"pr,omitempty"`
	Updated   time.Time              `json:"updated"`
	State     string                 `json:"state"`
	Failure   string                 `json:"failure,omitempty"`
	Collected bool                   `json:"collected"`
	Checklist bool                   `json:"checklist"`
	Findings  []projctx.CITransition `json:"ci,omitempty"`
}

func (r *feedbackRun) save(git, state string, cause error) error {
	r.Updated = harnessNow().UTC()
	r.State, r.Failure = state, ""
	if cause != nil {
		r.Failure = state + " failed; retry with auto harness feedback --resume"
		r.State = "failed"
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err = harnessfb.WritePrivateFile(git, feedbackDir+"/"+r.Head+".json", data); err != nil {
		return err
	}
	return cause
}

func loadFeedback(git, head string) (feedbackRun, error) {
	r := feedbackRun{Head: head, State: "not-run"}
	b, err := harnessfb.ReadFile(git, feedbackDir+"/"+head+".json")
	if errors.Is(err, os.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	if json.Unmarshal(b, &r) != nil || r.Head != head {
		return r, errors.New("invalid feedback receipt")
	}
	return r, nil
}

// Only the local reviewer gate submits work. The worker checks GitHub and
// the exact commit again before using any evidence or calling providers.
func postCIFeedback(ctx context.Context, dir, head string) {
	if strings.EqualFold(os.Getenv(harnessFeedbackEnv), "off") {
		return
	}
	remote, err := reviewGit(ctx, dir, "remote", "get-url", "origin")
	if err != nil {
		return
	}
	if _, err = cireport.ParseGitHubRemote(remote); err != nil {
		return
	}
	if current, err := reviewGit(ctx, dir, "rev-parse", "HEAD"); err != nil || current != head {
		return
	}
	if err := launchFeedback(dir, head); err != nil {
		_ = harnessfb.AppendLog(harnessfb.ProjectRoot(ctx, dir), harnessNow(), "feedback dispatch failed; auto harness feedback --resume")
	}
}

var launchFeedback = func(dir, head string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	child := exec.Command(exe, "harness", "feedback", "--resume", "--watch-head", head)
	child.Dir = dir
	child.SysProcAttr = detachedProcAttr()
	if err := child.Start(); err != nil {
		return err
	}
	return child.Process.Release()
}

type feedbackPR struct {
	Number                  int
	HeadRefOid, HeadRefName string
	Commits                 []struct{ Oid string }
	StatusCheckRollup       []struct{ Status, Conclusion, State string }
}

func readFeedbackPR(ctx context.Context, head string) (feedbackPR, bool, error) {
	var p feedbackPR
	check, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	data, err := contextGH(check, "pr", "view", "--json", "headRefOid,headRefName,number,commits,statusCheckRollup")
	if err != nil {
		return p, false, errors.New("cannot read GitHub PR checks")
	}
	if json.Unmarshal(data, &p) != nil || p.Number < 1 || p.HeadRefName == "" || p.HeadRefOid != head {
		return p, false, errors.New("PR head mismatch or incomplete response")
	}
	return p, p.green(head), nil
}

func (r *feedbackRun) collect(ctx context.Context, git string, p feedbackPR, green bool) error {
	if r.PR != 0 && r.PR != p.Number {
		return r.save(git, "identity", errors.New("PR changed"))
	}
	r.PR = p.Number
	var commits []string
	for _, c := range p.Commits {
		commits = append(commits, c.Oid)
	}
	if len(commits) == 0 || commits[len(commits)-1] != r.Head {
		return r.save(git, "history", errors.New("PR commit list is incomplete"))
	}
	rows, err := projctx.CITransitions(ctx, contextGH, p.HeadRefName, commits)
	if err != nil {
		return r.save(git, "collect", err)
	}
	r.Findings = rows
	r.Collected = green
	if !green {
		return r.save(git, "waiting", nil)
	}
	return r.save(git, "collected", nil)
}

func resumeFeedback(cmd *cobra.Command, dir, git, head string, watch, refresh bool) error {
	ctx, cancel := context.WithTimeout(cmd.Context(), time.Hour)
	defer cancel()
	l, err := filelock.Acquire(ctx, filepath.Join(git, "autopus-feedback-"+head+".lock"), 0)
	if err != nil {
		return err
	}
	defer func() { _ = l.Unlock() }()
	r, err := loadFeedback(git, head)
	if err != nil {
		return err
	}
	if refresh {
		r.Collected = false
		r.Checklist = false
		r.Eval = nil
	} else if r.State == "complete" {
		return nil
	}
	for {
		current, err := reviewGit(ctx, dir, "rev-parse", "HEAD")
		if err != nil || current != head {
			return r.save(git, "stale", errors.New("checkout moved"))
		}
		result, err := reviewCheck(cmd, dir, head, "")
		if err != nil || !result.OK {
			return r.save(git, "review", errors.New("a passing local review is required"))
		}
		p, green, err := readFeedbackPR(ctx, head)
		if err == nil {
			if green && !r.Collected || !green && p.failed() && r.PR == 0 {
				if err = r.collect(ctx, git, p, green); err != nil {
					return err
				}
			}
			if green {
				if p.Number != r.PR {
					return r.save(git, "identity", errors.New("PR changed"))
				}
				break
			}
		} else if !watch {
			return r.save(git, "checks", err)
		}
		if err = r.save(git, "waiting", nil); err != nil {
			return err
		}
		if !watch {
			return fmt.Errorf("CI is not green on %s", shortSHA(head))
		}
		select {
		case <-ctx.Done():
			return r.save(git, "checks", ctx.Err())
		case <-time.After(time.Minute):
		}
	}
	current, err := reviewGit(ctx, dir, "rev-parse", "HEAD")
	if err != nil || current != head {
		return r.save(git, "stale", errors.New("checkout moved during collection"))
	}
	latest, ok, err := readFeedbackPR(ctx, head)
	if err != nil || !ok || latest.Number != r.PR {
		return r.save(git, "checks", errors.New("PR checks changed during collection"))
	}
	return r.finish(ctx, dir, git, watch, latest)
}

func (p feedbackPR) failed() bool {
	for _, c := range p.StatusCheckRollup {
		if c.State == "FAILURE" || c.State == "ERROR" || c.Conclusion == "FAILURE" || c.Conclusion == "TIMED_OUT" {
			return true
		}
	}
	return false
}
