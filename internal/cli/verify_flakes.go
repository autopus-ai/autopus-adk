package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

// flakesNoCI is the note when CI reruns were not read this time.
const flakesNoCI = "CI 재실행은 확인하지 않았습니다: `auto verify flakes --ci`가 gh로 읽어 기록합니다"

func newVerifyFlakesCmd() *cobra.Command {
	var asJSON, ci bool
	var limit, minCount int
	var since time.Duration
	cmd := &cobra.Command{
		Use:   "flakes",
		Short: "List tests that failed and then passed on the same commit, from the Stop hook's runs on HEAD and CI reruns",
		Long: "The flake ledger. The Stop hook records a failed test that both fails and passes when it is run again on HEAD; " +
			"--ci also reads this repository's recent CI runs through gh and records tests that failed in an attempt and " +
			"passed in a rerun (or another run of the workflow) on the same commit. Lists the tests recorded at least --min " +
			"times with their first and last sighting. Report only: nothing is skipped or quarantined. The ledger is kept in " +
			"the git common directory, shared by worktrees, never committed. Without gh, or offline, --ci says so and lists " +
			"what is recorded.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			git, err := harnessfb.GitDir(cwd)
			if err != nil {
				return errors.New("git 저장소가 아니어서 불안정 테스트 기록이 없습니다: 기록은 저장소의 git 디렉터리에 쌓입니다")
			}
			note := flakesNoCI
			var scan *projctx.CIFlakeScan
			if ci {
				res := projctx.ScanCIFlakes(cmd.Context(), contextGH, limit)
				scan, note = &res, res.Note
				var events []fieldmetrics.Event
				for _, f := range res.Flakes {
					events = append(events, fieldmetrics.FlakeEvent(f.At, f.Test, f.Commit, fieldmetrics.FlakeCI, f.Key, f.Ref, f.Seconds))
				}
				if err := fieldmetrics.Record(git, events...); err != nil {
					note = "CI 재실행에서 찾은 불안정 테스트를 기록하지 못했습니다: " + err.Error()
				}
			}
			var from time.Time
			if since > 0 {
				from = time.Now().Add(-since)
			}
			flakes := fieldmetrics.Flakes(fieldmetrics.Load(git), from, minCount)
			if asJSON {
				return printJSON(cmd.OutOrStdout(), struct {
					CI     *projctx.CIFlakeScan `json:"ci"`
					Note   string               `json:"note,omitempty"`
					Min    int                  `json:"min"`
					Flakes []fieldmetrics.Flake `json:"flakes"`
				}{scan, note, minCount, flakes})
			}
			w := cmd.OutOrStdout()
			if scan != nil && scan.Available {
				fmt.Fprintf(w, "CI 실행 %d개를 읽고 실패한 시도 %d개의 로그에서 같은 커밋의 불안정 테스트 %d건을 찾았습니다\n",
					scan.Runs, scan.Checked, len(scan.Flakes))
			}
			if note != "" {
				fmt.Fprintln(w, note)
			}
			printFlakes(w, flakes, minCount)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&ci, "ci", false, "Also read recent CI reruns through gh and record their flakes")
	cmd.Flags().IntVar(&limit, "limit", projctx.DefaultCIRuns, "How many recent CI runs --ci reads")
	cmd.Flags().IntVar(&minCount, "min", fieldmetrics.MinFlakes, "List tests recorded at least this many times")
	cmd.Flags().DurationVar(&since, "since", 0, "Count only flakes this recent (for example 720h); all when zero")
	return cmd
}
