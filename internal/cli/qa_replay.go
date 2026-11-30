package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/replay"
)

func newQAReplayCmd() *cobra.Command {
	var driver, input, base, projectDir string
	var groups, samples int
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "replay",
		Short: "Run a change's decisions over real inputs and show how they differ from the base commit",
		Long: "Runs --driver, a shell command that reads one JSON string input per line on stdin and prints one decision " +
			"per input on stdout, in the same order, over real inputs: by default the distinct Bash commands Claude Code " +
			"sessions on this machine ran (~/.claude/projects), or the lines of --input. It runs once in the work tree and " +
			"once in the files of the base commit (--base; default: the merge-base with the default remote branch), " +
			"extracted to a temporary directory so the repository is untouched, and prints the inputs whose decision " +
			"changed, by transition and first word, with examples. A driver that fails at the base (a new function) gives " +
			"the work tree's decisions alone. AUTOPUS_REPLAY_TREE is base or head for the driver. A Go driver can live " +
			"outside the repository: `go run /tmp/driver.go` in the module resolves its imports.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(driver) == "" {
				return errors.New("--driver is required: a command that reads one JSON string per line and prints one decision per line")
			}
			ctx := cmd.Context()
			if timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, timeout)
				defer cancel()
			}
			dir, err := filepath.Abs(projectDir)
			if err != nil {
				return err
			}
			root := worktreeTop(ctx, dir)
			inputs, source, err := replayInputs(input)
			if err != nil {
				return err
			}
			if len(inputs) == 0 {
				return fmt.Errorf("no inputs in %s", source)
			}
			head, err := replay.Run(ctx, root, driver, "head", inputs)
			if err != nil {
				return fmt.Errorf("the driver failed in the work tree: %w", err)
			}
			ref, how := replayBase(ctx, root, base)
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "auto qa replay: %d inputs from %s; base %s (%s)\n", len(inputs), source, shortRef(ctx, root, ref), how)
			o := replay.Options{Groups: groups, Samples: samples}
			tree, err := replay.ExtractTree(ctx, root, ref)
			if err == nil {
				defer func() { _ = os.RemoveAll(tree) }()
				var old []string
				old, err = replay.Run(ctx, tree, driver, "base", inputs)
				var count *replay.CountError
				if errors.As(err, &count) {
					// It ran but its decisions cannot be matched to the inputs.
					return fmt.Errorf("the driver at the base: %w", err)
				}
				if err == nil {
					fmt.Fprint(w, replay.Diff(inputs, old, head, o))
					return nil
				}
			}
			fmt.Fprintf(w, "base: the driver could not run at the base (%v), so there is nothing to compare; this tree's decisions follow\n", err)
			fmt.Fprint(w, replay.Distribution(inputs, head, o))
			return nil
		},
	}
	cmd.Flags().StringVar(&driver, "driver", "", "Command that reads one JSON string input per line and prints one decision per line")
	cmd.Flags().StringVar(&input, "input", "", "File with one input per line (default: Bash commands from this machine's Claude Code sessions)")
	cmd.Flags().StringVar(&base, "base", "", "Commit to compare with (default: merge-base with the default remote branch)")
	cmd.Flags().StringVar(&projectDir, "project-dir", ".", "Project directory")
	cmd.Flags().IntVar(&groups, "groups", 5, "First-word groups shown per transition")
	cmd.Flags().IntVar(&samples, "samples", 2, "Examples shown per group")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Minute, "Time limit for both driver runs")
	return cmd
}

func replayInputs(input string) ([]string, string, error) {
	if input != "" {
		lines, err := replay.Lines(input)
		if err != nil {
			return nil, input, fmt.Errorf("cannot read %s: %w", input, err)
		}
		return lines, input, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, "", err
	}
	cmds, err := replay.BashCommands(home)
	return cmds, "this machine's Claude Code Bash commands", err
}

// replayBase is the commit to compare with: the one given, else the
// merge-base with the default remote branch, else HEAD.
func replayBase(ctx context.Context, root, base string) (string, string) {
	if base != "" {
		return base, "--base"
	}
	for _, remote := range []string{"origin/HEAD", "origin/main", "origin/master"} {
		out, err := exec.CommandContext(ctx, "git", "-C", root, "merge-base", "HEAD", remote).Output()
		if err == nil {
			return strings.TrimSpace(string(out)), "merge-base with " + remote
		}
	}
	return "HEAD", "HEAD: no default remote branch"
}

func shortRef(ctx context.Context, root, ref string) string {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--short", ref).Output()
	if err != nil {
		return ref
	}
	return strings.TrimSpace(string(out))
}
