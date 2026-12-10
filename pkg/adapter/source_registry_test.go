package adapter_test

import (
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	contentfs "github.com/insajin/autopus-adk/content"
	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/content"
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

// installedSkillSurface is how many skill entrypoints a default install
// writes for platform: the router and its routes plus every content skill
// the compiler's own policy (content.IsInstalledSkill) installs there. A new
// skill nothing references stays long-tail and is not counted.
func installedSkillSurface(t *testing.T, platform string) int {
	t.Helper()
	cfg := config.DefaultFullConfig("skill-surface")
	n := len(adapter.WorkflowSpecs(adapter.HelperRouterWorkflowSpec))
	for _, name := range contentSourceNames(t, "skills") {
		if content.IsInstalledSkill(strings.TrimSuffix(name, ".md"), platform, cfg) {
			n++
		}
	}
	return n
}
