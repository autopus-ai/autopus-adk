package ciselect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/insajin/autopus-adk/pkg/processprobe"
)

// SuiteRun preserves the actual result and time. Offline imports do not
// manufacture measurement data from the number of selected tests.
type SuiteRun struct {
	Tests      []TestObservation `json:"tests"`
	DurationMS *int64            `json:"duration_ms,omitempty"`
	Problem    string            `json:"problem,omitempty"`
	Exit       int               `json:"exit"`
}

func checkResult(m SelectionIndex, commit string, want []string) string {
	if err := m.validate(false); err != nil {
		return err.Error()
	}
	if m.Commit != commit {
		return "results belong to a different commit"
	}
	ids := make([]string, 0, len(m.Tests))
	for _, o := range m.Tests {
		if o.Status == "skip" {
			return "skipped test: " + o.ID
		}
		ids = append(ids, o.ID)
	}
	slices.Sort(ids)
	if want != nil && !slices.Equal(ids, want) {
		return "test inventory differs from request"
	}
	return ""
}

func (r *Report) expected() []string {
	if r.SelectAll {
		return nil
	}
	ids := append(slices.Clone(r.Selected), r.Excluded...)
	slices.Sort(ids)
	return ids
}

func (r *Report) compare(ctx context.Context, root string) {
	r.Verdict = "inconclusive"
	r.Missed = nil
	head, err := git(ctx, root, "rev-parse", "--verify", "HEAD")
	if err != nil || head != r.Commit || !clean(ctx, root) {
		r.Full.Problem = "comparison requires the unchanged committed checkout"
	}
	if r.Full.Problem != "" {
		return
	}
	if r.SelectAll {
		r.Selected = []string{}
		for _, o := range r.Full.Tests {
			r.Selected = append(r.Selected, o.ID)
		}
		slices.Sort(r.Selected)
		for _, id := range r.required {
			if _, ok := slices.BinarySearch(r.Selected, id); !ok {
				r.Full.Problem = "missing required test: " + id
				return
			}
		}
	}
	if !r.SelectAll {
		r.Missed = []string{}
		for _, o := range r.Full.Tests {
			if _, ok := slices.BinarySearch(r.Excluded, o.ID); ok && o.Status == "fail" {
				r.Missed = append(r.Missed, o.ID)
			}
		}
		slices.Sort(r.Missed)
	}
	if len(r.Missed) > 0 {
		r.Verdict = "missed"
		return
	}
	if r.Selection != nil && r.Selection.Problem != "" {
		return
	}
	r.Verdict = "pass"
	for _, run := range []*SuiteRun{r.Selection, r.Full} {
		if run == nil {
			continue
		}
		if run.Exit != 0 || slices.ContainsFunc(run.Tests, func(o TestObservation) bool { return o.Status == "fail" }) {
			r.Verdict = "fail"
		}
	}
}

// Compare audits an offline full-run manifest. It makes no claim that a
// separate selective run occurred.
func (r *Report) Compare(ctx context.Context, root string, full SelectionIndex) {
	r.Full = &SuiteRun{Tests: full.Tests, Problem: checkResult(full, r.Commit, r.expected())}
	r.compare(ctx, root)
}

// Execute calls only the operator-supplied executable. Both requests have
// their own budget, and a bad selective run never prevents the full request.
func (r *Report) Execute(ctx context.Context, root, runner string, timeout time.Duration) error {
	if !filepath.IsAbs(runner) || timeout <= 0 {
		return errors.New("supply an absolute runner path and positive timeout")
	}
	if !clean(ctx, root) {
		return errors.New("runner requires a clean Git checkout")
	}
	if !r.SelectAll {
		r.Selection = invoke(ctx, root, runner, timeout, r.Commit, false, r.Selected, r.Selected)
	}
	r.Full = invoke(ctx, root, runner, timeout, r.Commit, true, []string{}, r.expected())
	r.compare(ctx, root)
	return nil
}

func invoke(ctx context.Context, root, runner string, timeout time.Duration, commit string, full bool, ids, want []string) *SuiteRun {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	in, _ := json.Marshal(struct {
		Full   bool     `json:"full"`
		Tests  []string `json:"tests"`
		Commit string   `json:"commit"`
	}{full, ids, commit})
	cmd := exec.CommandContext(ctx, runner)
	cmd.Dir = root
	processprobe.KillProcessGroupOnCancel(cmd)
	cmd.Stdin = bytes.NewReader(append(in, '\n'))
	started := time.Now()
	data, err := processprobe.OutputLimited(cmd, 32<<20)
	elapsed := time.Since(started).Milliseconds()
	run := &SuiteRun{DurationMS: &elapsed}
	if err != nil {
		var e *exec.ExitError
		if !errors.As(err, &e) || ctx.Err() != nil || errors.Is(err, processprobe.ErrOutputLimit) || e.ExitCode() < 0 {
			run.Exit = -1
			run.Problem = fmt.Sprintf("runner did not complete: %v", err)
			return run
		}
		run.Exit = e.ExitCode()
	}
	m, err := Decode(bytes.NewReader(data))
	if err != nil {
		run.Problem = err.Error()
		return run
	}
	run.Tests = m.Tests
	run.Problem = checkResult(m, commit, want)
	return run
}
