package cli

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/projctx"
)

var rungLabels = map[projctx.Rung]string{projctx.RungEliminate: "없앤다", projctx.RungEnforce: "강제한다", projctx.RungInform: "알린다"}

func rungLabel(r projctx.Rung) string {
	if l, ok := rungLabels[r]; ok {
		return l + " (" + string(r) + ")"
	}
	return string(r)
}

// printStatus prints the counts per rung and the facts retired by moving up.
func printContextStatus(w io.Writer, st projctx.Status) {
	line := func(title string, m map[projctx.Rung]int) {
		fmt.Fprintf(w, "%s: 없앤다 %d, 강제한다 %d, 알린다 %d\n", title, m[projctx.RungEliminate], m[projctx.RungEnforce], m[projctx.RungInform])
	}
	line("승인된 사실이 오를 수 있는 칸", st.Approved)
	line("대기 제안이 오를 수 있는 칸", st.Pending)
	fmt.Fprintf(w, "이 머신 전용 사실: %d\n", st.Machine)
	fmt.Fprintf(w, "칸이 올라가 은퇴한 사실: %d (없앤다 %d, 강제한다 %d)\n",
		st.RetiredTotal, st.Retired[projctx.RungEliminate], st.Retired[projctx.RungEnforce])
}

func newContextStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Count facts per ladder rung, and the facts retired by moving up",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := contextStore(cmd)
			if err != nil {
				return err
			}
			st, err := store.Status()
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), st)
			}
			printContextStatus(cmd.OutOrStdout(), st)
			if fs, err := fieldSummary(cmd.Context(), store.Root, time.Time{}); err == nil {
				g := fs.Context
				fmt.Fprintf(cmd.OutOrStdout(), "제안 결정 (누적): 승인 %d, 거절 %d (승인율 %s, 거절율 %s); 전체 현장 지표는 `auto harness metrics`\n",
					g.Approved, g.Rejected, g.ApprovalRate, g.RejectRate)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newContextRetireCmd() *cobra.Command {
	var asJSON, allowCmd bool
	cmd := &cobra.Command{
		Use:   "retire <id>",
		Short: "Retire an approved fact whose trap is gone: its check must now fail; it is counted as retired by moving up",
		Long: "Retire is for a fact that moved up the ladder: the trap it warned about was eliminated or is now enforced, so its " +
			"staleness check fails. The check is run first and must fail; the fact then leaves " + projctx.FactsDir +
			" and enters this machine's retired ledger (in the git directory) with the rung it left by. A fact that was simply wrong is removed with reject, " +
			"which is not counted.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := contextStore(cmd)
			if err != nil {
				return err
			}
			d, err := store.Retire(cmd.Context(), args[0], projctx.CheckParams{Env: os.Environ(), Now: contextNow(),
				AllowCmd: allowCmd, Progress: cmd.ErrOrStderr()})
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), d)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s를 은퇴시켰습니다 (%s 칸으로 올라감): %s\n", d.Fact.ID, rungLabel(d.Fact.Rung), d.Where)
			printWarnings(cmd.OutOrStdout(), d.Warnings)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&allowCmd, "allow-cmd", false, "Run a cmd: check (a shell command from the fact file) to prove the trap gone")
	return cmd
}
