package codex

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/require"
)

func TestCodexGeneratedRolesInheritUserSession(t *testing.T) {
	for _, mode := range []string{"balanced", "ultra"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			cfg := config.DefaultFullConfig("inherit")
			cfg.Quality.Default = mode
			cfg.Quality.SupervisorModelPolicy = "quality"
			a := NewWithRoot(dir, WithModelCatalog([]byte(fullCodexCatalogForTest)))
			_, err := a.Generate(context.Background(), cfg)
			require.NoError(t, err)
			for _, name := range []string{"reviewer", "frontend-specialist", "qa-explorer", "ux-validator"} {
				path := filepath.Join(dir, ".codex", "agents", name+".toml")
				data, err := os.ReadFile(path)
				require.NoError(t, err)
				var doc map[string]any
				require.NoError(t, toml.Unmarshal(data, &doc))
				require.Equal(t, name, doc["name"])
				require.NotEmpty(t, doc["developer_instructions"])
				require.NotContains(t, doc, "model")
				require.NotContains(t, doc, "model_reasoning_effort")
			}
			b, err := os.ReadFile(filepath.Join(dir, ".codex", "config.toml"))
			require.NoError(t, err)
			var settings map[string]any
			require.NoError(t, toml.Unmarshal(b, &settings))
			require.Contains(t, settings, "agents")
			require.NotContains(t, settings, "model")
			require.NotContains(t, settings, "model_reasoning_effort")
		})
	}
}
