package content

import (
	"path/filepath"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
)

// SkillResourceFileMappings renders a skill's reference bodies for platform
// and maps each into skillDir, in deterministic order, so the relative
// references/<file>.md links inside the generated SKILL.md resolve. The error
// is returned unwrapped for the caller to label with its platform.
func SkillResourceFileMappings(name, platform, skillDir string, cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	resources, err := RenderSkillResources(name, platform, cfg)
	if err != nil {
		return nil, err
	}

	names := SkillResourceNames(resources)
	files := make([]adapter.FileMapping, 0, len(names))
	for _, rel := range names {
		data := resources[rel]
		files = append(files, adapter.FileMapping{
			TargetPath:      filepath.Join(skillDir, filepath.FromSlash(rel)),
			OverwritePolicy: adapter.OverwriteAlways,
			Checksum:        adapter.Checksum(string(data)),
			Content:         data,
		})
	}
	return files, nil
}
