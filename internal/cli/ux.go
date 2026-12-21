package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/uxfirst"
)

// uxNow is the clock the ux commands read; tests replace it.
var uxNow = time.Now

func newUXCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ux",
		Short: "UX first: research, an HTML prototype and a person's approval before a new screen is built",
		Long: "A new screen or user flow starts with `auto ux start <id> --flow ... --screen <glob>`, at most " +
			fmt.Sprint(uxfirst.MaxRefs) + " references (`auto ux refs`), one prototype in .autopus/ux/<id>/proto/index.html " +
			"(plus at most " + fmt.Sprint(uxfirst.MaxVariants) + " variants) built with the project's design tokens, and a " +
			"review in the browser (`auto ux serve`): the person leaves notes on elements and presses Approve. The agent " +
			"reads open notes with `auto ux notes`. The Stop hook (auto verify stop) blocks a new screen file that no " +
			"valid approval or waiver covers (ux.gate: block|warn|off). The ux-first skill has the whole procedure.",
	}
	cmd.AddCommand(newUXStartCmd(), newUXRefsCmd(), newUXServeCmd(), newUXNotesCmd(), newUXApproveCmd(),
		newUXStatusCmd(), newUXWaiveCmd())
	return cmd
}

// uxRoot is the project root the records live under: the work tree top.
func uxRoot(cmd *cobra.Command) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return worktreeTop(cmd.Context(), cwd), nil
}

