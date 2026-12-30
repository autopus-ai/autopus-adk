package codex

import (
	"testing"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/require"
)

func TestResolveAgentProfile_RenderedAgentTemplates_CarryTheSameResolution(t *testing.T) {
	for _, catalog := range [][]byte{resolveCatalogA(t), resolveCatalogB(t), resolveCatalogD(t), nil} {
		cfg := config.DefaultFullConfig("render")
		files, err := NewWithRoot(t.TempDir(), WithModelCatalog(catalog)).prepareAgentFiles(cfg)
		require.NoError(t, err)
		assertOneTOMLPerCanonicalAgent(t, files)
		for _, f := range files {
			var doc map[string]any
			require.NoError(t, toml.Unmarshal(f.Content, &doc))
			name, ok := doc["name"].(string)
			require.True(t, ok)
			r, err := ResolveAgentProfile(cfg.Quality, catalog, name, "sonnet", "high")
			require.NoError(t, err)
			require.Equal(t, config.CodexResolutionSessionModel, r.Reason)
			require.NotContains(t, doc, "model")
			require.NotContains(t, doc, "model_reasoning_effort")
		}
	}
}
