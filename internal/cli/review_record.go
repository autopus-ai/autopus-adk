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
	head, verdict, evidence, reviewer          string
	structure, class, cause, testFirstEvidence string
	resolves                                   []string
}

func newReviewRecordCmd() *cobra.Command {
	var opts reviewRecordOptions
	cmd := &cobra.Command{
		Use:   "record",
		Short: "Record the verdict of a change's one independent review against the commit it reviewed",
		Long: "Writes one record per commit into the repository's git common dir (autopus/reviews/<sha>.json), " +
			"seen by every worktree. A pass is refused (exit 3, nothing written) unless the Stop hook's last run in this " +
			"work tree judged exactly the tree of --head and passed, or the only gap is a reviewable test-first replay with explicit --test-first-evidence. A changes verdict needs no run. " +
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
	cmd.Flags().StringVar(&opts.testFirstEvidence, "test-first-evidence", "", "One line explaining manual test-first verification for an explicit Node skip, missing named export or tests already passing before the change")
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
	manual := strings.TrimSpace(opts.testFirstEvidence)
	if cmd.Flags().Changed("test-first-evidence") && (opts.verdict != verdictPass || !validTestFirstEvidence(manual) || strings.ContainsAny(opts.testFirstEvidence, "\r\n")) {
		return fmt.Errorf("--test-first-evidence requires --verdict pass and a non-empty single-line reason")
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
		if refusal := passRefusal(last, found, tree, head, manual); refusal != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), "auto review record: "+refusal)
			return &reviewExit{msg: refusal}
		}
		rec.Verification = &reviewVerification{TreeHash: last.Tree, ContentTree: last.ContentTree, Kind: last.Kind,
			At: last.At, Session: last.Session, TestFirstGap: last.TestFirstGap, TestFirstEvidence: manual}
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

const testFirstHint = "After independent verification, use auto review record --verdict pass --evidence <review> --test-first-evidence <reason> for this test-first gap."

func validTestFirstEvidence(reason string) bool {
	return strings.TrimSpace(reason) != "" && !strings.ContainsAny(reason, "\r\n") && terminalSafe(reason) == reason
}

// Record and check use the same closed set of verdicts. Never infer
// eligibility from runner output or a legacy partial result.
func reviewableGap(kind, gap string) bool {
	return (kind == lastPartial && gap == gapNodeReplay) ||
		((kind == lastTestFirst || kind == lastPartial) && gap == gapPassedBefore)
}

func passRefusal(last lastRun, found bool, tree, head, manual string) string {
	const need = "; `auto verify stop` (the Stop hook) must pass on that tree first: let it run on the change while it " +
		"is uncommitted (it runs nothing on a clean tree), check with `auto verify stop --last`, commit exactly that tree, then record again"
	short := shortSHA(head)
	switch {
	case !found:
		return fmt.Sprintf("pass refused for %s: not_run, no verification run is recorded for this work tree%s", short, need)
	case last.ContentTree != tree:
		return fmt.Sprintf("pass refused for %s: other_tree, the last verification run (%s at %s) judged another tree than %s's%s",
			short, last.Kind, last.At.Format(time.RFC3339), short, need)
	case reviewableGap(last.Kind, last.TestFirstGap):
		if !validTestFirstEvidence(manual) {
			return fmt.Sprintf("pass refused for %s: not_passed, %s. %s", short, last.TestFirstGap, testFirstHint)
		}
	case last.Kind != lastPass || last.TestFirstGap != "":
		return fmt.Sprintf("pass refused for %s: not_passed, the last verification run on this tree ended %s (%s)%s",
			short, last.Kind, clip(terminalSafe(firstLine(last.Result)), 400), need)
	case manual != "":
		return "--test-first-evidence is only accepted for a recorded test-first gap"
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
