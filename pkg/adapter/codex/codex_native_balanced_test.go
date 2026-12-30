package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

func TestPrepareFiles_NativeBalancedPreservesUserRootModel(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	a := NewWithRoot(root)
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".codex"), 0o755))
	require.NoError(t, os.WriteFile(
		filepath.Join(root, ".codex", "config.toml"),
		[]byte("model = \"user/private-model\"\nmodel_reasoning_effort = \"low\"\n"),
		0o644,
	))

	files, err := a.prepareFiles(config.DefaultFullConfig("preserve-root"))
	require.NoError(t, err)

	byPath := make(map[string]string, len(files))
	for _, file := range files {
		byPath[file.TargetPath] = string(file.Content)
	}
	rootConfig := strings.SplitN(byPath[codexConfigRelPath], "[agents]", 2)[0]
	assert.Contains(t, rootConfig, `model = "user/private-model"`)
	assert.Contains(t, rootConfig, `model_reasoning_effort = "low"`)
	child := byPath[filepath.Join(".codex", "agents", "frontend-specialist.toml")]
	require.Contains(t, child, `name = "frontend-specialist"`)
	assert.NotContains(t, child, "\nmodel =")
	assert.NotContains(t, child, "\nmodel_reasoning_effort =")
}
