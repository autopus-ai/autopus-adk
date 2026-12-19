package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// A successful review alone does not establish that CI finished. Require
// an exact head and an affirmative result, and fail closed on unknown states.
func (pr feedbackPR) green(head string) bool {
	if head == "" || pr.HeadRefOid != head || len(pr.StatusCheckRollup) >= 100 {
		return false
	}
	passed := false
	for _, check := range pr.StatusCheckRollup {
		switch {
		case check.Status == "COMPLETED" && check.Conclusion == "SUCCESS", check.Status == "" && check.State == "SUCCESS":
			passed = true
		case check.Status == "COMPLETED" && (check.Conclusion == "SKIPPED" || check.Conclusion == "NEUTRAL"):
		default:
			return false
		}
	}
	return passed
}

func newHarnessProposeCmd() *cobra.Command {
	var background bool
	cmd := &cobra.Command{
		Use:   "propose",
		Short: "Draft a rule for each repeated pattern without a candidate, then ask other providers to refute it",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := harnessRoot(cmd.Context())
			if err != nil {
				return err
			}
			if background {
				return automaticProposals(cmd.Context(), root)
			}
			before, err := harnessfb.LoadCandidates(root)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if err := proposeAndRefute(cmd.Context(), root, func(s string) { fmt.Fprintln(out, s) }, false); err != nil {
				return err
			}
			after, err := harnessfb.LoadCandidates(root)
			if err == nil && len(after) == len(before) {
				fmt.Fprintln(out, "새로 후보로 만들 반복 패턴이 없습니다")
			}
			return err
		},
	}
	cmd.Flags().BoolVar(&background, "background", false, "Use automatic proposal backoff and logging")
	_ = cmd.Flags().MarkHidden("background")
	return cmd
}

// Provider sessions must never feed the loop recursively.
func automaticProposals(ctx context.Context, root string) error {
	_ = os.Setenv(harnessFeedbackEnv, "off")
	return proposeAndRefute(ctx, root, func(msg string) { _ = harnessfb.AppendLog(root, harnessNow(), msg) }, true)
}

// A Codex review can arrive after the foreground merge check. Retry at
// Stop only for a newly observed report on a locally reviewed change.
func observeReviewedHead(cmd *cobra.Command, s harnessfb.Session) {
	if len(s.Reviewed) == 0 {
		return
	}
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	result, err := reviewCheck(cmd, dir, "HEAD", "")
	if err == nil && result.OK {
		postCIFeedback(cmd.Context(), dir, result.Head)
	}
}
