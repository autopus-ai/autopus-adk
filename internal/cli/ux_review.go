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
			root, err := uxRoot(cmd)
			if err != nil {
				return err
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
			go func() {
				<-ctx.Done()
				shut, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_ = hs.Shutdown(shut)
			}()
			fmt.Fprintf(cmd.OutOrStdout(), "serving %s at %s\nopen it, leave notes with Annotate, and press Approve when it is right; Ctrl-C stops\n",
				args[0], srv.URL())
			if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	}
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
			root, err := uxRoot(cmd)
			if err != nil {
				return err
			}
			rec, err := uxfirst.Load(root, args[0])
			if err != nil {
				return err
			}
			st := uxfirst.StatusOf(root, rec, uxNow())
			fmt.Fprintf(cmd.OutOrStdout(), "approve %s as it is now (%d open note(s))? [y/N] ", args[0], st.OpenNotes)
			answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
			if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
				return errors.New("not approved")
			}
			a, err := uxfirst.Approve(root, args[0], "terminal", uxNow())
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "approved %s: %d prototype file(s) hashed in %s/%s/approval.json\n", a.ID, len(a.Files), uxfirst.Dir, a.ID)
			return nil
		},
	}
}
