package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// reviewCheckResult is what `auto review check` decided and why.
type reviewCheckResult struct {
	TestFirstEvidence string `json:"test_first_evidence,omitempty"`
	OK                bool   `json:"ok"`
	Reason            string `json:"reason,omitempty"` // no_review, changes, unverified, grown, unmeasured, repeated_cause, unreviewed_merge
	Message           string `json:"message"`
	Head              string `json:"head"`
	Base              string `json:"base"`
	ReviewedCommit    string `json:"reviewed_commit,omitempty"`
	Verdict           string `json:"verdict,omitempty"`
	Evidence          string `json:"evidence,omitempty"`
	Reviewer          string `json:"reviewer,omitempty"`
	Cause             string `json:"cause,omitempty"`
	LinesSince        int    `json:"code_lines_since_review"`
	Limit             int    `json:"limit"`
}

func newReviewCheckCmd() *cobra.Command {
	var head, base string
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check before a merge that the head's change had its review and passed",
		Long: "Exit 0 when the newest review record on base..head (head itself or its nearest reviewed ancestor) is a pass " +
			"and the product code changed since that commit, counted as the Stop hook counts it, is below the size of a " +
			"full verification round. Exit 3 names why not: no review recorded, a changes verdict, or grown since the " +
			"reviewed commit. Repeated structural causes on distinct first-parent commits also block until a verified pass explicitly resolves them. A branch merged into head after its last reviewed commit needs its own passing review; on an integration branch run it before each merge too: --head <branch> --base <integration branch>. Exit 1 on a usage or git failure. Run it after CI and before `gh pr merge`. On a reviewed GitHub HEAD, starts background CI observation and only proposes lessons after checks pass unless AUTOPUS_HARNESS_FEEDBACK=off.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runReviewCheck(cmd, head, base, jsonOut)
		},
	}
	cmd.Flags().StringVar(&head, "head", "HEAD", "The commit to be merged")
	cmd.Flags().StringVar(&base, "base", "", "The merge target (default origin/main, else origin/HEAD)")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output as JSON")
	return cmd
}

func runReviewCheck(cmd *cobra.Command, headRev, baseRev string, jsonOut bool) error {
	dir, _ := os.Getwd()
	res, err := reviewCheck(cmd, dir, headRev, baseRev)
	if err != nil {
		return err
	}
	if jsonOut {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			return err
		}
	} else {
		fmt.Fprintln(cmd.OutOrStdout(), "auto review check: "+res.Message)
	}
	if !res.OK {
		return &reviewExit{msg: res.Message}
	}
	postCIFeedback(cmd.Context(), dir, res.Head)
	return nil
}

func reviewCheck(cmd *cobra.Command, dir, headRev, baseRev string) (reviewCheckResult, error) {
	ctx := cmd.Context()
	repo, err := openReviewRepo(ctx, dir)
	if err != nil {
		return reviewCheckResult{}, err
	}
	head, err := repo.commit(ctx, headRev)
	if err != nil {
		return reviewCheckResult{}, err
	}
	base, err := reviewBase(cmd, repo, baseRev)
	if err != nil {
		return reviewCheckResult{}, err
	}
	res := reviewCheckResult{Head: head, Base: base, Limit: followupFullLines}
	// The branch's own line only: a merge brings in commits reviewed (or not)
	// for another change, and their records say nothing about this one.
	path, err := reviewGit(ctx, repo.root, "rev-list", "--first-parent", base+".."+head, "--")
	if err != nil {
		return reviewCheckResult{}, err
	}
	commits := strings.Fields(path)
	if len(commits) == 0 {
		commits = []string{head} // head is already in base: only its own record counts
	}
	// Newest first. A verified resolution retires only findings at or
	// before that commit, never a fresh regression above it.
	var newest reviewRecord
	var pending []string // the commits above the newest reviewed one
	seen := make(map[string]string)
	resolved := make(map[string]bool)
	for _, sha := range commits {
		rec, found, err := repo.read(sha)
		if err != nil {
			return reviewCheckResult{}, err
		}
		if !found {
			if newest.Head == "" {
				pending = append(pending, sha)
			}
			continue
		}
		if newest.Head == "" {
			newest = rec
		}
		if len(rec.Resolves) > 0 && verifiedReviewPass(cmd, repo, rec) {
			for _, cause := range rec.Resolves {
				resolved[cause] = true
			}
		}
		for _, failure := range rec.Failures {
			if resolved[failure.Cause] {
				continue
			}
			if later := seen[failure.Cause]; later != "" && later != sha {
				res.ReviewedCommit, res.Verdict, res.Evidence, res.Reviewer = newest.Head, newest.Verdict, newest.Evidence, newest.Reviewer
				res.Reason, res.Cause = "repeated_cause", failure.Cause
				res.Message = fmt.Sprintf("structural cause %s recurred on %s and %s; verify the fix across entry points, then record a pass with --resolves-cause %s", res.Cause, shortSHA(sha), shortSHA(later), res.Cause)
				return res, nil
			}
			seen[failure.Cause] = sha
		}
	}
	if newest.Verdict != verdictChanges {
		merged, err := unreviewedMerge(cmd, repo, pending, base)
		if err != nil {
			return reviewCheckResult{}, err
		}
		if merged != nil {
			res.Reason, res.Message = "unreviewed_merge", merged.Message
			return res, nil
		}
	}
	if newest.Head != "" {
		return judgeReviewed(cmd, repo, res, newest), nil
	}
	res.Reason = "no_review"
	res.Message = fmt.Sprintf("no review recorded for %s or any commit in %s..%s; run the one independent review, then "+
		"`auto review record --head <commit> --verdict pass|changes --evidence \"...\"`", shortSHA(head), shortSHA(base), shortSHA(head))
	return res, nil
}

