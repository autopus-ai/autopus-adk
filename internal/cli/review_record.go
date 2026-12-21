package cli

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/learn"
)

type reviewRecordOptions struct {
	head, verdict, evidence, reviewer string
	structure, class, cause           string
	resolves                          []string
}

func newReviewRecordCmd() *cobra.Command {
	var opts reviewRecordOptions
	cmd := &cobra.Command{
		Use:   "record",
		Short: "Record the verdict of a change's one independent review against the commit it reviewed",
		Long: "Writes one record per commit into the repository's git common dir (autopus/reviews/<sha>.json), " +
			"seen by every worktree. A pass is refused (exit 3, nothing written) unless the Stop hook's last run in this " +
			"work tree judged exactly the tree of --head and passed; a changes verdict needs no run. " +
			"`auto review check` reads the records before a merge.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runReviewRecord(cmd, opts)
		},
	}
	cmd.Flags().StringVar(&opts.head, "head", "HEAD", "The reviewed commit (any revision git resolves)")
	cmd.Flags().StringVar(&opts.verdict, "verdict", "", "pass or changes")
	cmd.Flags().StringVar(&opts.evidence, "evidence", "", "One line: what the review checked and found")
	cmd.Flags().StringVar(&opts.reviewer, "reviewer", "", "Who reviewed: agent name or model")
	cmd.Flags().StringVar(&opts.structure, "structure", "", "Record a structural failure (fail) with --verdict changes and --cause")
	cmd.Flags().StringVar(&opts.class, "class", "", "Finding class (symptom-fix implies --structure fail)")
	cmd.Flags().StringVar(&opts.cause, "cause", "", "Stable identifier shared by structural failures with the same root cause")
	cmd.Flags().StringSliceVar(&opts.resolves, "resolves-cause", nil, "Cause verified fixed by a passing review (repeatable); describe the verification in --evidence")
	_ = cmd.MarkFlagRequired("verdict")
	_ = cmd.MarkFlagRequired("evidence")
	return cmd
}

func runReviewRecord(cmd *cobra.Command, opts reviewRecordOptions) error {
	if opts.verdict != verdictPass && opts.verdict != verdictChanges {
		return fmt.Errorf("--verdict must be %s or %s, not %q", verdictPass, verdictChanges, opts.verdict)
	}
	evidence := strings.TrimSpace(opts.evidence)
	if evidence == "" || strings.ContainsAny(evidence, "\r\n") {
		return fmt.Errorf("--evidence must be one non-empty line")
	}
	dir, _ := os.Getwd()
	ctx := cmd.Context()
	repo, err := openReviewRepo(ctx, dir)
	if err != nil {
		return err
	}
	head, err := repo.commit(ctx, opts.head)
	if err != nil {
		return err
	}
	tree, err := repo.tree(ctx, head)
	if err != nil {
		return err
	}
	rec := reviewRecord{Head: head, Tree: tree, Verdict: opts.verdict, Evidence: evidence,
		Reviewer: strings.TrimSpace(opts.reviewer), RecordedAt: time.Now().UTC()}
	if opts.verdict == verdictPass {
		last, found := readLastRun(repo.root)
		if refusal := passRefusal(last, found, tree, head); refusal != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), "auto review record: "+refusal)
			return &reviewExit{msg: refusal}
		}
		rec.Verification = &reviewVerification{TreeHash: last.Tree, ContentTree: last.ContentTree, Kind: last.Kind,
			At: last.At, Session: last.Session}
	}
	if err := repo.recordStructure(&rec, opts); err != nil {
		return err
	}
	if err := repo.write(rec); err != nil {
		return fmt.Errorf("write review record: %w", err)
	}
	if rec.Verdict == verdictPass {
		postCIFeedback(ctx, dir, head)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "auto review record: %s recorded for %s\n", rec.Verdict, shortSHA(head))
	return nil
}

// passRefusal says why a pass cannot be recorded for the commit whose tree
// is tree, or "" when the Stop hook's last run judged that tree and passed.
// A run that was not recorded, judged another tree, or did not pass (a
// block, or a budget, baseline or hang result that was never run to a pass)
// is never a pass.
func passRefusal(last lastRun, found bool, tree, head string) string {
	const need = "; `auto verify stop` (the Stop hook) must pass on that tree first: let it run on the change while it " +
		"is uncommitted (it runs nothing on a clean tree), check with `auto verify stop --last`, commit exactly that tree, then record again"
	short := shortSHA(head)
	switch {
	case !found:
		return fmt.Sprintf("pass refused for %s: not_run, no verification run is recorded for this work tree%s", short, need)
	case last.ContentTree != tree:
		return fmt.Sprintf("pass refused for %s: other_tree, the last verification run (%s at %s) judged another tree than %s's%s",
			short, last.Kind, last.At.Format(time.RFC3339), short, need)
	case last.Kind != lastPass:
		return fmt.Sprintf("pass refused for %s: not_passed, the last verification run on this tree ended %s, not pass%s",
			short, last.Kind, need)
	}
	return ""
}

// Preserve findings when a commit is reviewed again. Re-recording a verdict
// must neither double-count the commit nor erase a previous failure.
func (repo reviewRepo) recordStructure(rec *reviewRecord, opts reviewRecordOptions) error {
	previous, _, err := repo.read(rec.Head)
	if err != nil {
		return err
	}
	rec.Failures = previous.Failures
	for _, cause := range opts.resolves {
		if rec.Verdict != verdictPass || !learn.ValidCause(cause) {
			return fmt.Errorf("--resolves-cause requires a pass and a valid cause identifier")
		}
	}
	rec.Resolves = opts.resolves
	tagged, class, cause := harnessfb.StructuralFailure(rec.Evidence)
	if opts.structure != "" && !strings.EqualFold(opts.structure, "fail") {
		return fmt.Errorf("--structure must be fail")
	}
	if !tagged && opts.structure == "" && opts.class != "symptom-fix" {
		if opts.class != "" || opts.cause != "" {
			return fmt.Errorf("specify --structure fail or --class symptom-fix")
		}
		return nil
	}
	if opts.class != "" {
		if !slices.Contains(harnessfb.ClassIDs(), opts.class) || (class != "" && class != opts.class) {
			return fmt.Errorf("invalid or conflicting --class")
		}
		class = opts.class
	}
	if opts.cause != "" {
		if cause != "" && cause != opts.cause {
			return fmt.Errorf("--cause conflicts with evidence")
		}
		cause = opts.cause
	}
	if rec.Verdict != verdictChanges || !learn.ValidCause(cause) {
		return fmt.Errorf("a structural failure requires --verdict changes and a valid --cause")
	}
	for _, f := range rec.Failures {
		if f.Cause == cause {
			return nil
		}
	}
	rec.Failures = append(rec.Failures, reviewFailure{Structure: "fail", Class: class, Cause: cause})
	return nil
}
