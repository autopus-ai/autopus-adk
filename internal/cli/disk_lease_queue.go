package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/diskspace"
)

// Environment of the disk queue and the duplicate rule.
const (
	// envLeaseAllowDuplicate skips the same-session, same-target refusal.
	envLeaseAllowDuplicate = "AUTOPUS_LEASE_ALLOW_DUPLICATE"
	// envLeaseParentPID is exported to a leased command (the wrapper pid):
	// a lease requested inside it is nested, never a duplicate.
	envLeaseParentPID = "AUTOPUS_LEASE_PARENT_PID"
	// envCargoTargetDir names the build target when set.
	envCargoTargetDir = "CARGO_TARGET_DIR"
)

// leaseSessionEnvs are the variables that name the agent session a
// command runs in, first match wins: Claude Code sets the first in its Bash
// tool, Codex the second. Without one there is no duplicate check; process
// ids cannot tell one session from another.
var leaseSessionEnvs = []string{"CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID"}

// leaseIdentity fills the session, target, and duplicate settings of req.
// The target is CARGO_TARGET_DIR when set, read against the working
// directory as cargo reads it, else the project directory. Symlinks are
// resolved in the part of the path that exists, so a target the first
// build has not created yet matches the same target once it exists. A
// request made inside a leased command is never a duplicate: the outer
// lease already passed the check, and its build starts the nested ones.
func leaseIdentity(getenv func(string) string, projectDir string, req *leaseRequest) error {
	for _, key := range leaseSessionEnvs {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			req.session = v
			break
		}
	}
	target := projectDir
	if v := strings.TrimSpace(getenv(envCargoTargetDir)); v != "" {
		target = v
		if !filepath.IsAbs(target) {
			cwd, err := leaseGetwd()
			if err != nil {
				return fmt.Errorf("cannot resolve %s: %w", envCargoTargetDir, err)
			}
			target = filepath.Join(cwd, target)
		}
	}
	req.target = resolveExisting(filepath.Clean(target))
	req.allowDuplicate, _ = strconv.ParseBool(strings.TrimSpace(getenv(envLeaseAllowDuplicate)))
	if strings.TrimSpace(getenv(envLeaseParentPID)) != "" {
		req.allowDuplicate = true
	}
	return nil
}

// leaseGetwd is the working directory; tests replace it.
var leaseGetwd = os.Getwd

// resolveExisting resolves symlinks in the deepest existing ancestor of an
// absolute path and appends the rest unchanged.
func resolveExisting(path string) string {
	rest := ""
	for dir := path; ; dir = filepath.Dir(dir) {
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(resolved, rest)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return path
		}
		rest = filepath.Join(filepath.Base(dir), rest)
	}
}

// exitCodeLeaseDuplicate is the status of a duplicate refusal: the command
// did not run, distinct from a usage failure (1) and a wait that ran out (3).
const exitCodeLeaseDuplicate = 4

// leaseDuplicateFailure reports a duplicate refusal with exit 4, or returns
// nil when err is not one.
func leaseDuplicateFailure(cmd *cobra.Command, err error) error {
	var dup *diskspace.DuplicateLeaseError
	if !errors.As(err, &dup) {
		return nil
	}
	return diskFail(cmd, false, exitCodeLeaseDuplicate, "", "disk lease: "+err.Error()+
		"; the command did not run: wait for that lease to finish, or set "+envLeaseAllowDuplicate+"=1 to queue another", nil)
}

// reportDiskQueue prints the request's place in the disk queue when it
// changes, so a waiter can see it moving.
func reportDiskQueue(cmd *cobra.Command, req leaseRequest, a diskspace.Admission, last *int) {
	// A waiter held only by CPU slots or the CPU queue is not waiting for
	// disk; its place in the disk queue would mislead.
	if req.need <= 0 || a.DiskWaiting == *last || (a.DiskWaiting == 0 && !a.DiskShort && !a.CountLimited) {
		return
	}
	*last = a.DiskWaiting
	fmt.Fprintln(cmd.ErrOrStderr(), terminalSafe(fmt.Sprintf(
		"disk lease: %s waiting at position %d in the disk queue (%d ahead)",
		req.label, a.DiskWaiting+1, a.DiskWaiting)))
}

// diskAheadText is the ", N disk waiters ahead" part of a refusal, or "".
func diskAheadText(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf(", %d disk waiters ahead", n)
}

// shortSession is the first 8 characters of a session id, enough to tell
// sessions apart in a status line.
func shortSession(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

// leaseOwnerText is the "; session …, target …" tail of a status line, or "".
func leaseOwnerText(info diskspace.LeaseInfo) string {
	var parts []string
	if info.Session != "" {
		parts = append(parts, "session "+shortSession(info.Session))
	}
	if info.Target != "" {
		parts = append(parts, "target "+diskspace.DisplayPath(info.Target))
	}
	if len(parts) == 0 {
		return ""
	}
	return "; " + strings.Join(parts, ", ")
}

// diskWaiterLine is the status line of a disk-only waiter.
func diskWaiterLine(n int, waiter diskspace.LeaseInfo, diskPos int) string {
	return fmt.Sprintf("lease waiter %d: %s GiB disk for %s (pid %d, disk queue %d, waiting %s)%s", n,
		diskspace.GiBString(waiter.NeedBytes), waiter.Label, waiter.PID, diskPos,
		diskNow().Sub(waiter.Started).Round(time.Second), leaseOwnerText(waiter))
}
