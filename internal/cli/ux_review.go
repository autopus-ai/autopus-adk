package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/uxfirst"
)

// uxStdinIsTerminal decides whether the CLI may approve; tests replace it.
var uxStdinIsTerminal = isStdinTTY

func newUXServeCmd() *cobra.Command {
	var port int
	var wait bool
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "serve <id>",
		Short: "Serve the prototype on 127.0.0.1 with the annotation overlay (Ctrl-C stops it)",
		Long: "Serves .autopus/ux/<id>/proto/ on 127.0.0.1 only, on a random port unless --port is given. HTML pages get an " +
			"annotation overlay injected into the response (the files are never changed): click Annotate, click an element, " +
			"write a note; Approve records approval of every prototype file's sha256. Requests from another host name or " +
			"origin are refused, and writes need the page's per-run token.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, st, err := uxReviewStatus(cmd, args[0])
			if err != nil {
				return err
			}
			if wait && uxSettled(st) {
				return nil
			}
			srv, ln, err := uxfirst.Listen(root, args[0], port)
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()
			if timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, timeout)
				defer cancel()
			}
			hs := &http.Server{Handler: srv, ReadHeaderTimeout: 10 * time.Second}
			done := make(chan error, 1)
			go func() { done <- hs.Serve(ln) }()
			defer func() {
				shut, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_ = hs.Shutdown(shut)
			}()
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "serving %s at %s\n", args[0], srv.URL())
			for {
				select {
				case <-ctx.Done():
					if wait {
						return fmt.Errorf("no review response: %w", ctx.Err())
					}
					return nil
				case err := <-done:
					if errors.Is(err, http.ErrServerClosed) {
						return nil
					}
					return err
				case event := <-srv.Events():
					rec, err := uxfirst.Load(root, args[0])
					if err != nil {
						return err
					}
					printUXStatus(w, []uxfirst.Status{uxfirst.StatusOf(root, rec, uxNow())})
					if event == "note" {
						notes, err := uxfirst.OpenNotes(root, rec.ID)
						if err != nil {
							return err
						}
						for _, n := range notes {
							fmt.Fprintf(w, "note %s on %q: %q\n", n.ID, n.Selector, n.Text)
						}
					}
					if wait {
						return nil
					}
				}
			}
		},
	}
	cmd.Flags().BoolVar(&wait, "wait", false, "Return the current approval or waiver immediately, otherwise stop after the first new note or approval")
	cmd.Flags().IntVar(&port, "port", 0, "Port on 127.0.0.1 (0 picks a free one)")
	cmd.Flags().DurationVar(&timeout, "timeout", 0, "Stop serving after this long (0 runs until Ctrl-C)")
	return cmd
}

func newUXNotesCmd() *cobra.Command {
	var asJSON, resolveAll bool
	var resolve []string
	cmd := &cobra.Command{
		Use:   "notes <id>",
		Short: "Print the open notes a person left on the prototype (or resolve them after revising)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := uxRoot(cmd)
			if err != nil {
				return err
			}
			id := args[0]
			if _, err := uxfirst.Load(root, id); err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if resolveAll || len(resolve) > 0 {
				n, err := uxfirst.Resolve(root, id, resolve, uxNow())
				if err != nil {
					return err
				}
				fmt.Fprintf(w, "resolved %d note(s)\n", n)
				return nil
			}
			uxfirst.ObserveRevision(root, id, uxNow())
			open, err := uxfirst.OpenNotes(root, id)
			if err != nil {
				return err
			}
			if len(open) > 0 {
				uxfirst.MarkNotesRead(root, id) // the next prototype change is one revision
			}
			if asJSON {
				if open == nil {
					open = []uxfirst.Note{}
				}
				return printJSON(w, open)
			}
			if len(open) == 0 {
				fmt.Fprintln(w, "no open notes")
				return nil
			}
			for _, n := range open {
				fmt.Fprintf(w, "[%s] %s\n  element: %s\n", n.ID, n.Text, n.Selector)
				if n.Snippet != "" {
					fmt.Fprintf(w, "  text: %q\n", n.Snippet)
				}
				if n.Page != "" && n.Page != "index.html" {
					fmt.Fprintf(w, "  page: %s\n", n.Page)
				}
			}
			fmt.Fprintf(w, "revise proto/, then `auto ux notes %s --resolve <id>` for each note addressed\n", id)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.Flags().StringSliceVar(&resolve, "resolve", nil, "Mark these note ids resolved")
	cmd.Flags().BoolVar(&resolveAll, "resolve-all", false, "Mark every open note resolved")
	return cmd
}

func uxReviewStatus(cmd *cobra.Command, id string) (string, uxfirst.Status, error) {
	root, err := uxRoot(cmd)
	if err != nil {
		return "", uxfirst.Status{}, err
	}
	rec, err := uxfirst.Load(root, id)
	if err != nil {
		return "", uxfirst.Status{}, err
	}
	st := uxfirst.StatusOf(root, rec, uxNow())
	printUXStatus(cmd.OutOrStdout(), []uxfirst.Status{st})
	return root, st, nil
}

func uxSettled(s uxfirst.Status) bool {
	return s.State == uxfirst.StateApproved || s.State == uxfirst.StateWaived
}

func newUXApproveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "approve <id>",
		Short: "Approve the prototype from an interactive terminal (the browser Approve button is the usual way)",
		Long: "Records approval of every prototype file's sha256. Only a person at an interactive terminal can approve here, " +
			"so an agent running commands non-interactively cannot approve its own prototype. This is a guard rail for a " +
			"cooperative agent, not a security boundary: anything that can write the project can write approval.json.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !uxStdinIsTerminal() {
				return errors.New("approval needs a person: run `auto ux approve` in an interactive terminal, or press Approve in `auto ux serve`")
			}
			root, st, err := uxReviewStatus(cmd, args[0])
			if err != nil {
				return err
			}
			if uxSettled(st) {
				return nil
			}
			if st.Choice == "" {
				fmt.Fprintln(cmd.OutOrStdout(), "  choice: index.html")
			}
			fmt.Fprintf(cmd.OutOrStdout(), "approve %s as it is now (%d open note(s))? [y/N] ", args[0], st.OpenNotes)
			answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
			if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
				return errors.New("not approved")
			}
			a, err := uxfirst.ApproveReview(root, args[0], "terminal", uxNow(), st.Review, "index.html")
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "approved %s: %d prototype file(s) hashed in %s/%s/approval.json\n", a.ID, len(a.Files), uxfirst.Dir, a.ID)
			return nil
		},
	}
}
