package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

// fieldSummary reads the field metrics of the repository dir is in.
func fieldSummary(ctx context.Context, dir string, since time.Time) (fieldmetrics.Summary, error) {
	git, err := harnessfb.GitDir(dir)
	if err != nil {
		return fieldmetrics.Summary{}, err
	}
	top := worktreeTop(ctx, dir)
	contextPending := 0
	if store, err := projctx.Open(ctx, top); err == nil {
		if p, err := store.Pending(); err == nil {
			contextPending = len(p)
		}
	}
	debtPending, _ := fieldmetrics.ObserveConcepts(top, git, time.Now())
	return fieldmetrics.Summarize(fieldmetrics.Load(git), since, contextPending, debtPending), nil
}

func newHarnessMetricsCmd() *cobra.Command {
	var asJSON bool
	var since time.Duration
	cmd := &cobra.Command{
		Use:   "metrics",
		Short: "Field metrics: suggestions approved and rejected, false-positive blocks, facts retired, across sessions",
		Long: "Counts what the harness's suggestions and blocks came to in real sessions of this repository: auto context " +
			"proposals and capability-debt role suggestions a person approved or rejected (with rates), capability-debt blocks " +
			"and how many a declaration lifted (counted as false positives), and facts retired by moving up. Events are kept in " +
			"the git common directory, shared by worktrees, never committed. --since limits them to a recent period.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			var from time.Time
			if since > 0 {
				from = time.Now().Add(-since)
			}
			s, err := fieldSummary(cmd.Context(), cwd, from)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), s)
			}
			printFieldSummary(cmd.OutOrStdout(), s)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().DurationVar(&since, "since", 0, "Count only events this recent (for example 720h); all when zero")
	return cmd
}

func printFieldSummary(w io.Writer, s fieldmetrics.Summary) {
	period := "기록된 전체 기간"
	if !s.Since.IsZero() {
		period = s.Since.Local().Format("2006-01-02 15:04") + " 이후"
	}
	fmt.Fprintf(w, "현장 지표 (%s, 사건 %d개)\n", period, s.EventsRecorded)
	sug := func(name string, g fieldmetrics.Suggestions) {
		fmt.Fprintf(w, "- %s 제안: 승인 %d, 거절 %d, 대기 %d (승인율 %s, 거절율 %s)\n",
			name, g.Approved, g.Rejected, g.Pending, g.ApprovalRate, g.RejectRate)
	}
	sug("auto context", s.Context)
	sug("역할 중복(capability debt)", s.Debt)
	blk := func(name string, b fieldmetrics.Blocks) {
		fmt.Fprintf(w, "- %s 차단: %d, 그중 선언으로 풀린 오탐 %d (오탐율 %s)\n", name, b.Total, b.FalsePositives, b.FalseRate)
	}
	blk("auto context", s.ContextBlocks)
	blk("역할 중복(capability debt)", s.DebtBlocks)
	var rungs []string
	for _, r := range projctx.Rungs() {
		rungs = append(rungs, fmt.Sprintf("%s %d", r, s.RetiredByRung[string(r)]))
	}
	fmt.Fprintf(w, "- 은퇴한 사실: %d (%s)\n", s.Retired, strings.Join(rungs, ", "))
}
