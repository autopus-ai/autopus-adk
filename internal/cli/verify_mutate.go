package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/changemutate"
	"github.com/insajin/autopus-adk/pkg/config"
)

func newVerifyMutateCmd() *cobra.Command {
	var (
		flags                      reportFlags
		limit                      int
		parallel                   int
		testValue, compareExisting bool
	)
	cmd := &cobra.Command{
		Use:   "mutate",
		Short: "Break the changed Go lines one at a time and report the breaks the changed tests do not notice",
		Long: "Generates small mutants of the Go lines the work tree adds or edits against --base (flip a comparison, " +
			"negate a condition, swap && and ||, return a zero value, skip an `if err != nil { return }`, flip a 0/1 constant), " +
			"lays each over the work tree with `go test -overlay` (the work tree is never written) and by default runs only the changed " +
			"Test functions. A mutant those tests still pass is reported with its file:line: they do not prove that line. " +
			"Changed Go code with no changed test is reported as not proven; other languages are reported as unsupported. " +
			"Report only: the exit status is 0 whatever is found. A line carrying `autopus:equivalent-mutant <reason>` " +
			"(or with that comment alone on the line above) is not mutated. Limits: verify.mutation.max, .budget, .parallel. " +
			"With --test-value, numbers refer to the outcomes in order starting at 1. Failures on the unmutated tree " +
			"stop the check. Overlap requires matching nonempty detections on the same trials in a complete run. " +
			"--compare-existing runs new tests separately from existing tests (including edits) on the current tree. " +
			"It compares active top-level tests in each mutated package and the selected changed test packages that reach it.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runReportCheck(cmd, &flags, func(ctx context.Context, root string) textReport {
				opts := mutationOptions(root)
				opts.Base = flags.base
				opts.TestValue = testValue
				opts.CompareExisting = compareExisting
				if cmd.Flags().Changed("max") {
					opts.Max = limit
				}
				if cmd.Flags().Changed("budget") {
					opts.Budget = flags.budget
				}
				if cmd.Flags().Changed("parallel") {
					opts.Parallel = parallel
				}
				return changemutate.Check(ctx, opts)
			})
		},
	}
	flags.register(cmd, changemutate.DefaultBudget)
	cmd.Flags().BoolVar(&testValue, "test-value", false, "Show per-test baseline, detected, missed and unique mutants plus observed overlap (Go, no fail-fast, report only)")
	cmd.Flags().BoolVar(&compareExisting, "compare-existing", false, "Include --test-value and compare new Go tests against pre-existing tests on the same mutants (report only)")
	cmd.Flags().IntVar(&limit, "max", changemutate.DefaultMax, "Most mutants to run")
	cmd.Flags().IntVar(&parallel, "parallel", changemutate.DefaultParallel, "Mutants run at once")
	return cmd
}

// mutationOptions reads verify.mutation from the nearest autopus.yaml.
func mutationOptions(root string) changemutate.Options {
	o := changemutate.Options{Root: root, Max: changemutate.DefaultMax, Budget: changemutate.DefaultBudget, Parallel: changemutate.DefaultParallel}
	if cfg := nearestConfig(root); cfg != nil {
		m := cfg.Verify.Mutation
		if m.Max > 0 {
			o.Max = m.Max
		}
		o.Budget = config.Duration(m.Budget, changemutate.DefaultBudget)
		if m.Parallel > 0 {
			o.Parallel = m.Parallel
		}
		o.Tags = m.Tags
	}
	return o
}

// Stop hook step: the mutation check runs report-only after the build and
// tests passed, only for a small change (each passing stop pays for it),
// within what the hook's budget has left.
const (
	defaultMutationStopBudget   = 60 * time.Second
	defaultMutationStopMaxLines = 40
	minMutationStopBudget       = 20 * time.Second
)

// mutationStopEnabled: on unless AUTOPUS_MUTATION_STOP=off or
// verify.mutation.stop: false.
func mutationStopEnabled(root string) bool {
	if strings.EqualFold(os.Getenv("AUTOPUS_MUTATION_STOP"), "off") {
		return false
	}
	cfg := nearestConfig(root)
	return cfg == nil || cfg.Verify.Mutation.IsStopEnabled()
}

// mutationStopNote runs the check for a stop and returns the text to hand
// on (to the session and, through the round's reason, the reviewer), or ""
// when no changed Go line has anything to break. It claims a result only
// for what ran.
func mutationStopNote(ctx context.Context, root string, left time.Duration) string {
	if !mutationStopEnabled(root) {
		return ""
	}
	opts := mutationOptions(root)
	opts.Budget, opts.MaxLines = defaultMutationStopBudget, defaultMutationStopMaxLines
	if cfg := nearestConfig(root); cfg != nil {
		opts.Budget = config.Duration(cfg.Verify.Mutation.StopBudget, defaultMutationStopBudget)
		if n := cfg.Verify.Mutation.StopMaxLines; n > 0 {
			opts.MaxLines = n
		}
	}
	opts.Budget = min(opts.Budget, left)
	if opts.Budget < minMutationStopBudget {
		return "auto verify mutate: no time left in the stop budget; the changed Go lines were not mutation-checked " +
			"(run `auto verify mutate` yourself)"
	}
	r := changemutate.Check(ctx, opts)
	switch {
	case r.Status == changemutate.StatusTooLarge:
		return fmt.Sprintf("auto verify mutate: not run in the Stop hook: the change adds or edits %d Go lines, over the "+
			"stop's limit of %d (verify.mutation.stop_max_lines); run `auto verify mutate` yourself and hand any survivors "+
			"to the reviewer.", r.TooLarge, opts.MaxLines)
	case r.Status == changemutate.StatusNotApplicable && len(r.Skipped) == 0:
		return ""
	case r.Status == changemutate.StatusPassed:
		return fmt.Sprintf("auto verify mutate: the changed tests killed all %d mutants of the changed Go lines.", r.Killed)
	case r.Status == changemutate.StatusNotApplicable:
		return r.Text()
	}
	return r.Text() + "\nHand the survivors and unproven files above to the independent reviewer: each is a changed line " +
		"no changed test checks."
}
