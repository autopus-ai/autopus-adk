package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/impact"
	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

type impactOptions struct {
	dir, base       string
	workspace, json bool
}

func (o *impactOptions) flags(c *cobra.Command) {
	f := c.Flags()
	f.StringVar(&o.dir, "dir", ".", "Git project or workspace root")
	f.StringVar(&o.base, "base", "", "Compare against a Git ref including untracked files (default HEAD)")
	f.BoolVar(&o.workspace, "workspace", false, "Include configured workspace repositories and their consumers")
	f.BoolVar(&o.json, "json", false, "Emit JSON")
}

type impactReport struct {
	Projects  []impact.Project `json:"projects"`
	Steps     []verifyPlanStep `json:"steps"`
	uncovered []string
}

func newImpactCmd() *cobra.Command {
	var o impactOptions
	var query string
	cmd := &cobra.Command{Use: "impact", Short: "Trace changed files to dependent packages, contracts and checks", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("find") {
				return o.find(cmd.Context(), cmd.OutOrStdout(), query)
			}
			report, _, err := o.collect(cmd.Context())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if o.json {
				return json.NewEncoder(out).Encode(report)
			}
			report.print(out)
			return nil
		}}
	o.flags(cmd)
	cmd.Flags().StringVar(&query, "find", "", "Before editing, find role owners and candidate definitions, references and tests in indexed sources (case-insensitive literal, 24 per group and 4 MiB of Git output per repository)")
	cmd.MarkFlagsMutuallyExclusive("find", "base")
	return cmd
}

func (o impactOptions) repositories(ctx context.Context) ([]setup.RepoComponent, error) {
	if o.workspace {
		repos, err := setup.ConfiguredWorkspaceRepositories(o.dir)
		if err == nil && len(repos) == 0 {
			return nil, errors.New("workspace contains no Git repositories")
		}
		return repos, err
	}
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel")
	cmd.Dir = o.dir
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("not a Git repository: %s: %w", o.dir, err)
	}
	repo, err := setup.ScanRepoComponent(strings.TrimSuffix(string(data), "\n"))
	if err != nil {
		return nil, err
	}
	repo.Path = "."
	return []setup.RepoComponent{*repo}, nil
}

func (o impactOptions) collect(ctx context.Context) (impactReport, []verifygate.Step, error) {
	r := impactReport{Steps: []verifyPlanStep{}}
	repos, err := o.repositories(ctx)
	if err != nil {
		return r, nil, err
	}
	r.Projects, err = impact.Analyze(ctx, repos, o.base)
	if err != nil {
		return r, nil, err
	}
	var steps []verifygate.Step
	for _, p := range r.Projects {
		projectSteps := p.Steps()
		if (len(p.Affected) > 0 || p.Full) && len(projectSteps) == 0 {
			r.uncovered = append(r.uncovered, p.Path)
		}
		for _, s := range projectSteps {
			if s.GoTestJSON {
				s.Argv = append([]string{"go", "test", "-count=1"}, s.Argv[2:]...)
			}

			steps = append(steps, s)
			r.Steps = append(r.Steps, verifyPlanStep{Name: s.Name, Scope: planScope(s), Dir: s.Dir, Argv: s.Argv, Run: readableCommand(s)})
		}
	}
	return r, steps, nil
}

func (r impactReport) print(out io.Writer) {
	for _, p := range r.Projects {
		fmt.Fprintf(out, "[%s] %d changed, %d affected\n", p.Path, len(p.Changed), len(p.Affected))
		for _, group := range []struct {
			title string
			paths []string
		}{
			{"Changed", p.Changed}, {"Go packages", p.GoPackages}, {"TS/JS modules", p.TSModules}, {"API", p.API}, {"Database", p.Database}, {"Generated", p.Generated}, {"Full verification", p.Reasons},
		} {
			if len(group.paths) > 0 {
				fmt.Fprintf(out, "  %s: %s\n", group.title, strings.Join(group.paths, ", "))
			}
		}
	}
	for _, s := range r.Steps {
		fmt.Fprintf(out, "  [%s] %s\n", s.Dir, s.Run)
	}
	if len(r.Steps) == 0 {
		fmt.Fprintln(out, "No matching automated checks.")
	}
}
