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

	workflow, err := a.prepareWorkflowSkillMappings(cfg)
	if err != nil {
		return nil, err
	}
	extended, err := a.prepareExtendedSkillMappings(cfg)
	if err != nil {
		return nil, err
	}
	return append(workflow, extended...), nil
}

func (a *Adapter) prepareWorkflowSkillMappings(cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	files := make([]adapter.FileMapping, 0, len(workflowSpecs))
	for _, spec := range workflowSpecs {
		rendered, err := a.renderWorkflowSkill(spec, cfg)
		if err != nil {
			return nil, err
		}
		outputName := pkgcontent.ResolveCatalogSkillOutputName(spec.Name, "omp")
		files = append(files, adapter.FileMapping{
			TargetPath:      filepath.Join(".omp", "skills", outputName, "SKILL.md"),
			OverwritePolicy: adapter.OverwriteAlways,
			Checksum:        adapter.Checksum(rendered),
			Content:         []byte(rendered),
		})
	}
	return files, nil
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

func (a *Adapter) prepareExtendedSkillMappings(cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	skills, _, err := pkgcontent.CompiledCatalogSkills("omp", cfg, isWorkflowSkillName)
	if err != nil {
		return nil, err
	}

	files := make([]adapter.FileMapping, 0, len(skills))
	for _, skill := range skills {
		body := skill.Content
		if templatePath, native := ompNativeExtendedSkillTemplates[skill.Name]; native {
			raw, readErr := templates.FS.ReadFile(templatePath)
			if readErr != nil {
				return nil, fmt.Errorf("read OMP native skill %s: %w", skill.Name, readErr)
			}
			// The template renders against cfg like the workflow skills do.
			rendered, renderErr := a.engine.RenderString(string(raw), cfg)
			if renderErr != nil {
				return nil, fmt.Errorf("render OMP native skill %s: %w", skill.Name, renderErr)
			}
			body = pkgcontent.NormalizeOMPSemanticReferences(rendered)
		}
		outputName := pkgcontent.ResolveCatalogSkillOutputName(skill.Name, "omp")
		body = normalizeOMPExecutionOwnerContract(body)
		content := buildMarkdown(
			ompSkillFrontmatter(outputName, skill.Description),
			body,
		)
		files = append(files, adapter.FileMapping{
			TargetPath:      filepath.FromSlash(skill.TargetPath),
			OverwritePolicy: adapter.OverwriteAlways,
			Checksum:        adapter.Checksum(content),
			Content:         []byte(content),
		})
		resources, resErr := skillResourceMappings(skill.Name, skill.TargetPath, cfg)
		if resErr != nil {
			return nil, resErr
		}
		files = append(files, resources...)
	}
	return files, nil
}

// skillResourceMappings returns the reference bodies installed beside a
// generated skill. The OMP body may come from a native template instead of the
// canonical skill file, but resources are keyed on the skill name, so the
// substitution never drops them.
func skillResourceMappings(name, targetPath string, cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	files, err := pkgcontent.SkillResourceFileMappings(name, "omp", filepath.Dir(filepath.FromSlash(targetPath)), cfg)
	if err != nil {
		return nil, fmt.Errorf("omp skill resource render %s: %w", name, err)
	}
	return files, nil
}

func isWorkflowSkillName(name string) bool {
	for _, spec := range workflowSpecs {
		if spec.Name == name {
			return true
		}
	}
	return false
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