func verifiedReviewPass(cmd *cobra.Command, repo reviewRepo, rec reviewRecord) bool {
	v := rec.Verification
	if rec.Verdict != verdictPass || v == nil {
		return false
	}
	automatic := v.Kind == lastPass && v.TestFirstGap == "" && v.TestFirstEvidence == ""
	if !automatic && !(reviewableGap(v.Kind, v.TestFirstGap) && validTestFirstEvidence(v.TestFirstEvidence)) {
		return false
	}
	tree, err := repo.tree(cmd.Context(), rec.Head)
	return err == nil && rec.Tree == tree && rec.Verification.ContentTree == tree
}

// judgeReviewed decides on the newest record found on the path.
func judgeReviewed(cmd *cobra.Command, repo reviewRepo, res reviewCheckResult, rec reviewRecord) reviewCheckResult {
	res.ReviewedCommit, res.Verdict, res.Evidence, res.Reviewer = rec.Head, rec.Verdict, rec.Evidence, rec.Reviewer
	short := shortSHA(rec.Head)
	if rec.Verdict != verdictPass {
		res.Reason = "changes"
		res.Message = fmt.Sprintf("the last review, of %s, asked for changes: %s", short, rec.Evidence)
		return res
	}
	if !verifiedReviewPass(cmd, repo, rec) {
		res.Reason = "unverified"
		res.Message = fmt.Sprintf("the pass recorded for %s does not name a verification run on its tree; record it again "+
			"with `auto review record`", short)
		return res
	}
	if rec.Head != res.Head {
		b := verifygate.Behavior{Unmeasured: true}
		if reviewed, ok := reviewedOnBase(cmd, repo, rec.Head, res.Head, res.Base); ok {
			b = verifygate.BehaviorBetween(cmd.Context(), repo.root, reviewed, res.Head)
		}
		res.LinesSince = b.Lines
		if b.Unmeasured {
			res.Reason = "unmeasured"
			res.Message = fmt.Sprintf("git could not measure the change from reviewed commit %s to %s", short, shortSHA(res.Head))
			return res
		}
		if b.Lines >= followupFullLines {
			res.Reason = "grown"
			res.Message = fmt.Sprintf("grown by %d code lines since reviewed commit %s (limit %d); review the change again and record it",
				b.Lines, short, followupFullLines)
			return res
		}
	}
	res.OK = true
	res.Message = fmt.Sprintf("pass: reviewed commit %s, %d code lines since (limit %d)", short, res.LinesSince, followupFullLines)
	if reason := rec.Verification.TestFirstEvidence; reason != "" {
		res.TestFirstEvidence = reason
		res.Message += "; manual test-first evidence: " + reason
	}
	return res
}

// reviewedOnBase is the tree of the reviewed commit with the base that head
// contains merged in, so code a branch update brings from the base is not
// counted as growth since the review: only what the branch itself added
// after the reviewed commit is. false when git cannot merge them cleanly.
func reviewedOnBase(cmd *cobra.Command, repo reviewRepo, reviewed, head, base string) (string, bool) {
	mb, err := reviewGit(cmd.Context(), repo.root, "merge-base", head, base)
	if err != nil {
		return "", false
	}
	tree, err := reviewGit(cmd.Context(), repo.root, "merge-tree", "--write-tree", "--no-messages", reviewed, mb)
	if err != nil {
		return "", false
	}
	return strings.SplitN(tree, "\n", 2)[0], true
}

// reviewBase resolves --base, or origin/main, else origin/HEAD.
func reviewBase(cmd *cobra.Command, repo reviewRepo, baseRev string) (string, error) {
	if baseRev != "" {
		return repo.commit(cmd.Context(), baseRev)
	}
	for _, rev := range []string{"origin/main", "origin/HEAD"} {
		if sha, err := repo.commit(cmd.Context(), rev); err == nil {
			return sha, nil
		}
	}
	return "", fmt.Errorf("neither origin/main nor origin/HEAD resolves; pass --base")
}
