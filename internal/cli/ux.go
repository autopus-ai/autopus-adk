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
		Short: "UX first: references to real product UI before a screen is designed",
		Long: "Designing a new screen, a new flow or a redesign starts with `auto ux start <id> --flow ... --screen <glob>` and " +
			"references to real product UI: `auto ux refs` records each one with a screenshot that opens, what was seen, the " +
			"pattern taken, why, and how it fits the project's design system. Every screen needs " + fmt.Sprint(uxfirst.MinRefs) +
			" of them; past " + fmt.Sprint(uxfirst.MaxRefs) + " a record takes only what a screen still lacks. The Stop hook (auto verify stop) blocks a new or " +
			"largely rewritten screen file that has neither its references nor a waiver (ux.gate: block|warn|off). Results are " +
			"shown to the person as images in the chat. The ux-first skill has the whole procedure.",
		// NoArgs with a RunE makes an unknown subcommand an error; without
		// them cobra prints this help and exits 0.
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newUXStartCmd(), newUXRefsCmd(), newUXStatusCmd(), newUXWaiveCmd())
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
	var flow string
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
			rec, created, err := uxfirst.Start(root, args[0], flow, screens, uxNow())
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			verb := "updated"
			if created {
				verb = "started"
			}
			fmt.Fprintf(w, "UX record %s %s in %s/%s\n", rec.ID, verb, uxfirst.Dir, rec.ID)
			if len(rec.Screens) == 0 {
				fmt.Fprintln(w, "  no --screen globs yet: the record puts every changed UI file in scope until it names its screens")
			}
			fmt.Fprintf(w, "next: look at real product UI (ux-first skill), save a screenshot of each to %s/%s/refs/, and record at least %d per screen (at most %d): "+
				"`auto ux refs %s --screen <glob> --kind product --url ... --screenshot <file> --observed ... --pattern ... --why ... --adaptation ...`\n",
				uxfirst.Dir, rec.ID, uxfirst.MinRefs, uxfirst.MaxRefs, rec.ID)
			fmt.Fprintln(w, "then: build the screen from them with the tokens from `auto design context`, and show its screenshot in the chat")
			return nil
		},
	}
	cmd.Flags().StringVar(&flow, "flow", "", "The user flow this record designs (required for a new record)")
	cmd.Flags().StringArrayVar(&screens, "screen", nil, "Screen file glob the references are for (repeatable; ** matches directories)")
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
			rec, err := uxfirst.Load(root, args[0])
			if err != nil {
				return err
			}
			printUXEvidence(w, uxfirst.StatusOf(root, rec).Evidence, false)
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&ref.Screens, "screen", nil, "Target glob from ux start (repeat for a shared reference)")
	cmd.Flags().StringVar(&ref.Kind, "kind", "text", "Evidence type: product (live UI), docs-ui (product capture in docs) or text (does not count for the gate)")
	cmd.Flags().StringVar(&ref.Observed, "observed", "", "Product screen and state actually seen (product, docs-ui)")
	cmd.Flags().StringVar(&ref.Adaptation, "adaptation", "", "How it is adapted to our design system (product, docs-ui)")
	cmd.Flags().StringVar(&ref.Unavailable, "unavailable", "", "For a text reference: why the UI could not be seen and what was used instead")
	cmd.Flags().StringVar(&ref.URL, "url", "", "Source URL (public page, docs, store listing or a Mobbin screen)")
	cmd.Flags().StringVar(&ref.Pattern, "pattern", "", "The pattern we take from it")
	cmd.Flags().StringVar(&ref.Why, "why", "", "Why it fits this flow")
	cmd.Flags().StringVar(&ref.Screenshot, "screenshot", "", "Screenshot file name under refs/, kept local and not committed (required for product, docs-ui)")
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
		Short: "Let a flow's screens ship without references, with a recorded reason",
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
	cmd.Flags().StringVar(&reason, "reason", "", "Why these screens are designed without references (required)")
	cmd.Flags().StringArrayVar(&screens, "screen", nil, "Screen file glob the waiver covers (default: the record's screens)")
	return cmd
}

func newUXStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status [id]",
		Short: "List UX records with their state and the references each screen has",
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
				out = append(out, uxfirst.StatusOf(root, rec))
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
		fmt.Fprintf(w, "%s  %s  references %d/%d\n", s.ID, s.State, s.Refs, uxfirst.MaxRefs)
		printUXEvidence(w, s.Evidence, true)
		if s.Waiver != "" {
			fmt.Fprintf(w, "  waiver reason: %s\n", s.Waiver)
		}
	}
}

func printUXEvidence(w io.Writer, all []uxfirst.ScreenEvidence, details bool) {
	for _, e := range all {
		fmt.Fprintf(w, "  %s: %d of %d product references\n", e.Screen, e.Product, uxfirst.MinRefs)
		if !details {
			continue
		}
		for _, d := range e.Details {
			fmt.Fprintf(w, "    %s\n", d)
		}
	}
}
