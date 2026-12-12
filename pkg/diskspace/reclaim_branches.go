package diskspace

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Reasons and skips of the branch reclaim.
const (
	// ReasonBranchMerged selects a local branch whose tip is in the default
	// remote branch.
	ReasonBranchMerged = "merged"
	// ReasonBranchPushed selects a local branch whose tip equals its
	// remote-tracking tip.
	ReasonBranchPushed = "pushed"
	// ReasonBranchSquashMerged selects a local branch squash-merged into the
	// default remote branch: its changes are there, its commits are not, so
	// its tip is logged with Restore before it is deleted.
	ReasonBranchSquashMerged = MergeSquash

	SkipBranchCheckedOut = "checked_out"
	SkipBranchDefault    = "default_branch"
	SkipBranchLocalOnly  = "local_commits"
	// SkipBranchSymref keeps a symbolic branch ref: it holds no commit of its
	// own, and deleting through it would delete the branch it names.
	SkipBranchSymref = "symref"
)

// BranchCandidate is a local branch the branch reclaim would delete. Ref is
// what keeps its commits once it is gone: the base or the remote-tracking
// ref.
type BranchCandidate struct {
	Name   string `json:"name"`
	Tip    string `json:"tip"`
	Reason string `json:"reason"`
	Ref    string `json:"ref"`
	// Restore recreates a squash-merged branch after its deletion.
	Restore string `json:"restore,omitempty"`
}

// BranchScan is what a branch reclaim scan selected in one repository.
type BranchScan struct {
	Root       Root              `json:"-"`
	Base       string            `json:"base"`
	Candidates []BranchCandidate `json:"candidates"`
	Skipped    map[string]int    `json:"skipped"`
}

// BranchCounters are what a branch apply did.
type BranchCounters struct {
	Deleted        int      `json:"deleted"`
	SkippedChanged int      `json:"skipped_changed"`
	Failed         int      `json:"failed"`
	Failures       []string `json:"failures,omitempty"`
	// Restores are the restore commands of the deleted squash-merged
	// branches.
	Restores []string `json:"restores,omitempty"`
}

// ScanBranches selects the local branches of the repository holding dir that
// hold no commit found nowhere else: merged into the default remote branch
// (origin/HEAD or origin/main), or with a tip equal to their remote-tracking
// tip; and the ones squash-merged into that branch, whose changes it holds. A branch checked out in any worktree, and the default branch itself,
// are never selected. Only refs already in the repository are read.
func ScanBranches(ctx context.Context, run Runner, dir string) BranchScan {
	scan := BranchScan{Skipped: map[string]int{}}
	out, err := git(ctx, run, dir, "worktree", "list", "--porcelain", "-z")
	if errors.Is(err, exec.ErrNotFound) {
		scan.Root = Root{Reason: ReasonGitUnavailable, Message: "git is not on PATH"}
		return scan
	}
	items := parseWorktreePorcelain(out)
	if err != nil || len(items) == 0 {
		scan.Root = Root{Reason: ReasonNotAGitRepository, Message: "the project is not in a git repository"}
		return scan
	}
	scan.Root = Root{Path: items[0].Path}
	base, baseRef := resolveBase(ctx, run, dir)
	scan.Base = base
	if !remoteBase(base) {
		baseRef = ""
	}
	checkedOut := protectedBranches(ctx, run, items)
	defaults := defaultBranches(ctx, run, dir)
	refs, err := git(ctx, run, dir, "for-each-ref", "--format=%(refname)%00%(objectname)%00%(symref)", "refs/heads")
	if err != nil {
		scan.Root = Root{Reason: ReasonNotAGitRepository, Message: "git for-each-ref failed"}
		return scan
	}
	type branchRef struct{ name, tip, symref string }
	var branches []branchRef
	for _, line := range strings.Split(string(refs), "\n") {
		fields := strings.Split(line, "\x00")
		if len(fields) != 3 {
			continue
		}
		name, isBranch := strings.CutPrefix(fields[0], "refs/heads/")
		if !isBranch || name == "" || fields[1] == "" {
			continue
		}
		branches = append(branches, branchRef{name, fields[1], fields[2]})
		if target, ok := strings.CutPrefix(fields[2], "refs/heads/"); ok {
			// The target of a symbolic branch stays: deleting it would
			// leave the symref dangling.
			checkedOut[target] = true
		}
	}
	for _, b := range branches {
		name, tip := b.name, b.tip
		switch {
		case b.symref != "":
			scan.Skipped[SkipBranchSymref]++
		case checkedOut[name]:
			scan.Skipped[SkipBranchCheckedOut]++
		case defaults[name]:
			scan.Skipped[SkipBranchDefault]++
		default:
			if c, ok := branchVerdict(ctx, run, dir, scan.Root.Path, name, tip, baseRef); ok {
				scan.Candidates = append(scan.Candidates, c)
			} else {
				scan.Skipped[SkipBranchLocalOnly]++
			}
		}
	}
	return scan
}

// branchVerdict selects a branch merged into baseRef, one whose tip equals
// its remote-tracking tip, or, last, one squash-merged into baseRef: a
// pushed branch keeps its commits on the remote, a squash-merged one only
// its changes.
func branchVerdict(ctx context.Context, run Runner, dir, root, name, tip, baseRef string) (BranchCandidate, bool) {
	ancestor := -1
	if baseRef != "" {
		_, err := git(ctx, run, dir, "merge-base", "--is-ancestor", tip, baseRef)
		if ancestor = exitCode(err); ancestor == 0 {
			return BranchCandidate{Name: name, Tip: tip, Reason: ReasonBranchMerged, Ref: baseRef}, true
		}
	}
	if pushed, ref := pushedState(ctx, run, dir, name, tip); pushed == True {
		return BranchCandidate{Name: name, Tip: tip, Reason: ReasonBranchPushed, Ref: ref}, true
	}
	if ancestor == 1 && squashMerged(ctx, run, dir, tip, baseRef) {
		return BranchCandidate{Name: name, Tip: tip, Reason: ReasonBranchSquashMerged, Ref: baseRef,
			Restore: restoreCommand(root, name, tip)}, true
	}
	return BranchCandidate{}, false
}

