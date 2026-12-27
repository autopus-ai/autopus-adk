package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/redproof"
)

// verifyRedExit ends the command with a status of its own: err is nil once
// the report is written.
type verifyRedExit struct {
	code int
	err  error
}

func (e *verifyRedExit) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return fmt.Sprintf("verify red exited %d", e.code)
}
func (e *verifyRedExit) ExitCode() int { return e.code }

// verifyRedDone is a verdict already printed.
type verifyRedDone struct{ verifyRedExit }

func (e *verifyRedDone) alreadyReported() {}

func newVerifyRedCmd() *cobra.Command {
	var o redproof.Options
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "red --test <TestName> --package <pkg> --overlay <file>=<broken copy> --expect '<phrase>'",
		Short: "Prove that a Go test fails on broken code for the expected reason, not from its setup or a build error",
		Long: "Runs one Go test on the work tree, where it must pass, then again with each broken copy laid over its file " +
			"(go test -overlay; the work tree is never written). The broken run counts only when that test itself fails and " +
			"prints --expect, one literal line naming the broken rule, and the original passes again without the overlay.\n\n" +
			"Exit status: 0 proven, 2 usage error, 3 the test still passes on the broken code, 4 it failed for another reason " +
			"(setup, a panic, a timeout), 5 the broken code does not compile, 6 inconclusive (the test does not pass on the " +
			"unbroken tree, did not run, or prints the phrase while passing).",
		Example: "  cp internal/queue/dedupe.go /tmp/broken.go   # break the rule in the copy\n" +
			"  auto verify red --package ./internal/queue --test TestKeepsContact \\\n" +
			"    --overlay internal/queue/dedupe.go=/tmp/broken.go --expect 'lost the contact'",
		SilenceUsage: true,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return &verifyRedExit{redproof.ExitUsage, fmt.Errorf("unexpected argument %q", args[0])}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			o.Dir = "."
			if o.Timeout <= 0 {
				return &verifyRedExit{redproof.ExitUsage, errors.New("--timeout must be positive")}
			}
			rep, err := redproof.Check(cmd.Context(), o)
			if errors.Is(err, redproof.ErrUsage) {
				return &verifyRedExit{redproof.ExitUsage, err}
			}
			if err != nil {
				return &verifyRedExit{redproof.Inconclusive.ExitCode(), err}
			}
			out := cmd.OutOrStdout()
			if asJSON {
				if err := printJSON(out, rep); err != nil {
					return err
				}
			} else {
				fmt.Fprintf(out, "%s: %s: %s\n", rep.Verdict, rep.Test, rep.Reason)
				for _, l := range rep.Output {
					fmt.Fprintln(out, "  "+terminalSafe(l))
				}
			}
			if code := rep.Verdict.ExitCode(); code != 0 {
				return &verifyRedDone{verifyRedExit{code: code}}
			}
			return nil
		},
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return &verifyRedExit{redproof.ExitUsage, err} })
	f := cmd.Flags()
	f.StringVar(&o.Test, "test", "", "The test's name, with its subtest path if any")
	f.StringVar(&o.Package, "package", ".", "The one package that holds the test")
	f.StringArrayVar(&o.Overlays, "overlay", nil, "<file>=<broken copy> (repeatable)")
	f.StringVar(&o.Expect, "expect", "", "Literal phrase of one line the failing test must print")
	f.StringVar(&o.Tags, "tags", "", "Build tags")
	f.DurationVar(&o.Timeout, "timeout", 2*time.Minute, "Time limit per run, including the final recheck")
	f.BoolVar(&asJSON, "json", false, "Print the report as JSON")
	return cmd
}
