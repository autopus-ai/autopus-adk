package content

import (
	"fmt"

	contentfs "github.com/insajin/autopus-adk/content"
	"github.com/insajin/autopus-adk/pkg/config"
)

// CompiledSkill is an embedded skill transformed for a platform, with the
// catalog target path it compiles to there.
type CompiledSkill struct {
	TransformedSkill
	TargetPath string
}

// CompiledCatalogSkills transforms the embedded skills for platform and
// returns, in transform order, the ones the catalog compiles to a target on
// that platform. An explicit-only skill is kept only when cfg's skill compiler
// selects it; skip drops skills the caller renders some other way.
func CompiledCatalogSkills(
	platform string,
	cfg *config.HarnessConfig,
	skip func(name string) bool,
) ([]CompiledSkill, *TransformReport, error) {
	catalog, err := LoadSkillCatalogFromFS(contentfs.FS, "skills")
	if err != nil {
		return nil, nil, fmt.Errorf("skill catalog init: %w", err)
	}
	transformer, err := NewSkillTransformerFromFS(contentfs.FS, "skills")
	if err != nil {
		return nil, nil, fmt.Errorf("skill transformer init: %w", err)
	}
	skills, report, err := transformer.TransformForPlatformWithOptions(platform, SkillTransformOptions{
		ResolveSkillRef: func(name string) string {
			return ResolveCatalogSkillRefPath(catalog, name, platform, cfg)
		},
		AllowSkill: func(meta SkillMeta) bool {
			return meta.Visibility != SkillVisibilityExplicitOnly || SkillCompilerSelects(cfg, meta.Name)
		},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("skill transform for %s: %w", platform, err)
	}

	compiled := make([]CompiledSkill, 0, len(skills))
	for _, skill := range skills {
		if skip != nil && skip(skill.Name) {
			continue
		}
		entry, ok := catalog.Get(skill.Name)
		if !ok {
			continue
		}
		state := ResolveCatalogSkillState(entry, platform, cfg)
		if !state.Compiled || state.TargetPath == "" {
			continue
		}
		compiled = append(compiled, CompiledSkill{TransformedSkill: skill, TargetPath: state.TargetPath})
	}
	return compiled, report, nil
}

// SkillCompilerSelects reports whether cfg's skill compiler explicitly
// selects the named skill.
func SkillCompilerSelects(cfg *config.HarnessConfig, name string) bool {
	if cfg == nil {
		return false
	}
	for _, selected := range cfg.Skills.Compiler.ExplicitSkills {
		if selected == name {
			return true
		}
	}
	return false
}
