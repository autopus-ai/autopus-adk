package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/impact"
	"github.com/insajin/autopus-adk/pkg/redproof"
)

var testLayers = []string{"unit", "repository", "integration", "http", "process", "e2e"}

type planProbe struct {
	Case    string           `json:"case"`
	Verdict redproof.Verdict `json:"verdict"`
	Reason  string           `json:"reason"`
}
type regressionAdvice struct {
	Query      string                     `json:"query"`
	Layer      string                     `json:"layer"`
	Candidates []impact.DiscoveryLocation `json:"candidates"`
	Truncated  bool                       `json:"truncated"`
	Probes     []planProbe                `json:"probes"`
	Decision   string                     `json:"decision"`
	Reuse      string                     `json:"reuse,omitempty"`
	Overlap    []string                   `json:"overlap_candidates"`
}

type regressionPlan struct {
	layer string
	cases []string
	probe redproof.Options
	json  bool
}

func newVerifyTestPlanCmd() *cobra.Command {
	var o regressionPlan
	cmd := &cobra.Command{
		Use:   "test-plan <symbol-or-behavior>",
		Short: "Find existing tests before writing a regression and optionally prove which catch a fault",
		Long: `Search the Git index for literal test references. Select the narrowest layer
that can observe the contract with --layer. Text matches are leads only.
For Go, compare explicit candidates on the working tree and on the same
deliberately broken product overlay. Only a failure with --expect counts.
Recommendations apply to the selected cases and never remove tests.`,
		Example: `  auto verify test-plan Allows --layer unit
  auto verify test-plan Allows --layer unit --case unit:./rules:TestAllows --case http:./api:TestReject --overlay rules/check.go=/tmp/broken.go --expect "invalid role"`,
		Args: cobra.ExactArgs(1), SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			plan, err := o.evaluate(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if o.json {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(plan)
			}
			plan.print(cmd.OutOrStdout())
			return nil
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&o.layer, "layer", "", "Lowest layer that can observe this contract: "+strings.Join(testLayers, ", "))
	flags.StringArrayVar(&o.cases, "case", nil, "Go candidate as layer:./package:TestName (repeatable)")
	flags.StringArrayVar(&o.probe.Overlays, "overlay", nil, "Source file=broken copy, as for verify red")
	flags.StringVar(&o.probe.Expect, "expect", "", "Expected assertion failure phrase")
	flags.StringVar(&o.probe.Tags, "tags", "", "Go build tags")
	flags.DurationVar(&o.probe.Timeout, "timeout", time.Minute, "Time per Go invocation")
	flags.BoolVar(&o.json, "json", false, "Print structured test recommendations")
	cmd.MarkFlagsRequiredTogether("case", "overlay", "expect")
	return cmd
}

func validPlanPackage(pkg string) bool {
	if pkg == "." {
		return true
	}
	rel, ok := strings.CutPrefix(pkg, "./")
	return ok && rel != "." && rel != ".." && !strings.HasPrefix(rel, "../") &&
		!path.IsAbs(rel) && path.Clean(rel) == rel && !strings.ContainsAny(rel, "\\ \t\r\n")
}

func (o regressionPlan) evaluate(ctx context.Context, q string) (regressionAdvice, error) {
	plan := regressionAdvice{Query: q, Layer: o.layer, Probes: []planProbe{}, Overlap: []string{}, Decision: "inspect"}
	if !slices.Contains(testLayers, o.layer) || o.probe.Timeout <= 0 {
		return plan, errors.New("choose a valid --layer and a positive --timeout")
	}
	repos, err := (impactOptions{dir: "."}).repositories(ctx)
	if err != nil {
		return plan, err
	}
	found, err := impact.Find(ctx, repos, q)
	if err != nil {
		return plan, err
	}
	plan.Candidates, plan.Truncated = found[0].Tests, found[0].Truncated
	if len(o.cases) == 0 {
		if len(plan.Candidates) == 0 && !plan.Truncated {
			plan.Decision = "add"
		}
		return plan, nil
	}
	o.probe.Dir = "."
	seen := map[string]bool{}
	var proven []string
	uncertain := false
	for _, item := range o.cases {
		layer, rest, _ := strings.Cut(item, ":")
		pkg, test, ok := strings.Cut(rest, ":")
		if !ok || !slices.Contains(testLayers, layer) || !validPlanPackage(pkg) {
			return plan, errors.New("--case requires layer:./package:TestName or layer:.:TestName")
		}
		if seen[rest] {
			return plan, errors.New("a test can only be listed once")
		}
		seen[rest] = true
		o.probe.Package, o.probe.Test = pkg, test
		result, err := redproof.Check(ctx, o.probe)
		if err != nil {
			return plan, err
		}
		plan.Probes = append(plan.Probes, planProbe{item, result.Verdict, result.Reason})
		switch result.Verdict {
		case redproof.Proven:
			proven = append(proven, item)
		case redproof.Survived:
		default:
			uncertain = true
		}
	}
	switch {
	case len(proven) > 0:
		// The declared contract determines the preferred layer. Where that
		// layer has no proof, report the narrowest observed detection.
		rank := func(item string) int {
			level, _, _ := strings.Cut(item, ":")
			if level == o.layer {
				return -1
			}
			return slices.Index(testLayers, level)
		}
		slices.SortStableFunc(proven, func(a, b string) int { return rank(a) - rank(b) })
		plan.Decision, plan.Reuse, plan.Overlap = "reuse", proven[0], proven[1:]
	case uncertain:
		plan.Decision = "unverified"
	default:
		plan.Decision = "add"
	}
	return plan, nil
}

func (p regressionAdvice) print(w io.Writer) {
	for _, c := range p.Candidates {
		fmt.Fprintf(w, "candidate %s:%d %s\n", terminalSafe(c.File), c.Line, terminalSafe(c.Symbol))
	}
	if p.Truncated {
		fmt.Fprintln(w, "Search truncated. Narrow the query before deciding.")
	}
	for _, c := range p.Probes {
		fmt.Fprintf(w, "%s %s %s\n", terminalSafe(c.Case), c.Verdict, terminalSafe(c.Reason))
	}
	switch p.Decision {
	case "add":
		fmt.Fprintf(w, "Add one %s regression if no indirect test covers this behavior. No match in the checked scope.\n", p.Layer)
	case "reuse":
		fmt.Fprintf(w, "Reuse %s. No new test needed for this fault.\n", terminalSafe(p.Reuse))
	case "inspect":
		fmt.Fprintf(w, "Inspect existing coverage before adding a %s regression. Use --case, --overlay and --expect to check Go tests.\n", p.Layer)
	case "unverified":
		fmt.Fprintln(w, "Unverified. Resolve the inconclusive comparisons before adding a test.")
	}
	for _, item := range p.Overlap {
		fmt.Fprintf(w, "Overlap candidate %s also caught this fault. Preserve any distinct contract.\n", terminalSafe(item))
	}
}
