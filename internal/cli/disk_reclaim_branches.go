package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/diskspace"
)

// diskBranchData is the JSON data of `auto disk reclaim --branches`.
type diskBranchData struct {
	Run        string                      `json:"run"`
	Base       string                      `json:"base"`
	Candidates []diskspace.BranchCandidate `json:"candidates"`
	Skipped    map[string]int              `json:"skipped"`
	Result     *diskspace.BranchCounters   `json:"result,omitempty"`
}

const diskReclaimBranchesHelp = "\n\nBranches (--branches, instead of everything above): a local branch whose tip is in the default " +
	"remote branch (origin/HEAD or origin/main), or equals its remote-tracking tip (its upstream, or origin/<name>), holds " +
	"no commit found nowhere else and is listed; --apply deletes it with a compare-and-swap on its tip. The current branch, a " +
	"branch checked out in any worktree, and main, master, and the branch origin/HEAD names are never deleted. Only refs " +
	"already in the repository are read: nothing is fetched.\n\n" +
	"A branch squash-merged into the default remote branch is listed too, with reason squash_merged: its tip is not an " +
	"ancestor of that branch, it changed something since their merge base, and `git merge-tree --write-tree` of it into " +
	"that branch merges without a conflict to exactly that branch's tree, so merging it would change nothing (the trees " +
	"merge-tree writes go to a temporary object directory; merge drivers from attributes or merge.default are not used, " +
	"and a repository with .git/info/attributes never qualifies). Its commits are not in the default branch, so before " +
	"deleting it --apply logs its tip and restore command (`git -C <repo> branch -- <name> <tip>`) to `auto disk log` and " +
	"prints the command; a branch whose record cannot be logged is kept."

// runDiskReclaimBranches lists, and with --apply deletes, the local branches
// that hold no unique commit.
func runDiskReclaimBranches(cmd *cobra.Command, dc diskContext, jsonMode, apply bool) error {
	ctx := cmd.Context()
	scan := diskspace.ScanBranches(ctx, diskRunner, dc.projectDir)
	data := diskBranchData{Run: "dry-run", Base: scan.Base, Candidates: scan.Candidates, Skipped: scan.Skipped}
	if data.Candidates == nil {
		data.Candidates = []diskspace.BranchCandidate{}
	}
	if !scan.Root.Available() {
		return diskFail(cmd, jsonMode, 1, "disk_reclaim_branches_unavailable", "disk reclaim --branches: "+scan.Root.Message, data)
	}
	if apply {
		data.Run = "apply"
		result := diskspace.ApplyBranches(ctx, diskRunner, scan, recordBranchRestore)
		data.Result = &result
	}
	if !jsonMode {
		writeBranchText(cmd.OutOrStdout(), data)
	}
	switch {
	case data.Result != nil && data.Result.Failed > 0:
		return diskFail(cmd, jsonMode, 1, "disk_reclaim_failed", strings.Join(data.Result.Failures, "; "), data)
	case jsonMode:
		return writeJSONResult(cmd, jsonStatusOK, data, nil, nil)
	}
	return nil
}

func writeBranchText(w io.Writer, d diskBranchData) {
	fmt.Fprintf(w, "disk reclaim --branches: run=%s base=%s branches=%d\n", d.Run, d.Base, len(d.Candidates))
	for _, c := range d.Candidates {
		line := fmt.Sprintf("  branch %s reason=%s ref=%s tip=%s", c.Name, c.Reason, c.Ref, shortSHA(c.Tip))
		if c.Restore != "" {
			line += " restore: " + pasteable(c.Restore)
		}
		fmt.Fprintln(w, terminalSafe(line))
	}
	if line := skipLine(d.Skipped); line != "" {
		fmt.Fprintf(w, "  kept branch: %s\n", line)
	}
	if d.Result == nil {
		fmt.Fprintln(w, "disk reclaim --branches: dry-run; pass --apply to delete")
		return
	}
	r := d.Result
	fmt.Fprintf(w, "disk reclaim --branches: deleted=%d skipped_changed=%d failed=%d\n", r.Deleted, r.SkippedChanged, r.Failed)
	for _, restore := range r.Restores {
		fmt.Fprintln(w, terminalSafe("  restore with: "+pasteable(restore)))
	}
}

// pasteable returns a restore command the terminal shows unchanged, or a
// pointer to the JSON output when escaping would change what is pasted.
func pasteable(command string) string {
	if terminalSafe(command) != command {
		return "(the name has characters the terminal escapes; take the command from --json)"
	}
	return command
}

// recordBranchRestore logs a squash-merged branch's tip and restore command
// before its deletion; an error keeps the branch.
func recordBranchRestore(c diskspace.BranchCandidate) error {
	state, err := openDiskState()
	if err != nil {
		return err
	}
	return diskspace.AppendEvent(state, diskspace.Event{Time: diskNow().UTC(), Kind: diskspace.EventBranchSquashDeleted, Count: 1,
		Message: fmt.Sprintf("deleting squash-merged branch %s at %s (into %s); restore: %s", c.Name, c.Tip, c.Ref, c.Restore)})
}

func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
