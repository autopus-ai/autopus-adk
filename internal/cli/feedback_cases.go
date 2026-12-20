package cli

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/learn"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

type feedbackCase struct {
	Source     string   `json:"source"`
	ID         string   `json:"id"`
	State      string   `json:"state"`
	Summary    string   `json:"summary"`
	Resolution string   `json:"resolution,omitempty"`
	Files      []string `json:"files,omitempty"`
}

type feedbackReport struct {
	Run                 feedbackRun               `json:"run"`
	Verification        string                    `json:"last_verification,omitempty"`
	VerifiedTree        string                    `json:"verified_tree,omitempty"`
	Cases               map[string][]feedbackCase `json:"cases"`
	ChangedVerification string                    `json:"changed_verification,omitempty"`
	FailedStep          string                    `json:"failed_step,omitempty"`
	Candidates          map[string]string         `json:"candidates"`
}

func newFeedbackCmd(view string) *cobra.Command {
	var jsonMode, resume, refresh bool
	var watch string
	c := &cobra.Command{Use: "feedback", Short: "Trace review, user and CI cases by cause, with verified fixes and candidates", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		dir, err := checklistRoot()
		if err != nil {
			return err
		}
		git, err := harnessfb.GitDir(dir)
		if err != nil {
			return err
		}
		head, err := reviewGit(cmd.Context(), dir, "rev-parse", "--verify", "HEAD")
		if err != nil && (resume || refresh) {
			return err
		}
		if watch != "" && watch != head {
			return fmt.Errorf("checkout moved")
		}
		if resume || refresh {
			if err = resumeFeedback(cmd, dir, git, head, watch != "", refresh); err != nil {
				return err
			}
		}
		report, err := feedbackCases(cmd.Context(), dir, git, head, view)
		if err != nil {
			return err
		}
		if jsonMode {
			return printJSON(cmd.OutOrStdout(), report)
		}
		report.print(cmd)
		return nil
	}}
	c.Flags().BoolVar(&jsonMode, "json", false, "Print JSON")
	if view == "harness" {
		c.Flags().BoolVar(&resume, "resume", false, "Recheck the current reviewed PR and resume unfinished work")
		c.Flags().BoolVar(&refresh, "refresh", false, "Re-read CI for the same reviewed commit after a new run")
		c.MarkFlagsMutuallyExclusive("refresh", "resume")
		c.Flags().StringVar(&watch, "watch-head", "", "Wait for this exact PR commit")
		_ = c.Flags().MarkHidden("watch-head")
	}
	return c
}

// Keep all views on the same evidence. Unresolved CI failures are visible
// to debt; only confirmed corrections and later passes are shown by learn.
func feedbackCases(ctx context.Context, dir, git, head, view string) (feedbackReport, error) {
	r := feedbackReport{Cases: map[string][]feedbackCase{}, Candidates: map[string]string{}}
	add := func(key string, c feedbackCase) {
		resolved := c.State == "recovered" || c.State == "fixed"
		if view == "learn" && !resolved || view == "debt" && resolved {
			return
		}
		r.Cases[key] = append(r.Cases[key], c)
	}
	var err error
	r.Run, err = loadFeedback(git, head)
	if err != nil {
		return r, err
	}
	if view != "harness" {
		r.Run.Findings = nil
	}
	if previous, e := changedCacheForRoots([]string{dir}).previous(); e == nil {
		r.ChangedVerification = "stale"
		if report, _, e := (impactOptions{dir: dir}).collect(ctx); e == nil {
			if current, e := changedIdentity(ctx, report); e == nil && current.Plan == previous.Plan && current.Source == previous.Source {
				switch {
				case previous.Result == "fail":
					r.ChangedVerification, r.FailedStep = "fail", previous.FailureStep
				case !previous.PassedAt.IsZero():
					r.ChangedVerification = "pass"
				default:
					r.ChangedVerification = "incomplete"
				}
			}
		}
	}
	if last, ok := readLastRun(dir); ok {
		r.Verification = last.Kind
		r.VerifiedTree = last.ContentTree
	}
	history, err := feedbackHistory(git)
	if err != nil {
		return r, err
	}
	changes := map[[2]string][]string{}
	for _, row := range history {
		c := feedbackCase{Source: "ci", ID: row.Key, State: row.State, Summary: "failed at " + row.Failed}
		if row.Passed != "" {
			c.Resolution = fmt.Sprintf("passed at %s (run %d)", row.Passed, row.PassRun)
			if row.State == "recovered" {
				pair := [2]string{row.Failed, row.Passed}
				if _, ok := changes[pair]; !ok {
					changes[pair] = changedInFix(ctx, dir, row.Failed, row.Passed)
				}
				c.Files = changes[pair]
			}
		}
		add(row.Cause, c)
	}
	lessons, err := feedbackLessons(dir)
	if err != nil {
		return r, err
	}
	for _, l := range lessons {
		if l.Escape == nil {
			continue
		}
		key, src := l.Escape.Cause, l.Escape.Source
		if key == "" {
			key = "lesson:" + l.ID
			src = "checklist"
		}
		state := "open"
		if l.Resolution != "" {
			state = "fixed"
		}
		add(key, feedbackCase{Source: src, ID: l.ID, Summary: l.Pattern, Resolution: l.Resolution, State: state, Files: l.Files})
	}
	root := harnessfb.ProjectRoot(ctx, dir)
	sessions, err := harnessfb.LoadSessions(root, harnessNow().Add(-harnessWindow))
	if err != nil {
		return r, err
	}
	for _, s := range sessions {
		for _, f := range s.Findings {
			key := f.Cause
			if key == "" {
				key = fmt.Sprintf("review:%s:%d", f.File, f.Line)
			}
			add(key, feedbackCase{Source: "review", ID: s.SessionID, State: "observed", Summary: f.Summary, Files: []string{f.File}})
		}
	}
	checks, err := checklist.LoadCandidates(dir)
	if err != nil {
		return r, err
	}
	for _, c := range checks {
		r.Candidates[c.ID] = string(c.State)
	}
	h, err := harnessfb.LoadCandidates(root)
	for _, c := range h {
		r.Candidates[c.ID] = string(c.State)
	}
	return r, err
}

