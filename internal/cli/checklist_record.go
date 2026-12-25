package cli

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/design"
	"github.com/insajin/autopus-adk/pkg/learn"
)

var (
	designCause = regexp.MustCompile(`(?i)^(?:design|ux|ui)[:/_.-]`)
	// screenPath is a glob over screens or their parts: by extension, also
	// inside braces, or by directory.
	screenPath = regexp.MustCompile(`(?i)(?:[.{,](?:[jt]sx|vue|svelte|astro|html|css|scss|sass|less|dart|swift)(?:[,}]|$)|(?:^|/)(?:ui|components?|pages|views|screens|styles)/)`)
)

// designCorrections is how often a person corrected a screen for the cause e
// records, e included; 0 when e is no such correction.
func designCorrections(store *learn.Store, root string, e *learn.Escape) int {
	var globs []string
	if cfg := nearestConfig(root); cfg != nil {
		globs = cfg.Design.UIFileGlobs
	}
	onScreen := func(e *learn.Escape) bool {
		return e != nil && e.Source == "user" && (designCause.MatchString(e.Cause) || design.AnyUIRelatedFile(e.WhenPaths, globs) ||
			slices.ContainsFunc(e.WhenPaths, screenPath.MatchString))
	}
	if !onScreen(e) {
		return 0
	}
	entries, _, err := store.ReadTolerant()
	if err != nil {
		return 0
	}
	n := 0
	for _, old := range entries {
		if onScreen(old.Escape) && old.Escape.Cause == e.Cause {
			n++
		}
	}
	return n
}

// newChecklistRecordCmd is the entry of the loop: one escape lesson, a defect
// every existing check passed. It writes the same learning store as the
// hidden `auto learn record --type escape`, so the loop does not depend on a
// command slated for removal.
func newChecklistRecordCmd() *cobra.Command {
	var (
		pattern, specID, evidCmd, source, cause, resolution string
		expected, actual, repro                             string
		files                                               []string
		beforeExit, afterExit                               int
		escape                                              escapeFlags
	)
	cmd := &cobra.Command{
		Use:   "record",
		Short: "Record a defect that every existing check passed (an escape lesson)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts := learn.RecordOpts{
				Expected: expected, Actual: actual, Repro: repro,
				Phase: "checklist", SpecID: specID, Files: files, Pattern: pattern,
				EvidenceCommand: evidCmd, Escape: escape.toEscape(string(learn.EntryTypeEscape)),
			}
			opts.Escape.Source, opts.Escape.Cause = source, cause
			opts.Resolution = resolution
			if cmd.Flags().Changed("expected") || cmd.Flags().Changed("actual") || cmd.Flags().Changed("repro") {
				if strings.TrimSpace(expected) == "" || strings.TrimSpace(actual) == "" {
					return fmt.Errorf("incident evidence requires both --expected and --actual")
				}
			}
			if source != "" && strings.TrimSpace(resolution) == "" {
				return fmt.Errorf("a corrected case requires --resolution")
			}
			if cmd.Flags().Changed("evidence-before-exit") {
				opts.EvidenceBeforeExit = &beforeExit
			}
			if cmd.Flags().Changed("evidence-after-exit") {
				opts.EvidenceAfterExit = &afterExit
			}
			if err := learn.CheckRecordOpts(opts); err != nil {
				return err
			}
			root, err := checklistRoot()
			if err != nil {
				return err
			}
			store, err := learn.NewStore(root)
			if err != nil {
				return fmt.Errorf("open store: %w", err)
			}
			if err := learn.RecordEscape(store, opts); err != nil {
				var fieldErr *learn.FieldError
				if errors.As(err, &fieldErr) {
					return fieldErr
				}
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Recorded escape lesson: %s\nnext: auto checklist propose\n", intakePrintable(pattern))
			if n := designCorrections(store, root, opts.Escape); n >= 2 {
				fmt.Fprintf(cmd.OutOrStdout(), "The user has now made this design correction %d times (cause %s). Show the user one sentence for the `First Principle` "+
					"section of DESIGN.md and add it once they agree: every design session reads that section.\n", n, intakePrintable(cause))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&pattern, "pattern", "", "The defect, in one sentence")
	cmd.Flags().StringVar(&specID, "spec-id", "", "SPEC or intent id the change belonged to")
	cmd.Flags().StringSliceVar(&files, "files", nil, "Repo-relative files the defect was in")
	cmd.Flags().StringVar(&evidCmd, "evidence-command", "", "Repro command; with a failing before and passing after exit it becomes the check's verify command once approved")
	cmd.Flags().IntVar(&beforeExit, "evidence-before-exit", 0, "Exit code of the repro before the fix")
	cmd.Flags().IntVar(&afterExit, "evidence-after-exit", 0, "Exit code of the repro after the fix")
	cmd.Flags().StringVar(&source, "source", "", "Correction source: user, review or ci")
	cmd.Flags().StringVar(&cause, "cause", "", "Shared cause ID, for example test:TestShared")
	cmd.Flags().StringVar(&resolution, "resolution", "", "Verified fix, without raw conversation text")
	cmd.Flags().StringVar(&expected, "expected", "", "Expected behavior of the failing case (pair with --actual)")
	cmd.Flags().StringVar(&actual, "actual", "", "Observed failure (pair with --expected). Corrected cases with --source and --cause can enter eval quarantine after review and CI")
	cmd.Flags().StringVar(&repro, "repro", "", "Optional reproduction steps for the incident, stored as evidence only and never executed")
	escape.register(cmd)
	_ = cmd.MarkFlagRequired("pattern")
	_ = cmd.MarkFlagRequired("missed-by")
	return cmd
}
