package opencode

import "github.com/insajin/autopus-adk/pkg/adapter"

type workflowSpec = adapter.WorkflowSpec

// workflowSpecs adds the OpenCode command prompts to the shared workflows.
var workflowSpecs = withPromptPaths(
	adapter.WorkflowSpecs(adapter.HelperRouterWorkflowSpec),
	map[string]string{
		"auto":        "codex/prompts/auto.md.tmpl",
		"auto-review": "codex/prompts/auto-review.md.tmpl",
		"auto-sync":   "codex/prompts/auto-sync.md.tmpl",
		"auto-qa":     "codex/prompts/auto-qa.md.tmpl",
	},
)

func withPromptPaths(specs []workflowSpec, prompts map[string]string) []workflowSpec {
	for i := range specs {
		specs[i].PromptPath = prompts[specs[i].Name]
	}
	return specs
}
