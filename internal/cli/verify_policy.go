package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/testgate"
)

type verifyPolicyOutput struct {
	Root string `json:"root"`
	Gate bool   `json:"gate"`
	// DecidedBy is default, hooks.test_gate or AUTOPUS_TEST_GATE.
	DecidedBy string           `json:"decided_by"`
	CI        []testgate.Cover `json:"ci"`
	StopHook  []testgate.Cover `json:"stop_hook"`
}

func newVerifyPolicyCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "Show which tests this project's CI and Stop hook run, so sessions do not repeat them (runs nothing)",
		Long: "Prints what the test gate works out for this repository each time a session starts a test command: the " +
			"whole-suite runs its GitHub Actions workflows perform on every pull request, read from .github/workflows as it is " +
			"now, and what the Stop hook will run for the current changes. A Claude Code session that starts one of those runs " +
			"is refused and told the narrower command. Runs CI does not repeat pass: a -run filter, build tags or -race CI does " +
			fmt.Sprintf("not use, -count above 1, a coverage profile, and go packages with fewer than %d tests. ", testgate.SmallTests) +
			"Nothing has to be configured; hooks.test_gate: false or AUTOPUS_TEST_GATE=off turns the gate off, and " +
			testgate.ReasonVar + "='<why>' <command> runs one command anyway.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			root := testgate.RepoRoot(cwd)
			if root == "" {
				return fmt.Errorf("auto verify policy: %s is not inside a git work tree", cwd)
			}
			out := verifyPolicyOutput{Root: root, CI: testgate.CI(root), StopHook: stopHookCovers(cmd.Context(), root)}
			out.Gate, out.DecidedBy = testGateState(nearestConfig(cwd))
			if asJSON {
				return printJSON(cmd.OutOrStdout(), out)
			}
			printVerifyPolicy(cmd.OutOrStdout(), out)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func printVerifyPolicy(w io.Writer, out verifyPolicyOutput) {
	line := func(format string, args ...any) { fmt.Fprintln(w, terminalSafe(fmt.Sprintf(format, args...))) }
	state := "off"
	if out.Gate {
		state = "on"
	}
	line("test gate: %s (%s)", state, out.DecidedBy)
	list := func(title, none string, covers []testgate.Cover, source bool) {
		line("%s", title)
		shown := 0
		for _, c := range covers {
			if c.Filtered {
				continue // picks tests; never a reason to refuse a broad run
			}
			shown++
			where := c.Dir
			if rel, err := filepath.Rel(out.Root, c.Dir); err == nil {
				where = rel
			}
			if source {
				line("  %s: `%s` in %s", c.Source, c.Match, where)
			} else {
				line("  `%s` in %s", c.Match, where)
			}
		}
		if shown == 0 {
			line("  %s", none)
		}
	}
	list("whole-suite runs of pull request CI:", "none found: no CI job covers this project's tests, so none are refused for it", out.CI, true)
	list("Stop hook, for the current changes:", "none", out.StopHook, false)
	line("CI runs a suite this list misses: add `# autopus:covers <test command>` to that step's run script")
	line("run one refused command anyway: %s='<why>' <command>", testgate.ReasonVar)
	line("turn the gate off: hooks.test_gate: false in autopus.yaml, or %s=off", envTestGate)
	line("slow CI: `auto ci report` names the slowest jobs and steps with proposals")
}
