package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/orchestra"
)

func TestIsolatedCodexReviewInheritsOnlySafeUserSettings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	write := func(body string) {
		require.NoError(t, os.WriteFile(filepath.Join(home, "config.toml"), []byte(body), 0600))
	}
	project := func(args ...string) []string {
		p := providerConfigFromEntry("codex", config.DefaultCodexProviderEntry())
		p.Args = append([]string{"exec", "--json", "--sandbox", "workspace-write"}, args...)
		got, err := applyReadOnlyProviderPolicy([]orchestra.ProviderConfig{p}, readOnlyPolicyOptions{})
		require.NoError(t, err)
		return got[0].Args
	}
	baseline := project()
	require.Equal(t, []string{"exec", "--json", "--sandbox", "read-only", "--ephemeral", "--ignore-user-config", "--ignore-rules"}, baseline)
	write("model='model-a'\nmodel_reasoning_effort='high'\nsandbox_mode='danger-full-access'\n[mcp_servers.x]\ncommand='must-not-run'\n")
	got := project()
	require.Contains(t, got, "model-a")
	require.Contains(t, got, `model_reasoning_effort="high"`)
	require.NotContains(t, got, "danger-full-access")
	require.NotContains(t, got, "must-not-run")
	for _, flag := range baseline {
		require.Contains(t, got, flag)
	}
	write("model='model-b'\nmodel_reasoning_effort='high'\n")
	require.Contains(t, project(), "model-b")
	override := project("-c", `model_reasoning_effort="low"`)
	require.Contains(t, override, "model-b")
	require.NotContains(t, override, `model_reasoning_effort="high"`)
	require.Contains(t, override, `model_reasoning_effort="low"`)
	pinned := project("--model=my-model")
	require.Contains(t, pinned, "--model=my-model")
	require.NotContains(t, pinned, "model-b")
	require.Contains(t, pinned, `model_reasoning_effort="high"`)
	both := project("-m", "my-model", "-c", `model_reasoning_effort="low"`)
	require.Contains(t, both, "my-model")
	require.Contains(t, both, `model_reasoning_effort="low"`)
	require.NotContains(t, both, `model_reasoning_effort="high"`)
	write("model='--dangerously-bypass-approvals-and-sandbox'\nmodel_reasoning_effort='high;echo'\n")
	require.Equal(t, baseline, project())
	write("profile='unresolved'\nmodel='unrelated-base'\n")
	require.Equal(t, baseline, project())
	write("model='broken\n")
	require.Equal(t, baseline, project())
}

func TestCodexReviewHomeDoesNotFollowSymlinks(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	t.Setenv("CODEX_HOME", "")
	home := filepath.Join(root, ".codex")
	require.NoError(t, os.Mkdir(home, 0700))
	configPath := filepath.Join(home, "config.toml")
	require.NoError(t, os.WriteFile(configPath, []byte("model='real-user'\n"), 0600))
	require.Equal(t, "real-user", codexUserProfile().Model)
	link := filepath.Join(root, "linked")
	require.NoError(t, os.Symlink(home, link))
	t.Setenv("CODEX_HOME", link)
	require.Empty(t, codexUserProfile().Model)
	untrusted := t.TempDir()
	require.NoError(t, os.Symlink(configPath, filepath.Join(untrusted, "config.toml")))
	t.Setenv("CODEX_HOME", untrusted)
	require.Empty(t, codexUserProfile().Model)
}
