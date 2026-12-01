package cli

import (
	"context"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/hostile"
)

func newVerifyHostileCmd() *cobra.Command {
	var (
		flags   reportFlags
		timeout time.Duration
	)
	cmd := &cobra.Command{
		Use:   "hostile",
		Short: "Run the commands this change touched in hostile environments and report results that differ",
		Long: "Finds the cobra commands whose code (or any function they reach) the work tree changed against --base, " +
			"plus the commands verify.hostile.commands declares for matching paths, builds the CLI once and runs each " +
			"touched command with read-only arguments (--help, and --dry-run / --no-record when the command declares them; " +
			"a declared entry's args replace these) in: the normal checkout, a shallow clone, a linked worktree, a path " +
			"through a symlink, PATH without gh and git extensions, an empty HOME, and offline (proxies at a closed port). " +
			"The exit code and the output (paths, timestamps and durations normalized) are compared with the normal " +
			"checkout. Report only: the exit status is 0 whatever differs. Unchanged commands are not run.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runReportCheck(cmd, &flags, func(ctx context.Context, root string) textReport {
				opts := hostileOptions(root)
				opts.Base = flags.base
				if cmd.Flags().Changed("timeout") {
					opts.Timeout = timeout
				}
				if cmd.Flags().Changed("budget") {
					opts.Budget = flags.budget
				}
				return hostile.Run(ctx, opts)
			})
		},
	}
	flags.register(cmd, hostile.DefaultBudget)
	cmd.Flags().DurationVar(&timeout, "timeout", hostile.DefaultTimeout, "Time for one run of one command")
	return cmd
}

// hostileOptions reads verify.hostile from the nearest autopus.yaml.
func hostileOptions(root string) hostile.Options {
	o := hostile.Options{Root: root, Timeout: hostile.DefaultTimeout, Budget: hostile.DefaultBudget}
	cfg := nearestConfig(root)
	if cfg == nil {
		return o
	}
	h := cfg.Verify.Hostile
	o.Main = h.Main
	o.Timeout = config.Duration(h.Timeout, hostile.DefaultTimeout)
	o.Budget = config.Duration(h.Budget, hostile.DefaultBudget)
	for _, c := range h.Commands {
		o.Declared = append(o.Declared, hostile.Declared{Name: c.Name, Args: c.Args, Paths: c.Paths})
	}
	return o
}
