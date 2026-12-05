package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// updateAllowBehindFlag lets `auto update` write into a checkout that is
// behind its upstream.
const updateAllowBehindFlag = "allow-behind"

// updateBehindInCI reports whether the process runs in CI, where the
// checkout is the pipeline's to manage and the behind check is skipped.
var updateBehindInCI = func() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CI"))) {
	case "", "0", "false", "no":
		return false
	}
	return true
}

// updateBehind is a checkout behind its upstream.
type updateBehind struct {
	Branch, Upstream string
	Ahead, Behind    int
}

// detectUpdateBehind reports whether the branch checked out at dir is behind
// its upstream, from the remote-tracking refs already in the repository:
// nothing is fetched. A directory outside git, a detached HEAD, a branch
// without an upstream, or any git failure is not behind, so update proceeds
// there as before. A shallow clone is compared like any other checkout, but
// its ahead count is dropped: commits cut off by the grafts would show as
// local ones.
func detectUpdateBehind(ctx context.Context, dir string) (updateBehind, bool) {
	upstream, err := updateGit(ctx, dir, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
	if err != nil || upstream == "" {
		return updateBehind{}, false
	}
	branch, err := updateGit(ctx, dir, "symbolic-ref", "-q", "--short", "HEAD")
	if err != nil {
		return updateBehind{}, false
	}
	counts, err := updateGit(ctx, dir, "rev-list", "--left-right", "--count", "HEAD...@{upstream}")
	if err != nil {
		return updateBehind{}, false
	}
	fields := strings.Fields(counts)
	if len(fields) != 2 {
		return updateBehind{}, false
	}
	ahead, errA := strconv.Atoi(fields[0])
	behind, errB := strconv.Atoi(fields[1])
	if errA != nil || errB != nil || behind == 0 {
		return updateBehind{}, false
	}
	if shallow, _ := updateGit(ctx, dir, "rev-parse", "--is-shallow-repository"); shallow == "true" {
		ahead = 0
	}
	return updateBehind{Branch: branch, Upstream: upstream, Ahead: ahead, Behind: behind}, true
}

// updateGit runs a read-only git query in dir and returns its trimmed
// standard output. Optional locks are off, so not even the index is touched.
func updateGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-optional-locks", "-C", dir}, args...)...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(stdout.String()), nil
}

// guardUpdateBehind refuses an update that would write harness files into a
// checkout behind its upstream: the result could not be committed on top of
// the upstream without a merge nobody asked for. --allow-behind and CI skip
// the check.
func guardUpdateBehind(cmd *cobra.Command, dir string) error {
	if updateAllowBehind(cmd) || updateBehindInCI() {
		return nil
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	state, behind := detectUpdateBehind(ctx, dir)
	if !behind {
		return nil
	}
	diverged := ""
	if state.Ahead > 0 {
		diverged = fmt.Sprintf(" and %d ahead of it", state.Ahead)
	}
	return fmt.Errorf("auto update: branch %s is %d commit(s) behind %s%s (from refs already fetched); "+
		"harness files written here could not be committed on top of it. Pull first (git pull), or run update on a fresh "+
		"branch from %s; pass --%s to write anyway",
		state.Branch, state.Behind, state.Upstream, diverged, state.Upstream, updateAllowBehindFlag)
}

// requireUpdatableProject is requireHarnessProject plus, for an update that
// writes, the behind-upstream guard.
func requireUpdatableProject(cmd *cobra.Command, dir string, preview bool) error {
	if err := requireHarnessProject(dir); err != nil || preview {
		return err
	}
	return guardUpdateBehind(cmd, dir)
}

// registerUpdateWriteFlags registers the REA flags and --allow-behind.
func registerUpdateWriteFlags(cmd *cobra.Command, reaOn, reaOff *bool) {
	cmd.Flags().Bool(updateAllowBehindFlag, false, "현재 브랜치가 upstream보다 뒤처져 있어도 하네스 파일을 쓴다")
	registerReaFlags(cmd, reaOn, reaOff)
}

// preflightWorkspaceTargetBehind checks a workspace target against its
// upstream before its preflight, so no repository is written while another
// would be refused.
func preflightWorkspaceTargetBehind(ctx context.Context, cmd *cobra.Command, target workspaceUpdateTarget, statusLine string) error {
	if err := guardUpdateBehind(cmd, target.AbsPath); err != nil {
		return err
	}
	return preflightWorkspaceUpdateTarget(ctx, cmd, target, statusLine)
}

// appendAllowBehind passes --allow-behind on to a nested update.
func appendAllowBehind(parent *cobra.Command, args []string) []string {
	if updateAllowBehind(parent) {
		return append(args, "--"+updateAllowBehindFlag)
	}
	return args
}

func updateAllowBehind(cmd *cobra.Command) bool {
	flag := cmd.Flags().Lookup(updateAllowBehindFlag)
	return flag != nil && flag.Value.String() == "true"
}
