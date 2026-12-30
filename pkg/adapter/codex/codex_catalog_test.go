package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateConfig_RuntimeDefaultStillPreservesUserModel(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	a := NewWithRoot(dir)
	configPath := filepath.Join(dir, ".codex", "config.toml")
	require.NoError(t, os.MkdirAll(filepath.Dir(configPath), 0755))
	require.NoError(t, os.WriteFile(configPath, []byte("model = \"custom-model\"\nmodel_reasoning_effort = \"ultra\"\n"), 0644))

	files, err := a.prepareConfigFile(config.DefaultFullConfig("preserve-project"))
	require.NoError(t, err)
	root := strings.SplitN(string(files[0].Content), "[agents]", 2)[0]
	assert.Contains(t, root, `model = "custom-model"`)
	assert.Contains(t, root, `model_reasoning_effort = "ultra"`)
}
