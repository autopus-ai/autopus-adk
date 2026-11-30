package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/replay"
)

func newQAReplayCmd() *cobra.Command {
	var driver, input, base, projectDir string
	var copies []string
	var allProjects bool
	var groups, samples, transitions int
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
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP) // a signal ends the drivers and cleans up
			defer stop()
			if timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, timeout)
				defer cancel()
			}
			dir, err := filepath.Abs(projectDir)
			if err != nil {
				return err
			}
			if real, err := filepath.EvalSymlinks(dir); err == nil {
				dir = real // /tmp and the like: the repository's path, for the relative project dir
			}
			root := worktreeTop(ctx, dir)
			rel, err := filepath.Rel(root, dir)
			if err != nil || strings.HasPrefix(rel, "..") {
				rel = "."
			}
			ref, how, err := replayBase(ctx, root, base)
			if err != nil {
				return err
			}
			inputs, source, err := replayInputs(ctx, input, root, allProjects)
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
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "auto qa replay: %d inputs from %s; base %s (%s)\n", len(inputs), source, shortRef(ctx, root, ref), how)
			o := replay.Options{Groups: groups, Samples: samples, Transitions: transitions, Shell: input == ""}
			tree, err := replay.ExtractTree(ctx, root, ref)
			if err != nil {
				return fmt.Errorf("the base %s could not be extracted: %w", ref, err)
			}
			defer func() { _ = os.RemoveAll(tree) }()
			var old []string
			if _, err = placeCopies(copies, filepath.Join(tree, rel)); err != nil {
				return err
			}
			old, err = replay.Run(ctx, filepath.Join(tree, rel), driver, "base", inputs)
			var count *replay.CountError
			var late *replay.TimeoutError
			if errors.As(err, &late) {
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					return fmt.Errorf("%w: raise --timeout (the base tree builds from cold)", err)
				}
				return err // a signal
			}
			if errors.As(err, &count) {
				// It ran but its decisions cannot be matched to the inputs.
				return fmt.Errorf("the driver at the base: %w", err)
			}
			if err == nil {
				fmt.Fprint(w, replay.Diff(inputs, old, head, o))
				return nil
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
	cmd.Flags().IntVar(&transitions, "transitions", 8, "Transitions (or decisions) shown; the rest are counted")
	cmd.Flags().BoolVar(&allProjects, "all-projects", false, "Read the Bash commands of every project's sessions, not only this repository's")
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Minute, "Time limit for both driver runs")
	return cmd
}

func replayInputs(ctx context.Context, input, root string, all bool) ([]string, string, error) {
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
	source := "this repository's Claude Code Bash commands"
	var keep func(string) bool
	if all {
		source = "every project's Claude Code Bash commands"
	} else {
		trees := repoTrees(ctx, root)
		keep = func(cwd string) bool {
			for _, t := range trees {
				if cwd == t || strings.HasPrefix(cwd, t+string(filepath.Separator)) {
					return true
				}
			}
			return false
		}
	}
	cmds, truncated, err := replay.BashCommands(home, keep)
	if truncated {
		source += fmt.Sprintf(" (the newest sessions only: capped at %d)", len(cmds))
	}
	return cmds, source, err
}

// repoTrees are the repository's working trees (main and linked), whose
// sessions' commands are this project's inputs.
func repoTrees(ctx context.Context, root string) []string {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "worktree", "list", "--porcelain").Output()
	trees := []string{root}
	if err != nil {
		return trees
	}
	for _, line := range strings.Split(string(out), "\n") {
		if p, ok := strings.CutPrefix(line, "worktree "); ok {
			if real, err := filepath.EvalSymlinks(p); err == nil {
				trees = append(trees, real)
			}
			trees = append(trees, p)
		}
	}
	return trees
}

// replayBase is the commit to compare with: the one given (checked to
// be a commit), else the merge-base with the default remote branch, else
// with a local main or master, else HEAD; how says which.
func replayBase(ctx context.Context, root, base string) (string, string, error) {
	isCommit := func(ref string) bool {
		return exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--verify", "-q", "--end-of-options", ref+"^{commit}").Run() == nil
	}
	if base != "" {
		if !isCommit(base) {
			return "", "", fmt.Errorf("--base %s is not a commit of this repository", base)
		}
		return base, "--base", nil
	}
	// origin/HEAD first (develop in a git-flow repository), skipped when it
	// names this branch or its upstream (a clone of a local repository
	// points it at whatever branch that one had checked out) or already
	// holds HEAD; then main or master.
	name := func(ref string) string {
		out, _ := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--abbrev-ref", ref).Output()
		return strings.TrimSpace(string(out))
	}
	head, _ := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "HEAD").Output()
	own := map[string]bool{name("HEAD"): true, name("@{upstream}"): true, "origin/" + name("HEAD"): true}
	// Only a local origin (a clone of a directory) points origin/HEAD at a
	// branch it happened to have checked out; a real remote's names its
	// default branch, right even when this is that branch (develop).
	local := originIsLocal(ctx, root)
	for _, ref := range []string{"origin/HEAD", "origin/main", "origin/master", "main", "master"} {
		if !isCommit(ref) || (local && ref == "origin/HEAD" && own[name(ref)]) {
			continue
		}
		out, err := exec.CommandContext(ctx, "git", "-C", root, "merge-base", "HEAD", ref).Output()
		if err == nil && local && ref == "origin/HEAD" && strings.TrimSpace(string(out)) == strings.TrimSpace(string(head)) {
			continue // it holds this branch: not where it branched from
		}
		if err == nil {
			return strings.TrimSpace(string(out)), "merge-base with " + ref, nil
		}
		// A shallow clone has no merge-base: the branch's tip is the nearest
		// stand-in, named as such.
		return ref, "tip of " + ref + ": no merge-base (a shallow clone?); pass --base for an exact one", nil
	}
	return "HEAD", "HEAD: no default remote or main branch", nil
}

func shortRef(ctx context.Context, root, ref string) string {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--short", ref).Output()
	if err != nil {
		return ref
	}
	return strings.TrimSpace(string(out))
}

// replayCopyDir is where --copy files go in each tree for the run.
// The leading underscore keeps `./...` patterns (go vet, go test) out of it.
const replayCopyDir = "_autopus_replay_driver"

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

// originIsLocal reports an origin that is a directory on this machine.
func originIsLocal(ctx context.Context, root string) bool {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "remote", "get-url", "origin").Output()
	if err != nil {
		return false
	}
	u := strings.TrimSpace(string(out))
	if strings.HasPrefix(u, "/") || strings.HasPrefix(u, "./") || strings.HasPrefix(u, "../") || strings.HasPrefix(u, "file://") {
		return true
	}
	info, err := os.Stat(u)
	return err == nil && info.IsDir()
}
