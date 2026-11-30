package omp

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
	pkgcontent "github.com/insajin/autopus-adk/pkg/content"
	"github.com/insajin/autopus-adk/templates"
)

var ompNativeExtendedSkillTemplates = map[string]string{
	"agent-pipeline":     "shared/omp-agent-pipeline.md.tmpl",
	"worktree-isolation": "shared/omp-worktree-isolation.md.tmpl",
}

func (a *Adapter) prepareSkillMappings(cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	return adapter.JoinMappings(cfg, a.prepareWorkflowSkillMappings, a.prepareExtendedSkillMappings)
}

func (a *Adapter) prepareWorkflowSkillMappings(cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	return adapter.WorkflowMappings(workflowSpecs,
		func(spec workflowSpec) (string, error) { return a.renderWorkflowSkill(spec, cfg) },
		func(spec workflowSpec) string {
			outputName := pkgcontent.ResolveCatalogSkillOutputName(spec.Name, "omp")
			return filepath.Join(".omp", "skills", outputName, "SKILL.md")
		})
}

func (a *Adapter) renderWorkflowSkill(spec workflowSpec, cfg *config.HarnessConfig) (string, error) {
	if spec.Name == "auto" {
		return a.renderRouterSkill()
	}
	if spec.SkillPath == "" {
		return renderOMPCompactWorkflowSkill(spec), nil
	}
	return a.renderTemplateWorkflowSkill(spec, cfg)
}

func (a *Adapter) renderRouterSkill() (string, error) {
	body := thinRouterSkillBody()
	frontmatter := ompSkillFrontmatter("auto", "Autopus 명령 라우터 — oh-my-pi helper")
	return buildMarkdown(frontmatter, body), nil
}

func thinRouterSkillBody() string {
	return ompRouterBody("# Autopus 명령 라우터\n\n")
}

func (a *Adapter) renderTemplateWorkflowSkill(spec workflowSpec, cfg *config.HarnessConfig) (string, error) {
	raw, err := templates.FS.ReadFile(spec.SkillPath)
	if err != nil {
		return "", fmt.Errorf("workflow 템플릿 읽기 실패 %s: %w", spec.SkillPath, err)
	}
	rendered, err := a.engine.RenderString(string(raw), cfg)
	if err != nil {
		return "", fmt.Errorf("workflow 템플릿 렌더링 실패 %s: %w", spec.SkillPath, err)
	}
	_, body := splitOMPFrontmatter(rendered)
	if strings.TrimSpace(body) == "" {
		body = rendered
	}
	body = normalizeOMPWorkflowBody(body)
	body = injectOMPExecutionOwnerControl(body, spec.Name)
	body = injectOMPTeamMultiControl(body, spec.Name)
	body = injectOMPInvocation(body, spec.Name)
	return buildMarkdown(ompSkillFrontmatter(spec.Name, normalizeOMPDescription(spec.Description)), body), nil
}

func buildMarkdown(frontmatter, body string) string {
	return fmt.Sprintf("---\n%s\n---\n\n%s\n", strings.TrimSpace(frontmatter), strings.TrimSpace(body))
}

// prepareExtendedSkillMappings renders the catalog skills for OMP. The OMP body
// may come from a native template instead of the canonical skill file, but
// resources are keyed on the skill name, so the substitution never drops them.
func (a *Adapter) prepareExtendedSkillMappings(cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	return pkgcontent.CatalogSkillMappings("omp", cfg, isWorkflowSkillName, func(skill pkgcontent.CompiledSkill) (string, error) {
		body := skill.Content
		if templatePath, native := ompNativeExtendedSkillTemplates[skill.Name]; native {
			raw, readErr := templates.FS.ReadFile(templatePath)
			if readErr != nil {
				return "", fmt.Errorf("read OMP native skill %s: %w", skill.Name, readErr)
			}
			// The template renders against cfg like the workflow skills do.
			rendered, renderErr := a.engine.RenderString(string(raw), cfg)
			if renderErr != nil {
				return "", fmt.Errorf("render OMP native skill %s: %w", skill.Name, renderErr)
			}
			body = pkgcontent.NormalizeOMPSemanticReferences(rendered)
		}
		outputName := pkgcontent.ResolveCatalogSkillOutputName(skill.Name, "omp")
		body = normalizeOMPExecutionOwnerContract(body)
		return buildMarkdown(ompSkillFrontmatter(outputName, skill.Description), body), nil
	})
}

func isWorkflowSkillName(name string) bool {
	return adapter.IsWorkflowName(workflowSpecs, name)
}

func skillCompilerExplicitlySelects(cfg *config.HarnessConfig, name string) bool {
	return pkgcontent.SkillCompilerSelects(cfg, name)
}

func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

// ompSkillFrontmatter builds skill frontmatter with every value escaped. A name
// or description carrying a newline or ": " would otherwise close its field and
// inject sibling keys such as a second compatibility line.
func ompSkillFrontmatter(name, description string) string {
	return fmt.Sprintf("name: %s\ndescription: %s\ncompatibility: omp",
		pkgcontent.OMPYAMLScalar(name), pkgcontent.OMPYAMLScalar(description))
}
