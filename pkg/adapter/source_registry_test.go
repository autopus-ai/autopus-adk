package adapter_test

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	contentfs "github.com/insajin/autopus-adk/content"
	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/content"
	"github.com/insajin/autopus-adk/templates"
)

// contentSourceNames is the sorted list of embedded content sources
// dir/*.md by basename: the source of truth a generated rule or skill surface
// is counted against, so a test does not pin how many there are today.
func contentSourceNames(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := fs.Glob(contentfs.FS, dir+"/*.md")
	require.NoError(t, err)
	require.NotEmpty(t, matches, "content/%s has no sources", dir)
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, path.Base(m))
	}
	return names
}

// assertInstalledSkillSurface checks the skill entrypoints a default install
// wrote for platform by name: the router and its routes plus every content
// skill the compiler's own policy (content.IsInstalledSkill) installs there
// must all be present. Nothing else may appear, except that Codex installs
// its repo templates (templates/codex/skills) even for a catalog skill
// scoped away from Codex, because route bodies point at them. A new skill
// nothing references stays long-tail and is not expected.
func assertInstalledSkillSurface(t *testing.T, platform string, installed []string) {
	t.Helper()
	cfg := config.DefaultFullConfig("skill-surface")
	var expected []string
	for _, spec := range adapter.WorkflowSpecs(adapter.HelperRouterWorkflowSpec) {
		expected = append(expected, spec.Name)
	}
	for _, name := range contentSourceNames(t, "skills") {
		if name = strings.TrimSuffix(name, ".md"); content.IsInstalledSkill(name, platform, cfg) {
			expected = append(expected, name)
		}
	}
	for _, name := range expected {
		assert.Contains(t, installed, name, "%s skill surface is missing %s", platform, name)
	}
	for _, name := range installed {
		if slices.Contains(expected, name) {
			continue
		}
		if platform != "codex" {
			assert.Fail(t, "unexpected skill", "%s installed skill %s that neither the routes nor the catalog policy owns", platform, name)
			continue
		}
		_, err := fs.Stat(templates.FS, "codex/skills/"+name+".md.tmpl")
		assert.NoError(t, err, "codex installed skill %s that neither the routes, the catalog policy nor a codex template owns", name)
	}
}
