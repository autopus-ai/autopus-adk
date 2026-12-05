package cli

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/absent"
)

// verifyAbsentExit ends the command with the verdict's exit status after
// the report was written.
type verifyAbsentExit struct{ code int }

func (e *verifyAbsentExit) Error() string    { return fmt.Sprintf("verify absent exited %d", e.code) }
func (e *verifyAbsentExit) ExitCode() int    { return e.code }
func (e *verifyAbsentExit) alreadyReported() {}

// verifyAbsentUsage is a usage error with the usage exit status, so a
// missing control never reads as "present" (1) to a script.
type verifyAbsentUsage struct{ err error }

func (e *verifyAbsentUsage) Error() string { return e.err.Error() }
func (e *verifyAbsentUsage) ExitCode() int { return absent.ExitUsage }

func newVerifyAbsentCmd() *cobra.Command {
	var (
		opts     absent.Options
		rule     string
		jsonFlag bool
	)
	cmd := &cobra.Command{
		Use:   "absent --detector '<cmd with {}>' --control <input> --target <input>",
		Short: "Prove that something is absent: the detector must hit every control before a miss on the target counts",
		Long: "Runs the detector on each --control (an input where the thing IS present) and fails loudly when any of them " +
			"is not a hit, before the detector ever runs on a --target. Only then does a miss on the target count as absent.\n\n" +
			"The detector is a shell command; {} in it is replaced by the shell-quoted control or target (a path or any text). " +
			"Write {} bare, not inside quotes; an input starting with a dash is refused (write ./-name). " +
			"It runs in " + absent.ShellDescription + " with -c, never your login shell, with pipefail set where the shell has " +
			"it, no stdin, and --timeout per run (default " + absent.DefaultTimeout.String() + "). Processes the detector " +
			"leaves running when its shell exits are killed and make the run a detector error.\n\n" +
			"Hit rules (--hit, default output):\n" +
			"  output  " + absent.RuleOutput.Describe() + "\n" +
			"  exit    " + absent.RuleExit.Describe() + "\n" +
			"  count   " + absent.RuleCount.Describe() + "\n" +
			"Under every rule a run is an answer only when it exits 0 or 1 and, without --allow-stderr, writes nothing to " +
			"stderr; any other status, a signal, a timeout or stderr output is a detector error, never a miss.\n\n" +
			"Exit status: 0 absent (proven), 1 present, 2 usage error, 3 control failed (the detector is broken; no target " +
			"was run), 4 detector error on a target (including a timeout; absence not proven).",
		Example: "  auto verify absent --hit count --detector \"jq '.proposals | length' {}\" \\\n" +
			"    --control testdata/with-proposals.json --target out/report.json\n" +
			"  auto verify absent --detector 'grep -rn \"TODO(remove)\" {}' --control testdata/has-todo --target internal/",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return &verifyAbsentUsage{fmt.Errorf("unexpected argument %q: inputs go in --control and --target", args[0])}
			}
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.Rule = absent.Rule(rule)
			rep, err := absent.Check(cmd.Context(), opts)
			if errors.Is(err, absent.ErrUsage) {
				return &verifyAbsentUsage{err}
			}
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if jsonFlag {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				if err := enc.Encode(rep); err != nil {
					return err
				}
			} else {
				absent.WriteText(out, rep)
			}
			if rep.Verdict == absent.VerdictControlFailed || rep.Verdict == absent.VerdictDetectorError {
				fmt.Fprintf(cmd.ErrOrStderr(), "auto verify absent: %s: %s\n", rep.Verdict, rep.Reason)
			}
			if code := rep.Verdict.ExitCode(); code != 0 {
				return &verifyAbsentExit{code}
			}
			return nil
		},
	}
	// A flag error is a usage error too: exit 1 would read as "present".
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return &verifyAbsentUsage{err} })
	f := cmd.Flags()
	f.StringVar(&opts.Detector, "detector", "", "Shell command that looks for the thing in {}")
	f.StringArrayVar(&opts.Controls, "control", nil, "Input where the detector must report a hit (repeatable; every one must hit)")
	f.StringArrayVar(&opts.Targets, "target", nil, "Input being checked (repeatable)")
	f.StringVar(&rule, "hit", string(absent.RuleOutput), "What counts as a hit: output, exit or count")
	f.DurationVar(&opts.Timeout, "timeout", absent.DefaultTimeout, "Limit for each detector run")
	f.BoolVar(&opts.AllowStderr, "allow-stderr", false, "Accept detector runs that write to stderr")
	f.BoolVar(&jsonFlag, "json", false, "Print the report as JSON")
	return cmd
}
