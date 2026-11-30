package omp

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
	pkgcontent "github.com/insajin/autopus-adk/pkg/content"
)

func (a *Adapter) prepareCommandMappings(cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	return adapter.WorkflowMappings(workflowSpecs,
		func(spec workflowSpec) (string, error) { return a.renderWorkflowCommand(spec, cfg) },
		func(spec workflowSpec) string { return filepath.Join(".omp", "commands", spec.Name+".md") })
}

func (a *Adapter) renderWorkflowCommand(spec workflowSpec, _ *config.HarnessConfig) (string, error) {
	// The Markdown router is the sole interactive /auto owner. Opt-in native
	// extensions must use a distinct explicit command name.
	if spec.Name == "auto" {
		return a.renderRouterCommand()
	}
	frontmatter := ompCommandFrontmatter(spec.Description)
	return buildMarkdown(frontmatter, thinWorkflowCommandBody(spec.Name)), nil
}

func (a *Adapter) renderRouterCommand() (string, error) {
	frontmatter := ompCommandFrontmatter("Autopus 명령 라우터 — oh-my-pi helper")
	return buildMarkdown(frontmatter, thinRouterCommandBody()), nil
}

func thinRouterCommandBody() string {
	return strings.TrimSpace(ompRouterBody(""))
}

func thinWorkflowCommandBody(name string) string {
	subcommand := strings.TrimPrefix(name, "auto-")
	body := fmt.Sprintf("`$ARGUMENTS`\n\nTreat the text above as the full argument payload for `/%s`.\nLoad exact detail skill `%s`; this is the same target selected by `/auto %s ...`.\nPreserve `--model <provider/model>` and `--variant <value>` when present.\nDo not restate or expand the arguments unless needed for execution.", name, name, subcommand)
	switch name {
	case "auto-go":
		body += "\nAccept at most one exact `--execution-owner omp|orca` pair; omission defaults to `omp`, with no aliases or fuzzy fallback."
	case "auto-status":
		body += "\nCombine the workspace execution-owner receipt with current-session OMP-native job state (`read proc://` on OMP 18.3+, `hub` on older OMP); external `auto status` cannot inspect OMP user-session roots."
	}
	return strings.TrimSpace(body)
}

// ompCommandFrontmatter builds command frontmatter with the description escaped
// so it cannot close its field and add sibling keys.
func ompCommandFrontmatter(description string) string {
	return fmt.Sprintf("description: %s\nagent: build",
		pkgcontent.OMPYAMLScalar(normalizeOMPDescription(description)))
}

// ompDescriptionNormalizer rewrites product names that workflowSpecs inherited
// from the Codex and OpenCode wording. An omp user reading "Codex goal tool" has
// no such tool, so the emitted description names the capability instead of a
// foreign product. It deliberately does not claim an omp equivalent exists.
var ompDescriptionNormalizer = strings.NewReplacer(
	"Codex goal wrapper", "goal 래퍼",
	"Codex goal tool", "goal tool",
	"OpenCode helper", "oh-my-pi helper",
)

func normalizeOMPDescription(description string) string {
	return ompDescriptionNormalizer.Replace(description)
}