// protectedBranches names the branches a worktree is using: checked out, or
// held by an in-progress rebase or bisect, during which the worktree lists
// only a detached HEAD. A worktree whose state cannot be read protects
// nothing extra; its checked-out branch still counts.
func protectedBranches(ctx context.Context, run Runner, items []Worktree) map[string]bool {
	out := map[string]bool{}
	for _, item := range items {
		if item.Branch != "" {
			out[item.Branch] = true
		}
		if item.Bare {
			continue
		}
		for _, name := range inProgressBranches(ctx, run, item.Path) {
			out[name] = true
		}
	}
	return out
}

// inProgressFiles are the files git writes in a worktree's git dir while a
// rebase or bisect holds a branch.
var inProgressFiles = []string{"rebase-merge/head-name", "rebase-apply/head-name", "BISECT_START", "rebase-merge/update-refs"}

// inProgressBranches reads the branches an in-progress rebase or bisect of
// the worktree at path will move or check out again.
func inProgressBranches(ctx context.Context, run Runner, path string) []string {
	args := []string{"rev-parse"}
	for _, file := range inProgressFiles {
		args = append(args, "--git-path", file)
	}
	out, err := git(ctx, run, path, args...)
	if err != nil {
		return nil
	}
	var names []string
	for _, file := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if !filepath.IsAbs(file) {
			file = filepath.Join(path, file)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			// head-name and update-refs hold full refs; BISECT_START holds
			// a short branch name or a commit id, harmless as a name.
			names = append(names, strings.TrimPrefix(line, "refs/heads/"))
		}
	}
	return names
}

// defaultBranches names the branches never deleted: main, master, and the
// branch origin/HEAD points at.
func defaultBranches(ctx context.Context, run Runner, dir string) map[string]bool {
	out := map[string]bool{"main": true, "master": true}
	if target, err := git(ctx, run, dir, "symbolic-ref", "-q", "refs/remotes/origin/HEAD"); err == nil {
		if name, ok := strings.CutPrefix(strings.TrimSpace(string(target)), "refs/remotes/origin/"); ok {
			out[name] = true
		}
	}
	return out
}

// ApplyBranches deletes each candidate after re-reading, right before the
// deletion, everything that selected it: the branch is still checked out
// nowhere and its ref still keeps the tip. The deletion is a compare-and-swap
// on the tip (`git update-ref -d <ref> <tip>`), so a branch that moved since
// is kept. Its branch.<name> configuration is then dropped. A squash-merged
// branch is deleted only after record has logged its tip and restore
// command; when record fails it is kept and counted failed.
func ApplyBranches(ctx context.Context, run Runner, scan BranchScan, record func(BranchCandidate) error) BranchCounters {
	var counters BranchCounters
	if !scan.Root.Available() {
		return counters
	}
	dir := scan.Root.Path
	for _, c := range scan.Candidates {
		if !branchStillSafe(ctx, run, dir, c) {
			counters.SkippedChanged++
			continue
		}
		if c.Reason == ReasonBranchSquashMerged {
			if record == nil || record(c) != nil {
				counters.Failed++
				counters.Failures = append(counters.Failures, fmt.Sprintf("branch %s: kept, its restore record could not be logged", c.Name))
				continue
			}
		}
		if _, err := git(ctx, run, dir, "update-ref", "--no-deref", "-d", "refs/heads/"+c.Name, c.Tip); err != nil {
			if refCommit(ctx, run, dir, "refs/heads/"+c.Name) != c.Tip {
				counters.SkippedChanged++
				continue
			}
			counters.Failed++
			counters.Failures = append(counters.Failures, fmt.Sprintf("branch %s: git update-ref exited %d", c.Name, exitCode(err)))
			continue
		}
		_, _ = git(ctx, run, dir, "config", "--remove-section", "branch."+c.Name)
		counters.Deleted++
		if c.Restore != "" {
			counters.Restores = append(counters.Restores, c.Restore)
		}
	}
	return counters
}

func branchStillSafe(ctx context.Context, run Runner, dir string, c BranchCandidate) bool {
	out, err := git(ctx, run, dir, "worktree", "list", "--porcelain", "-z")
	if err != nil || protectedBranches(ctx, run, parseWorktreePorcelain(out))[c.Name] {
		return false
	}
	if _, err := git(ctx, run, dir, "symbolic-ref", "-q", "refs/heads/"+c.Name); err == nil {
		return false
	}
	if refCommit(ctx, run, dir, "refs/heads/"+c.Name) != c.Tip {
		return false
	}
	switch c.Reason {
	case ReasonBranchMerged:
		_, err := git(ctx, run, dir, "merge-base", "--is-ancestor", c.Tip, c.Ref)
		return err == nil
	case ReasonBranchPushed:
		return refCommit(ctx, run, dir, c.Ref) == c.Tip
	case ReasonBranchSquashMerged:
		return inBase(ctx, run, dir, c.Tip, c.Ref, MergeSquash)
	}
	return false
}
