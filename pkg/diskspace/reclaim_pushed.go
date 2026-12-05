package diskspace

import (
	"context"
	"strings"
)

// ReasonPushedIdle selects a clean, owned worktree that is not merged but
// whose branch tip equals its remote-tracking tip, idle past the threshold:
// every commit it holds is on the remote already, and the branch is kept.
const ReasonPushedIdle = "pushed_idle"

// remoteTrackingRef returns the remote-tracking ref of a local branch: its
// configured upstream when that is a remote-tracking branch, otherwise
// refs/remotes/origin/<branch> when it exists. It reads only refs already in
// the repository; nothing is fetched.
func remoteTrackingRef(ctx context.Context, run Runner, dir, branch string) string {
	if branch == "" {
		return ""
	}
	out, err := git(ctx, run, dir, "for-each-ref", "--format=%(upstream)", "refs/heads/"+branch)
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			if upstream := strings.TrimSpace(line); strings.HasPrefix(upstream, "refs/remotes/") {
				return upstream
			}
		}
	}
	fallback := "refs/remotes/origin/" + branch
	if refCommit(ctx, run, dir, fallback) != "" {
		return fallback
	}
	return ""
}

// refCommit resolves ref to a commit id, or returns "" when it does not.
func refCommit(ctx context.Context, run Runner, dir, ref string) string {
	out, err := git(ctx, run, dir, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// pushedState reports whether the branch tip head equals its
// remote-tracking tip, and that ref. A detached worktree, or a branch
// without a remote-tracking ref, is not pushed.
func pushedState(ctx context.Context, run Runner, dir, branch, head string) (Tristate, string) {
	ref := remoteTrackingRef(ctx, run, dir, branch)
	if ref == "" || head == "" {
		return False, ""
	}
	if refCommit(ctx, run, dir, ref) != head {
		return False, ""
	}
	return True, ref
}

// stillReachable re-reads, right before removal, what keeps a candidate's
// commits safe once its worktree is gone: HEAD is in the base, or, for a
// candidate selected as pushed, its remote-tracking ref still points at HEAD.
func stillReachable(ctx context.Context, run Runner, c ReclaimCandidate) bool {
	if c.BaseRef != "" {
		if _, err := git(ctx, run, c.Path, "merge-base", "--is-ancestor", "HEAD", c.BaseRef); err == nil {
			return true
		}
	}
	return c.PushedRef != "" && refCommit(ctx, run, c.Path, c.PushedRef) == c.Head
}
