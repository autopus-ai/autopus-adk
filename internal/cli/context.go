package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/projctx"
	"github.com/insajin/autopus-adk/pkg/version"
)

// contextNow is the clock the context commands stamp facts with.
var contextNow = time.Now

func newContextCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "context",
		Short: "Discover project facts that change what an agent does, and keep the approved ones",
		Long: "Project context facts. scan reads the repository and its CI (no command, no network, no model); probe runs the local " +
			"verification once and records what it observed. Both only propose: proposals wait on this machine until " +
			"`auto context approve|reject <id>`, or until `auto context check` proves a proposal's check. An approved repository fact " +
			"is one file under " + projctx.FactsDir + " with a line in " + projctx.IndexFile + "; a machine-only fact stays on this machine. " +
			"Agents see the index through " + projctx.RuleFile + ", not the facts' bodies.",
	}
	cmd.AddCommand(newContextScanCmd(), newContextProbeCmd(), newContextListCmd(), newContextDecideCmd("approve"),
		newContextDecideCmd("reject"), newContextCheckCmd(), newContextHarvestCmd(), newContextStatusCmd(), newContextRetireCmd())
	return cmd
}

// contextStore opens the context of the work tree the command runs in.
func contextStore(cmd *cobra.Command) (projctx.Store, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return projctx.Store{}, err
	}
	return projctx.Open(cmd.Context(), cwd)
}

// contextRoot is the work tree, or the current directory outside git.
func contextRoot(cmd *cobra.Command) (string, projctx.Store, bool) {
	s, err := contextStore(cmd)
	if err == nil {
		return s.Root, s, true
	}
	cwd, _ := os.Getwd()
	return cwd, s, false
}

type contextRunOutput struct {
	Scan     *projctx.ScanResult   `json:"scan,omitempty"`
	Probe    *projctx.ProbeResult  `json:"probe,omitempty"`
	Recorded *projctx.RecordResult `json:"recorded,omitempty"`
}

func newContextScanCmd() *cobra.Command {
	var asJSON, noRecord bool
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Read the repository and its CI and propose facts (nothing under .autopus/context changes)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, store, inGit := contextRoot(cmd)
			res := projctx.Scan(root, contextNow())
			out := contextRunOutput{Scan: &res}
			if !noRecord && inGit {
				rec, err := store.Record(res.Proposals, projctx.SourceScan,
					projctx.RecordParams{Prune: true, Local: projctx.MachinePaths(root), Now: contextNow()})
				if err != nil {
					return err
				}
				out.Recorded = &rec
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), out)
			}
			printContextRun(cmd.OutOrStdout(), res.Notes, res.Proposals, out.Recorded, inGit && !noRecord)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&noRecord, "no-record", false, "Only print; record no proposals")
	return cmd
}

func newContextProbeCmd() *cobra.Command {
	var asJSON, noRecord bool
	var timeout, budget time.Duration
	cmd := &cobra.Command{
		Use:   "probe",
		Short: "Run the local verification once and propose what it observed (skips, time against the Stop budget, environment)",
		Long: "Running probe is consent: it runs the verification `auto verify` would run for a change to every tracked source file, " +
			"printing each command before it runs. A step that fails or is cut off at --timeout (its whole process group is killed) " +
			"still reports what it showed. Nothing under .autopus/context changes.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, store, inGit := contextRoot(cmd)
			progress := cmd.ErrOrStderr()
			if !asJSON {
				progress = cmd.OutOrStdout()
			}
			res := projctx.Probe(cmd.Context(), root, projctx.ProbeOptions{Timeout: timeout, Budget: budget, Env: os.Environ(),
				Progress: progress, Version: version.Version(), Now: contextNow})
			out := contextRunOutput{Probe: &res}
			if !noRecord && inGit {
				rec, err := store.Record(res.Proposals, projctx.SourceProbe,
					projctx.RecordParams{RunID: res.RunID, Local: projctx.MachinePaths(root), Now: contextNow()})
				if err != nil {
					return err
				}
				out.Recorded = &rec
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), out)
			}
			w := cmd.OutOrStdout()
			printProbeSteps(w, res)
			printContextRun(w, res.Notes, res.Proposals, out.Recorded, inGit && !noRecord)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON (progress goes to stderr)")
	cmd.Flags().BoolVar(&noRecord, "no-record", false, "Only print; record no proposals")
	cmd.Flags().DurationVar(&timeout, "timeout", projctx.DefaultProbeTimeout, "Bound on the whole run")
	cmd.Flags().DurationVar(&budget, "budget", 0, "Stop-hook verify budget to compare with (default: hooks.verify_stop_budget)")
	return cmd
}

func newContextListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List approved, pending and machine-only facts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := contextStore(cmd)
			if err != nil {
				return err
			}
			var out struct {
				Approved []projctx.Fact `json:"approved"`
				Pending  []projctx.Fact `json:"pending"`
				Machine  []projctx.Fact `json:"machine"`
			}
			if out.Approved, err = store.Approved(); err != nil {
				return err
			}
			if out.Pending, err = store.Pending(); err != nil {
				return err
			}
			if out.Machine, err = store.Machine(); err != nil {
				return err
			}
			// A pull may have brought facts the surfaces do not show yet.
			warnings := refreshContext(cmd.Context(), store.Root)
			if asJSON {
				return printJSON(cmd.OutOrStdout(), out)
			}
			w := cmd.OutOrStdout()
			printFactGroup(w, "승인된 사실 ("+projctx.FactsDir+")", out.Approved)
			printFactGroup(w, "대기 중인 제안", out.Pending)
			printFactGroup(w, "이 머신 전용 사실", out.Machine)
			if st, err := store.Status(); err == nil {
				printContextStatus(w, st)
			}
			printWarnings(w, warnings)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newContextDecideCmd(action string) *cobra.Command {
	short := map[string]string{
		"approve": "Admit a pending proposal: a repository fact into " + projctx.FactsDir + ", a machine fact into this machine's store",
		"reject":  "Reject a pending proposal (later runs do not propose it again), or take an admitted fact back out",
	}[action]
	var asJSON bool
	cmd := &cobra.Command{
		Use:   action + " <id>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := contextStore(cmd)
			if err != nil {
				return err
			}
			var d projctx.DecideResult
			if action == "approve" {
				d, err = store.Approve(args[0], projctx.AdmittedByPerson, contextNow())
			} else {
				d, err = store.Reject(args[0], contextNow())
			}
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), d)
			}
			printDecision(cmd.OutOrStdout(), action, d)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

// errStaleFacts makes `auto context check` exit non-zero when a kept fact
// no longer holds.
var errStaleFacts = errors.New("검사가 실패한 사실이 있습니다")

func newContextCheckCmd() *cobra.Command {
	var asJSON, allowCmd, retire bool
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Run every fact's check: a kept fact that fails is reported stale",
		Long: "Runs each fact's check. A kept fact whose check fails is stale (exit 1). A check that repeats how a fact was found " +
			"admits nothing: a scan proposal waits for a person, a probe proposal for a person or a second probe run. " +
			"cmd: checks run a shell command from a fact file, which a pull request can change, so they run only with --allow-cmd; " +
			"a proposal whose cmd: check passes is admitted.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := contextStore(cmd)
			if err != nil {
				return err
			}
			rep, err := store.Check(cmd.Context(), projctx.CheckParams{Env: os.Environ(), Now: contextNow(), AllowCmd: allowCmd,
				Progress: cmd.ErrOrStderr(), RetireStale: retire})
			if err != nil {
				return err
			}
			rep.Warnings = append(rep.Warnings, refreshContext(cmd.Context(), store.Root)...)
			if asJSON {
				if err := printJSON(cmd.OutOrStdout(), rep); err != nil {
					return err
				}
			} else {
				printCheckReport(cmd.OutOrStdout(), rep)
			}
			if stale := rep.Stale(); len(stale) > 0 {
				return fmt.Errorf("%w: %v", errStaleFacts, stale)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&allowCmd, "allow-cmd", false, "Run cmd: checks (shell commands from fact files); printed before they run")
	cmd.Flags().BoolVar(&retire, "retire", false, "Retire each stale repository fact as moved up the ladder (its failing check is the proof)")
	return cmd
}
