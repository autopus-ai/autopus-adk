package content

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	contentfs "github.com/insajin/autopus-adk/content"
	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
)

// CatalogSkillMappings renders every catalog skill CompiledCatalogSkills
// selects for platform with render, places it at the skill's target path, and
// follows it with the skill's reference bodies.
func CatalogSkillMappings(
	platform string,
	cfg *config.HarnessConfig,
	skip func(name string) bool,
	render func(CompiledSkill) (string, error),
) ([]adapter.FileMapping, error) {
	skills, _, err := CompiledCatalogSkills(platform, cfg, skip)
	if err != nil {
		return nil, err
	}

	files := make([]adapter.FileMapping, 0, len(skills))
	for _, skill := range skills {
		content, renderErr := render(skill)
		if renderErr != nil {
			return nil, renderErr
		}
		files = append(files, adapter.GeneratedMapping(filepath.FromSlash(skill.TargetPath), content))
		skillDir := filepath.Dir(filepath.FromSlash(skill.TargetPath))
		resources, resErr := SkillResourceFileMappings(skill.Name, platform, skillDir, cfg)
		if resErr != nil {
			return nil, fmt.Errorf("%s skill resource render %s: %w", platform, skill.Name, resErr)
		}
		files = append(files, resources...)
	}
	return files, nil
}

// EmbeddedRuleMappings renders every top-level embedded rule (content/rules/*.md)
// with render and places it at target(name).
func EmbeddedRuleMappings(
	render func(name string, data []byte) (string, error),
	target func(name string) string,
) ([]adapter.FileMapping, error) {
	entries, err := contentfs.FS.ReadDir("rules")
	if err != nil {
		return nil, fmt.Errorf("rules 디렉터리 읽기 실패: %w", err)
	}

	files := make([]adapter.FileMapping, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, readErr := fs.ReadFile(contentfs.FS, EmbeddedPath("rules", entry.Name()))
		if readErr != nil {
			return nil, fmt.Errorf("rule 파일 읽기 실패 %s: %w", entry.Name(), readErr)
		}
		content, renderErr := render(entry.Name(), data)
		if renderErr != nil {
			return nil, renderErr
		}
		files = append(files, adapter.GeneratedMapping(target(entry.Name()), content))
	}
	return files, nil
}

// InjectAfterFirstHeading places block, framed by blank lines, after the first
// H1 line of body, or before body when it has no H1.
func InjectAfterFirstHeading(body, block string) string {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "# ") {
			out := make([]string, 0, len(lines)+4)
			out = append(out, lines[:i+1]...)
			out = append(out, "")
			out = append(out, block)
			out = append(out, "")
			out = append(out, lines[i+1:]...)
			return strings.Join(out, "\n")
		}
	}
	return block + "\n\n" + body
}
