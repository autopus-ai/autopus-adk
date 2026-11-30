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
	var copies []string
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
			"the work tree's decisions alone. AUTOPUS_REPLAY_TREE is base or head for the driver, which runs in the project " +
			"directory of each tree. A Go driver can live outside the repository (`go run /tmp/driver.go` in the module " +
			"resolves its imports) unless it imports an internal package: then pass it with --copy and run " +
			"`go run ./" + replayCopyDir + "`; the copy is removed after the run.",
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
			rel, err := filepath.Rel(root, dir)
			if err != nil || strings.HasPrefix(rel, "..") {
				rel = "."
			}
			inputs, source, err := replayInputs(input)
			if err != nil {
				return err
			}
			if len(inputs) == 0 {
				return fmt.Errorf("no inputs in %s", source)
			}
			cleanup, err := placeCopies(copies, filepath.Join(root, rel))
			if err != nil {
				return err
			}
			defer cleanup()
			head, err := replay.Run(ctx, filepath.Join(root, rel), driver, "head", inputs)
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
				if _, err = placeCopies(copies, filepath.Join(tree, rel)); err != nil {
					return err
				}
				old, err = replay.Run(ctx, filepath.Join(tree, rel), driver, "base", inputs)
				var count *replay.CountError
				var late *replay.TimeoutError
				if errors.As(err, &late) {
					return fmt.Errorf("%w: raise --timeout (the base tree builds from cold)", err)
				}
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
	cmd.Flags().StringVar(&projectDir, "project-dir", ".", "Directory the driver runs in, in both trees (default: the current one)")
	cmd.Flags().StringArrayVar(&copies, "copy", nil, "File copied into "+replayCopyDir+"/ of the project directory in both trees for the run (a driver that imports internal packages)")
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
	cmds, truncated, err := replay.BashCommands(home)
	source := "this machine's Claude Code Bash commands"
	if truncated {
		source += fmt.Sprintf(" (the newest sessions only: capped at %d)", len(cmds))
	}
	return cmds, source, err
}

// replayBase is the commit to compare with: the one given, else the
// merge-base with the default remote branch, else HEAD.
func replayBase(ctx context.Context, root, base string) (string, string) {
	if base != "" {
		return base, "--base"
	}
	for _, remote := range []string{"origin/HEAD", "origin/main", "origin/master"} {
		if exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--verify", "-q", remote+"^{commit}").Run() != nil {
			continue
		}
		out, err := exec.CommandContext(ctx, "git", "-C", root, "merge-base", "HEAD", remote).Output()
		if err == nil {
			return strings.TrimSpace(string(out)), "merge-base with " + remote
		}
		// A shallow clone has no merge-base: the remote branch's tip is the
		// nearest stand-in, named as such.
		return remote, "tip of " + remote + ": no merge-base (a shallow clone?); pass --base for an exact one"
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

// replayCopyDir is where --copy files go in each tree for the run.
const replayCopyDir = "autopus_replay_driver"

// placeCopies puts the --copy files into dir/replayCopyDir and returns the
// removal of that directory; it refuses to touch one that already exists.
func placeCopies(files []string, dir string) (func(), error) {
	if len(files) == 0 {
		return func() {}, nil
	}
	dst := filepath.Join(dir, replayCopyDir)
	if _, err := os.Stat(dst); err == nil {
		return nil, fmt.Errorf("%s already exists; remove it or run from another directory", dst)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dst) }
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			cleanup()
			return nil, fmt.Errorf("--copy %s: %w", f, err)
		}
		if err := os.WriteFile(filepath.Join(dst, filepath.Base(f)), data, 0o644); err != nil {
			cleanup()
			return nil, err
		}
	}
	return cleanup, nil
}
