package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
	"github.com/spf13/cobra"
)

type changedOptions struct {
	impactOptions
	changed, force, explain bool
	budget                  time.Duration
}

func (o *changedOptions) register(cmd *cobra.Command) {
	o.flags(cmd)
	cmd.Flags().BoolVar(&o.changed, "changed", false, "Run dependency-aware checks without changing Stop or review gates")
	cmd.Flags().BoolVar(&o.explain, "explain", false, "Show the changed verification plan without running it unless forced")
	cmd.Flags().BoolVar(&o.force, "force", false, "Run every planned check without reusing success evidence")
	cmd.Flags().DurationVar(&o.budget, "budget", 8*time.Minute, "Time budget for changed verification")
}

func (o changedOptions) requested(cmd *cobra.Command) bool {
	for _, name := range []string{"changed", "explain", "force", "budget", "dir", "base", "workspace", "json"} {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}

func (o changedOptions) run(cmd *cobra.Command, args []string) error {
	if !o.changed && !o.explain && !o.force {
		return errors.New("use --changed for dependency-aware verification")
	}
	if err := cobra.NoArgs(cmd, args); err != nil {
		return err
	}
	if o.budget <= 0 {
		return errors.New("verification budget must be positive")
	}
	for _, flag := range []string{"visual-gate", "strict-visual-gate", "visual-critic-report", "viewport", "fix", "report-only"} {
		if cmd.Flags().Changed(flag) {
			return fmt.Errorf("--%s is a separate frontend verification option", flag)
		}
	}
	ctx := cmd.Context()
	report, steps, err := o.collect(ctx)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	emit := func(action, reason string) error {
		if o.json {
			return json.NewEncoder(out).Encode(struct {
				impactReport
				Action string `json:"action"`
				Reason string `json:"reason"`
			}{report, action, reason})
		}
		fmt.Fprintf(out, "%s — %s\n", action, reason)
		report.print(out)
		return nil
	}
	if len(report.uncovered) > 0 {
		path := report.uncovered[0]
		_ = emit("UNVERIFIED", "no supported build or test command for "+path)
		return fmt.Errorf("%s has no matching checks", path)
	}
	if len(steps) == 0 {
		return emit("SKIP", "no affected sources")
	}
	identity, keyErr := changedIdentity(ctx, report)
	cache := cacheFor(report)
	reuse, reason := cache.decision(identity, o.force)
	if keyErr != nil {
		reuse, reason = false, "cannot fingerprint inputs: "+keyErr.Error()
	}
	if o.explain && !o.force {
		if reuse {
			reason = "REUSE: " + reason
		}
		return emit("PLAN", reason)
	}
	if reuse {
		return emit("REUSE", reason)
	}
	if !o.json {
		_ = emit("RUN", reason)
	}
	// Invalidate old success before running. Never promote failures, skipped
	// checks or an interrupted run to a successful receipt.
	writable := keyErr == nil && cache.write(identity) == nil
	failure, skipped := verifygate.Run(ctx, steps, o.budget)
	if failure != nil {
		if writable {
			identity.Result = "fail"
			identity.FailureStep = failure.Step.Name
			_ = cache.write(identity)
		}
		if o.json {
			_ = emit("FAIL", failure.Step.Name+": "+failure.Reason)
		}
		return fmt.Errorf("%s: %s\n%s", failure.Step.Name, failure.Reason, failure.Output)
	}
	if len(skipped) > 0 {
		why := skipped[0].Name + ": " + skipped[0].Reason
		if o.json {
			_ = emit("UNVERIFIED", why)
		}
		return fmt.Errorf("verification incomplete: %s", why)
	}
	if writable {
		after, err := changedIdentity(ctx, report)
		if err != nil || identity != after {
			if o.json {
				_ = emit("UNVERIFIED", "verification inputs changed")
			}
			return errors.New("verification inputs changed during execution; rerun")
		}
		identity.PassedAt = time.Now().UTC()
		writable = cache.write(identity) == nil
	}
	if !writable {
		reason += "; result not cached"
	}
	if o.json {
		return emit("PASS", reason)
	}
	fmt.Fprintf(out, "PASS — %d checks (recorded=%t)\n", len(steps), writable)
	return nil
}
