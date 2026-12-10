package content

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

func TestSkillCatalog_NilReceivers(t *testing.T) {
	var c *SkillCatalog
	if got := c.List(); got != nil {
		t.Errorf("nil List = %v, want nil", got)
	}
	if _, ok := c.Get("x"); ok {
		t.Error("nil Get must return false")
	}
}

// A skill scoped with the CLI's platform name (claude-code, as autopus.yaml
// spells it) installs for that platform only; it used to match none.
func TestSkillCatalog_PlatformsTakeCLINames(t *testing.T) {
	fsys := fstest.MapFS{"skills/mine.md": &fstest.MapFile{Data: []byte(
		"---\nname: mine\ndescription: d\ncategory: quality\nplatforms:\n  - claude-code\n---\n\n# Mine\n")}}
	catalog, err := LoadSkillCatalogFromFS(fsys, "skills")
	require.NoError(t, err)
	skill, ok := catalog.Get("mine")
	require.True(t, ok)
	cfg := config.DefaultFullConfig("p")
	cfg.Skills.Compiler.ExplicitSkills = []string{"mine"} // installed wherever its platforms allow
	assert.True(t, ResolveCatalogSkillState(skill, "claude-code", cfg).Compiled)
	assert.False(t, ResolveCatalogSkillState(skill, "codex", cfg).Compiled)
}
