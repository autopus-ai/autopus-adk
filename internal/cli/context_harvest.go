package cli

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/projctx"
)

// harvestBudget bounds the reading of one transcript by a manual harvest.
const harvestBudget = 20 * time.Second

// contextGH runs the GitHub CLI; tests replace it.
var contextGH projctx.GH = func(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	if len(args) > 0 && args[len(args)-1] == "--log-failed" {
		var out projctx.FailureLog
		cmd.Stdout = &out
		err := cmd.Run()
		return out.Bytes(), err
	}
	return cmd.Output()
}

// harvestSession turns the incidents of a session read by the Stop hook into
// proposals. It never fails the hook: any problem is only logged.
func harvestSession(ctx context.Context, dir string, s harnessfb.Session) {
	if len(s.Incidents) == 0 {
		return
	}
	store, err := projctx.Open(ctx, dir)
	if err != nil {
		return
	}
	_, _ = store.HarvestIncidents(s.Incidents, projctx.HarvestParams{Session: s.SessionID,
		Local: projctx.MachinePaths(store.Root), Now: contextNow()})
}

func newContextHarvestCmd() *cobra.Command {
	var asJSON, ci, noRecord bool
	var limit, sessions int
	cmd := &cobra.Command{
		Use:   "harvest",
		Short: "Propose facts from where costs were paid: memory writes and Stop blocks in this repository's sessions, or recurring CI failures",
		Long: "Without flags, reads this repository's Claude Code session transcripts (newest first) for auto memory writes and Stop-hook " +
			"blocks; the Stop hook does the same for each session as it ends. With --ci, reads this repository's failed CI runs " +
			"through gh and proposes causes that failed on two or more different commits. Only proposals are written: a person " +
			"approves them. No model is asked, and nothing is sent anywhere.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := contextStore(cmd)
			if err != nil {
				return err
			}
			p := projctx.HarvestParams{Local: projctx.MachinePaths(store.Root), Now: contextNow(), DryRun: noRecord}
			w := cmd.OutOrStdout()
			if ci {
				res := store.HarvestCI(cmd.Context(), contextGH, limit, p)
				if asJSON {
					return printJSON(w, res)
				}
				if res.Note != "" {
					fmt.Fprintf(w, "알림: %s\n", res.Note)
				}
				if res.Available {
					fmt.Fprintf(w, "실패한 CI 실행 %d개를 읽었습니다.\n", res.Runs)
				}
				printHarvested(w, res.Proposed)
				return nil
			}
			out := struct {
				Transcripts int                  `json:"transcripts"`
				Proposed    projctx.RecordResult `json:"proposed"`
				Skipped     map[string]int       `json:"skipped"`
			}{Proposed: projctx.RecordResult{Recorded: []projctx.Fact{}}, Skipped: map[string]int{}}
			for _, path := range store.Transcripts(projctx.ClaudeConfigDir(), sessions) {
				// A transcript is named after its session id.
				id := strings.TrimSuffix(filepath.Base(path), ".jsonl")
				s := harnessfb.Session{Root: store.Root}
				s.SessionID = id
				if _, err := harnessfb.ReadClaudeTranscriptUntil(path, &s, time.Now().Add(harvestBudget)); err != nil {
					continue
				}
				res, err := store.HarvestIncidents(s.Incidents, projctx.HarvestParams{Session: id, Local: p.Local, Now: p.Now, DryRun: noRecord})
				if err != nil {
					return err
				}
				out.Transcripts++
				for _, f := range res.Proposed.Recorded {
					out.Proposed.Recorded = slices.DeleteFunc(out.Proposed.Recorded, func(g projctx.Fact) bool { return g.ID == f.ID })
					out.Proposed.Recorded = append(out.Proposed.Recorded, f)
				}
				out.Proposed.Known = append(out.Proposed.Known, res.Proposed.Known...)
				for k, n := range res.Skipped {
					out.Skipped[k] += n
				}
			}
			if asJSON {
				return printJSON(w, out)
			}
			fmt.Fprintf(w, "세션 기록 %d개를 읽었습니다.\n", out.Transcripts)
			for reason, n := range out.Skipped {
				fmt.Fprintf(w, "제외 %d개: %s\n", n, reason)
			}
			printHarvested(w, out.Proposed)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&noRecord, "no-record", false, "Only print; record no proposals")
	cmd.Flags().BoolVar(&ci, "ci", false, "Harvest recurring failures of this repository's CI runs (needs gh)")
	cmd.Flags().IntVar(&limit, "limit", projctx.DefaultCIRuns, "Failed CI runs to read (with --ci)")
	cmd.Flags().IntVar(&sessions, "sessions", projctx.DefaultTranscripts, "Session transcripts to read, newest first")
	return cmd
}

func printHarvested(w io.Writer, rec projctx.RecordResult) {
	fmt.Fprintf(w, "사실 제안 %d개 (승인 대기)\n", len(rec.Recorded))
	for _, f := range rec.Recorded {
		printFact(w, f)
	}
	if len(rec.Known) > 0 {
		fmt.Fprintf(w, "이미 들어간 사실 %d개는 다시 제안하지 않았습니다.\n", len(rec.Known))
	}
	if len(rec.Rejected) > 0 {
		fmt.Fprintf(w, "전에 거절한 제안 %d개는 제외했습니다.\n", len(rec.Rejected))
	}
}