func newUXStartCmd() *cobra.Command {
	var flow, choice string
	var screens []string
	cmd := &cobra.Command{
		Use:   "start <id>",
		Short: "Start (or update) a UX record for a new screen or flow",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := uxRoot(cmd)
			if err != nil {
				return err
			}
			var proposed *string
			if cmd.Flags().Changed("choice") {
				proposed = &choice
			}
			rec, created, err := uxfirst.StartWithChoice(root, args[0], flow, screens, uxNow(), proposed)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			verb := "updated"
			if created {
				verb = "started"
			}
			fmt.Fprintf(w, "UX record %s %s in %s/%s\n", rec.ID, verb, uxfirst.Dir, rec.ID)
			if proposed != nil && !created {
				printUXStatus(w, []uxfirst.Status{uxfirst.StatusOf(root, rec, uxNow())})
				return nil
			}
			if len(rec.Screens) == 0 {
				fmt.Fprintln(w, "  no --screen globs yet: the record puts every changed UI file in scope until it names its screens")
			}
			fmt.Fprintf(w, "next: research at most %d references (ux-first skill) and record each with `auto ux refs %s --screen <glob> --url ... --pattern ... --why ...`\n",
				uxfirst.MaxRefs, rec.ID)
			fmt.Fprintf(w, "then: write proto/index.html with the tokens from `auto design context`, and run `auto ux serve %s` for review\n", rec.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&choice, "choice", "", "Propose a variant or combination for review (empty restores the viewed page). Never grants approval")
	cmd.Flags().StringVar(&flow, "flow", "", "The user flow this record designs (required for a new record)")
	cmd.Flags().StringArrayVar(&screens, "screen", nil, "Screen file glob the approval will cover (repeatable; ** matches directories)")
	return cmd
}

func newUXRefsCmd() *cobra.Command {
	var ref uxfirst.Ref
	cmd := &cobra.Command{
		Use:   "refs <id>",
		Short: "Record a reference (with --url, --pattern, --why) or list them",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := uxRoot(cmd)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if ref.URL == "" && ref.Pattern == "" && ref.Why == "" {
				if _, err := uxfirst.Load(root, args[0]); err != nil {
					return err
				}
				refs, err := uxfirst.Refs(root, args[0])
				if err != nil {
					return err
				}
				printRefs(w, refs)
				return nil
			}
			ref.At = uxNow().UTC()
			n, err := uxfirst.AddRef(root, args[0], ref)
			if err != nil {
				return err
			}
			fmt.Fprintf(w, "reference %d/%d recorded in %s/%s/brief.md\n", n, uxfirst.MaxRefs, uxfirst.Dir, args[0])
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&ref.Screens, "screen", nil, "Target glob from ux start (repeat for a shared reference)")
	cmd.Flags().StringVar(&ref.Kind, "kind", "text", "Evidence type: product (live UI), docs-ui (embedded product capture) or text")
	cmd.Flags().StringVar(&ref.Observed, "observed", "", "Product screen and state actually seen")
	cmd.Flags().StringVar(&ref.Adaptation, "adaptation", "", "How the design fits the local design system")
	cmd.Flags().StringVar(&ref.Unavailable, "unavailable", "", "Why the UI was unavailable and what alternative was used")
	cmd.Flags().StringVar(&ref.URL, "url", "", "Source URL (public page, docs, store listing or a Mobbin screen)")
	cmd.Flags().StringVar(&ref.Pattern, "pattern", "", "The pattern we take from it")
	cmd.Flags().StringVar(&ref.Why, "why", "", "Why it fits this flow")
	cmd.Flags().StringVar(&ref.Screenshot, "screenshot", "", "Screenshot file name under refs/ (kept local, not committed)")
	cmd.Flags().StringVar(&ref.Source, "source", "", "Where it was found: mobbin, web")
	return cmd
}

func printRefs(w io.Writer, refs []uxfirst.Ref) {
	if len(refs) == 0 {
		fmt.Fprintln(w, "no references yet")
		return
	}
	for i, r := range refs {
		fmt.Fprintf(w, "%d. %s\n   pattern: %s\n   why: %s\n", i+1, r.URL, r.Pattern, r.Why)
	}
}

func newUXWaiveCmd() *cobra.Command {
	var reason string
	var screens []string
	cmd := &cobra.Command{
		Use:   "waive <id>",
		Short: "Let a flow's screens ship without an approved prototype, with a recorded reason",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := uxRoot(cmd)
			if err != nil {
				return err
			}
			wv, err := uxfirst.Waive(root, args[0], reason, screens, uxNow())
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "waived %s for %s: %s\n(recorded in %s/%s/waiver.json and counted in auto harness metrics)\n",
				wv.ID, strings.Join(wv.Screens, ", "), wv.Reason, uxfirst.Dir, wv.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&reason, "reason", "", "Why these screens need no prototype review (required)")
	cmd.Flags().StringArrayVar(&screens, "screen", nil, "Screen file glob the waiver covers (default: the record's screens)")
	return cmd
}

func newUXStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status [id]",
		Short: "List UX records with their state, references, variants and open notes",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := uxRoot(cmd)
			if err != nil {
				return err
			}
			recs := uxfirst.List(root)
			if len(args) == 1 {
				rec, err := uxfirst.Load(root, args[0])
				if err != nil {
					return err
				}
				recs = []uxfirst.Record{rec}
			}
			out := make([]uxfirst.Status, 0, len(recs))
			for _, rec := range recs {
				out = append(out, uxfirst.StatusOf(root, rec, uxNow()))
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), out)
			}
			printUXStatus(cmd.OutOrStdout(), out)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func printUXStatus(w io.Writer, all []uxfirst.Status) {
	if len(all) == 0 {
		fmt.Fprintln(w, "no UX records: start one with `auto ux start <id> --flow ...`")
		return
	}
	for _, s := range all {
		fmt.Fprintf(w, "%s  %s  references %d/%d, variants %d/%d, open notes %d\n", s.ID, s.State,
			s.Refs, uxfirst.MaxRefs, s.Variants, uxfirst.MaxVariants, s.OpenNotes)
		if len(s.Screens) > 0 {
			fmt.Fprintf(w, "  screens: %s\n", strings.Join(s.Screens, ", "))
		}
		for _, e := range s.Evidence {
			prefix := "  "
			if e.State != "observed" {
				prefix += "warning: "
			}
			fmt.Fprintf(w, "%s%s: %s\n", prefix, e.Screen, e.State)
			for _, detail := range e.Details {
				fmt.Fprintf(w, "    %s\n", detail)
			}
		}
		if s.Choice != "" {
			fmt.Fprintf(w, "  choice: %q\n", s.Choice)
		}
		if s.Problem != "" {
			fmt.Fprintf(w, "  %s\n", s.Problem)
		}
		if s.Waiver != "" {
			fmt.Fprintf(w, "  waiver reason: %s\n", s.Waiver)
		}
	}
}
