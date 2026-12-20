package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/insajin/autopus-adk/pkg/impact"
)

func (o impactOptions) find(ctx context.Context, out io.Writer, query string) error {
	repos, err := o.repositories(ctx)
	if err != nil {
		return err
	}
	projects, err := impact.Find(ctx, repos, query)
	if err != nil {
		return err
	}
	if o.json {
		return json.NewEncoder(out).Encode(struct {
			Projects []impact.Discovery `json:"projects"`
		}{projects})
	}
	for _, p := range projects {
		fmt.Fprintf(out, "[%s] Git index and role registry\n", intakePrintable(p.Path))
		for _, owner := range p.Owners {
			label := "Owner"
			if owner.Draft {
				label = "Draft"
			}
			fmt.Fprintf(out, "  %s: %s -> %s\n", label, intakePrintable(owner.Role), intakePrintable(owner.Path))
		}
		for _, group := range []struct {
			label     string
			locations []impact.DiscoveryLocation
		}{
			{"Definition", p.Definitions}, {"Reference", p.References}, {"Test", p.Tests},
		} {
			for _, loc := range group.locations {
				fmt.Fprintf(out, "  %s: %s:%d%s\n", group.label, intakePrintable(loc.File), loc.Line, strings.TrimRight(" "+loc.Symbol, " "))
			}
		}
		if p.Truncated {
			fmt.Fprintln(out, "  Results truncated. Narrow the query.")
		} else if len(p.Owners)+len(p.Definitions) == 0 {
			if len(p.References)+len(p.Tests) == 0 {
				fmt.Fprintln(out, "  No matches in the index or role registry.")
			} else {
				fmt.Fprintln(out, "  No matching definition or owner in this project.")
			}
		}
	}
	return nil
}
