package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// unreviewedMerge finds a branch merged by one of commits that brought
// product code without a passing review of its own; nil when there is none.
// A merge of the base, or of the remote's default branch, brings in code
// reviewed for that line.
func unreviewedMerge(cmd *cobra.Command, repo reviewRepo, commits []string, base string) (*reviewCheckResult, error) {
	ctx := cmd.Context()
	mainline, err := reviewBase(cmd, repo, "")
	if err != nil {
		mainline = base // no remote default branch to compare with
	}
	for _, sha := range commits {
		line, err := reviewGit(ctx, repo.root, "rev-list", "--parents", "-n", "1", sha, "--")
		if err != nil {
			return nil, err
		}
		parents := strings.Fields(line)
		if len(parents) < 3 {
			continue
		}
		for _, tip := range parents[2:] {
			if repo.contains(ctx, base, tip) || repo.contains(ctx, mainline, tip) {
				continue
			}
			from, err := reviewGit(ctx, repo.root, "merge-base", parents[1], tip)
			if err != nil {
				from = base // unrelated histories: judged from the base
			}
			// A branch that updated itself from the base after it split is
			// measured without what the base brought.
			if behind, err := reviewGit(ctx, repo.root, "merge-base", base, tip); err == nil {
				if repo.contains(ctx, behind, from) {
					from = behind
				}
			}
			if b := verifygate.BehaviorBetween(ctx, repo.root, from, tip); b.None() {
				continue
			}
			res, err := reviewCheck(cmd, repo.root, tip, from)
			if err != nil {
				return nil, err
			}
			if res.Reason == "no_review" {
				// Every branch this line merged has its review by now; a
				// line of merges alone (a main branch) adds nothing else.
				own, err := reviewGit(ctx, repo.root, "rev-list", "--first-parent", "--no-merges", "-n", "1", from+".."+tip, "--")
				if err != nil {
					return nil, err
				}
				if own == "" && !repo.mergesHoldCode(ctx, from, tip) {
					continue
				}
			}
			if !res.OK {
				res.Message = fmt.Sprintf("%s merged %s, which has no passing review of its own: %s", shortSHA(sha), shortSHA(tip), res.Message)
				return &res, nil
			}
		}
	}
	return nil, nil
}

// mergesHoldCode reports a merge on tip's own line since from whose result
// is not what git makes of its parents: code written in the merge itself.
func (r reviewRepo) mergesHoldCode(ctx context.Context, from, tip string) bool {
	merges, err := reviewGit(ctx, r.root, "rev-list", "--first-parent", "--parents", from+".."+tip, "--")
	if err != nil {
		return true
	}
	for _, line := range strings.Split(merges, "\n") {
		commits := strings.Fields(line)
		if len(commits) == 0 {
			continue
		}
		if len(commits) != 3 {
			return true // an octopus merge cannot be made again this way
		}
		tree, err := reviewGit(ctx, r.root, "merge-tree", "--write-tree", "--no-messages", commits[1], commits[2])
		if err != nil {
			return true // a conflict someone resolved
		}
		if b := verifygate.BehaviorBetween(ctx, r.root, firstLine(tree), commits[0]); !b.None() {
			return true
		}
	}
	return false
}

// contains reports whether sha is in rev's history.
func (r reviewRepo) contains(ctx context.Context, rev, sha string) bool {
	_, err := reviewGit(ctx, r.root, "merge-base", "--is-ancestor", sha, rev)
	return err == nil
}
