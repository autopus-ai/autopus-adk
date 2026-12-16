package setup

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfiguredWorkspaceRepositories(t *testing.T) {
	root := t.TempDir()
	for _, part := range []string{"web", "services/api", "services/other"} {
		require.NoError(t, exec.Command("git", "init", "-q", filepath.Join(root, part)).Run())
	}
	read := func() []string {
		components, err := ConfiguredWorkspaceRepositories(root)
		require.NoError(t, err)
		var paths []string
		for _, c := range components {
			paths = append(paths, c.Path)
		}
		return paths
	}
	require.Equal(t, []string{"web"}, read())
	writeFile(t, root, ".autopus/workspace.yaml", "repositories: [web, services/api, services/api]\n")
	require.Equal(t, []string{"services/api", "web"}, read())
	require.NoError(t, os.Symlink(filepath.Join(root, "services"), filepath.Join(root, "alias")))
	for _, yaml := range []string{"repositories: [alias/api]", "repositories: [../other]", "repositories: [/tmp/abs]", "repositories: [missing]", "repositories: [services]", "others: [web]", "repositories: [web]\n---\nrepositories: [services/api]"} {
		writeFile(t, root, ".autopus/workspace.yaml", yaml)
		_, err := ConfiguredWorkspaceRepositories(root)
		require.Error(t, err, yaml)
	}
}