func feedbackLessons(dir string) ([]learn.LearningEntry, error) {
	data, err := harnessfb.ReadFile(dir, ".autopus/learnings/pipeline.jsonl")
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	entries, _, err := learn.ScanStore(strings.NewReader(string(data)))
	var out []learn.LearningEntry
	for _, e := range entries {
		out = append(out, e.Entry)
	}
	return out, err
}

// A later observation of the same failed attempt replaces the earlier
// pending copy. Jobs are private to this Git repository, across worktrees.
func feedbackHistory(git string) ([]projctx.CITransition, error) {
	names, err := checklist.ListFiles(git, feedbackDir, ".json")
	if err != nil {
		return nil, err
	}
	seen := map[string]projctx.CITransition{}
	for _, name := range names {
		head := strings.TrimSuffix(name, ".json")
		if !validCommit(head) {
			continue
		}
		r, err := loadFeedback(git, head)
		if err != nil {
			return nil, err
		}
		for _, f := range r.Findings {
			key := f.Key + " " + f.Cause
			if old, ok := seen[key]; !ok || old.State == "open" {
				seen[key] = f
			}
		}
	}
	out := make([]projctx.CITransition, 0, len(seen))
	for _, row := range seen {
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key+" "+out[i].Cause < out[j].Key+" "+out[j].Cause })
	return out, nil
}

func validCommit(s string) bool {
	return (len(s) == 40 || len(s) == 64) && strings.Trim(s, "0123456789abcdef") == ""
}

func changedInFix(ctx context.Context, dir, from, to string) []string {
	if !validCommit(from) || !validCommit(to) {
		return nil
	}
	raw, err := reviewGit(ctx, dir, "diff", "--name-only", "-z", from, to, "--")
	if err != nil || raw == "" {
		return nil
	}
	paths := strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00")
	return paths[:min(len(paths), 40)]
}

func (r feedbackReport) print(cmd *cobra.Command) {
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "Feedback %s %s · last verification %s %s\n", r.Run.Head, r.Run.State, r.Verification, r.VerifiedTree)
	if r.ChangedVerification != "" {
		fmt.Fprintf(w, "verify --changed %s %s\n", r.ChangedVerification, intakePrintable(r.FailedStep))
	}
	if r.Run.Failure != "" {
		fmt.Fprintln(w, r.Run.Failure)
	}
	for _, e := range r.Run.Eval {
		fmt.Fprintf(w, "Eval %s %s %s %s %s\n", intakePrintable(e.LearningID), intakePrintable(e.Result), intakePrintable(e.CandidateID), intakePrintable(e.Match), intakePrintable(e.Reason))
	}
	for _, key := range orderedFeedbackKeys(r.Cases) {
		for _, c := range r.Cases[key] {
			fmt.Fprintf(w, "%s [%s %s] %s %s %s %q\n", intakePrintable(key), c.Source, c.State, c.ID, intakePrintable(c.Summary), intakePrintable(c.Resolution), c.Files)
		}
	}
	for _, id := range orderedFeedbackKeys(r.Candidates) {
		fmt.Fprintf(w, "%s %s\n", id, r.Candidates[id])
	}
}

func orderedFeedbackKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
