package codex

import (
	"testing"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/stretchr/testify/require"
)

func TestCodexCapabilityMatrixProjectsEveryConsumer(t *testing.T) {
	cfg := config.DefaultFullConfig("capability-matrix")
	for _, snapshot := range [][]byte{resolveCatalogA(t), resolveCatalogB(t), nil, resolveCatalogD(t)} {
		a := NewWithRoot(t.TempDir(), WithModelCatalog(snapshot))
		files, err := a.prepareConfigFile(cfg)
		require.NoError(t, err)
		require.Contains(t, string(files[0].Content), "[agents]")
		require.NotContains(t, string(files[0].Content), "\nmodel =")
		p, _ := config.ResolveCodexProviderProfile(cfg.Orchestra.Providers["codex"], snapshot)
		require.Contains(t, p.Args, "exec")
		require.NotContains(t, p.Args, "-m")
		custom := config.ProviderEntry{ModelPolicy: "pinned", Binary: "codex", Args: []string{"exec", "--model", "private-model"}}
		pinned, _ := config.ResolveCodexProviderProfile(custom, snapshot)
		require.Equal(t, custom.Args, pinned.Args)
	}
}
