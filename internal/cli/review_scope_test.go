package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/stretchr/testify/require"
)

func TestScopedReviewModelSettings(t *testing.T) {
	dir := writeQualityTestConfig(t, "balanced")
	path := filepath.Join(dir, "autopus.yaml")
	read := func() string { b, err := os.ReadFile(path); require.NoError(t, err); return string(b) }
	before := read()
	run := func(args ...string) {
		c := NewRootCmd()
		c.SetArgs(append([]string{"--config", path, "quality", "review"}, args...))
		require.NoError(t, c.Execute())
	}
	run("code", "codex", "my-coder", "--dry-run")
	require.Equal(t, before, read())
	run("code", "codex", "my-coder")
	run("spec", "codex", "my-spec")
	cfg, err := config.LoadPreview(dir)
	require.NoError(t, err)
	require.Contains(t, read(), "code_review_model: my-coder")
	require.Contains(t, read(), "spec_review_model: my-spec")
	require.NotContains(t, cfg.Orchestra.Providers["codex"].Args, "my-spec")
	require.NotContains(t, cfg.Orchestra.Providers["codex"].Args, "my-coder")
	run("code", "codex", "inherit")
	require.NotContains(t, read(), "my-coder")
	require.Contains(t, read(), "my-spec")
	run("spec", "codex", "inherit")
	require.Equal(t, before, read())
}

func TestScopedReviewSpecOnlyChangesReadOnlyReviewer(t *testing.T) {
	fixture := newReadOnlyReviewFixture(t, func(cfg *config.HarnessConfig) {
		editProvider(cfg, "codex", func(e *config.ProviderEntry) {
			e.CodeReviewModel = "code-only"
			e.SpecReviewModel = "spec-only"
		})
	})
	useHermeticReadiness(t)
	require.NoError(t, runSpecReviewWithOptions(t.Context(), fixture.specID, "", 0, specReviewOptions{}))
	calls := readRecordedArgvs(t, fixture.evidence, "codex")
	require.Len(t, calls, 1)
	require.Contains(t, calls[0], "spec-only")
	require.NotContains(t, calls[0], "code-only")
	require.Contains(t, calls[0], "read-only")
	require.Contains(t, calls[0], "--ignore-user-config")
}

func TestScopedReviewInvalidValuesLeaveConfigIntact(t *testing.T) {
	dir := writeQualityTestConfig(t, "ultra")
	path := filepath.Join(dir, "autopus.yaml")
	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	for _, model := range []string{"--bad", "", "model\nkey: data", "my model", "$HOME"} {
		require.Error(t, setScopedReviewModel(dir, "code", "codex", model, false), model)
		after, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, saved, after)
	}
	require.NoError(t, setScopedReviewModel(dir, "code", "codex", "user-default-2", false))
	got, err := config.LoadPreview(dir)
	require.NoError(t, err)
	require.Equal(t, "user-default-2", got.CodexAgentModel("reviewer", "", ""))
	require.Empty(t, got.CodexAgentModel("qa-explorer", "", ""))
}

func TestScopedReviewAgentRespectsExplicitTaskModel(t *testing.T) {
	dir := writeQualityTestConfig(t, "balanced")
	t.Chdir(dir)
	require.NoError(t, setScopedReviewModel(dir, "code", "codex", "manual-model", false))
	require.NoError(t, setScopedReviewModel(dir, "spec", "codex", "design-model", false))
	for _, tc := range []struct{ role, explicit, want string }{
		{"reviewer", "", "manual-model"},
		{"reviewer", "once", "once"},
		{"frontend-specialist", "", ""},
		{"qa-explorer", "", ""},
		{"ux-validator", "", ""},
	} {
		got, err := taskModelForReview(taskContext{Role: tc.role, Model: tc.explicit}, "codex")
		require.NoError(t, err)
		require.Equal(t, tc.want, got, tc.role)
	}
	require.NoError(t, setScopedReviewModel(dir, "code", "codex", "inherit", false))
	after, err := taskModelForReview(taskContext{Role: "reviewer"}, "codex")
	require.NoError(t, err)
	require.Empty(t, after)
}

func TestScopedReviewApplyOnlySelectedProvider(t *testing.T) {
	dir := writeQualityTestConfig(t, "balanced")
	path := filepath.Join(dir, "autopus.yaml")
	cfg, err := config.LoadPreview(dir)
	require.NoError(t, err)
	cfg.Platforms = []string{"claude-code", "codex"}
	require.NoError(t, config.Save(dir, cfg))
	for _, model := range []string{"my-model", "inherit"} {
		cmd := NewRootCmd()
		cmd.SetArgs([]string{"--config", path, "quality", "review", "code", "codex", model, "--apply"})
		require.NoError(t, cmd.Execute())
		b, err := os.ReadFile(filepath.Join(dir, ".codex", "agents", "reviewer.toml"))
		require.NoError(t, err)
		require.Contains(t, string(b), `name = "reviewer"`)
		if model == "inherit" {
			require.NotContains(t, string(b), "model =")
		} else {
			require.Contains(t, string(b), `model = "my-model"`)
		}
		require.NoDirExists(t, filepath.Join(dir, ".claude"))
	}
}

func TestScopedReviewResetRestoresToolInsteadOfSharedProvider(t *testing.T) {
	dir := writeQualityTestConfig(t, "balanced")
	t.Chdir(dir)
	cfg, err := config.LoadPreview(dir)
	require.NoError(t, err)
	editProvider(cfg, "codex", func(e *config.ProviderEntry) {
		e.ModelPolicy = "pinned"
		e.Args = []string{"exec", "--json", "-m", "shared-choice"}
	})
	require.NoError(t, config.Save(dir, cfg))
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	require.NoError(t, os.WriteFile(filepath.Join(home, "config.toml"), []byte("model='my-session'\nmodel_reasoning_effort='high'\n"), 0600))
	installReviewJSONRecorders(t, "codex")
	for _, tc := range []struct{ choice, want string }{{"spec-choice", "spec-choice"}, {"inherit", "my-session"}} {
		require.NoError(t, setScopedReviewModel(dir, "spec", "codex", tc.choice, false))
		saved, err := config.LoadPreview(dir)
		require.NoError(t, err)
		result, err := assembleSpecReviewProviders(t.Context(), specReviewProviderRequest{Config: saved, FlagProviders: []string{"codex"}})
		require.NoError(t, err)
		require.Len(t, result.Providers, 1)
		args := result.Providers[0].Args
		require.Contains(t, args, tc.want)
		require.NotContains(t, args, "shared-choice")
		require.Contains(t, args, "--ignore-user-config")
		require.Contains(t, saved.Orchestra.Providers["codex"].Args, "shared-choice")
		require.Contains(t, args, `model_reasoning_effort="high"`)
	}
}
