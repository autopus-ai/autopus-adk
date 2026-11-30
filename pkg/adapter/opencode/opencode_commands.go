package opencode

import (
	"fmt"
	"path/filepath"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
)

func (a *Adapter) prepareCommandMappings(cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	return adapter.WorkflowMappings(workflowSpecs,
		func(spec workflowSpec) (string, error) { return a.renderWorkflowCommand(spec, cfg) },
		func(spec workflowSpec) string { return filepath.Join(".opencode", "commands", spec.Name+".md") })
}

func (a *Adapter) renderWorkflowCommand(spec workflowSpec, _ *config.HarnessConfig) (string, error) {
	if spec.Name == "auto" {
		return a.renderRouterCommand()
	}
	frontmatter := fmt.Sprintf("description: %q\nagent: build", spec.Description)
	return buildMarkdown(frontmatter, thinWorkflowCommandBody(spec.Name)), nil
}

func (a *Adapter) renderRouterCommand() (string, error) {
	frontmatter := fmt.Sprintf("description: %q\nagent: build", routerDescription())
	return buildMarkdown(frontmatter, thinRouterCommandBody()), nil
}
