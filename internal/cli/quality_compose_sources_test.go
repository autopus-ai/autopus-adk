package cli

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	contentfs "github.com/insajin/autopus-adk/content"
	"github.com/insajin/autopus-adk/pkg/adapter/codex"
	"github.com/insajin/autopus-adk/pkg/config"
	pkgcontent "github.com/insajin/autopus-adk/pkg/content"
	"github.com/insajin/autopus-adk/templates"
)

func TestLoadComposeAgentSources_EmbeddedContent_CoversEveryCanonicalAgent(t *testing.T) {
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)

	require.Len(t, sources, len(config.CanonicalAgentNames()))
	for _, agent := range config.CanonicalAgentNames() {
		source, ok := sources[agent]
		require.True(t, ok, "canonical agent %q has no embedded source", agent)
		_, valid := config.NormalizeQualityTier(source.FallbackTier)
		assert.True(t, valid, "%s fallback tier %q", agent, source.FallbackTier)
	}
	// Known values from content/agents/*.md frontmatter.
	assert.Equal(t, composeAgentSource{FallbackTier: "opus", CodexEffort: "high"}, sources["qa-explorer"])
	assert.Equal(t, composeAgentSource{FallbackTier: "sonnet", CodexEffort: "high"}, sources["reviewer"])
	assert.Equal(t, composeAgentSource{FallbackTier: "sonnet", CodexEffort: "medium"}, sources["frontend-specialist"])
	assert.Equal(t, composeAgentSource{FallbackTier: "sonnet", CodexEffort: "medium"}, sources["ux-validator"])
}

// A generated role must defer to the session even if a source has
// legacy tier metadata.
func TestLoadComposeAgentSources_CodexTemplatesInheritSession(t *testing.T) {
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)
	entries, err := templates.FS.ReadDir("codex/agents")
	require.NoError(t, err)
	for _, entry := range entries {
		agent := strings.TrimSuffix(entry.Name(), ".toml.tmpl")
		require.Contains(t, sources, agent)
		body, err := templates.FS.ReadFile("codex/agents/" + entry.Name())
		require.NoError(t, err)
		assert.Contains(t, string(body), `name = "`+agent+`"`)
		if agent != "reviewer" {
			assert.NotContains(t, string(body), ".CodexAgentModel")
		}
		assert.NotContains(t, string(body), ".CodexAgentEffort")
		delete(sources, agent)
	}
	assert.Empty(t, sources)
}

// Claude reads the fallback tier as the raw text after "model:" in the agent
// frontmatter; the table reads the decoded YAML value. They must agree.
func TestLoadComposeAgentSources_ClaudeFrontmatterModel_MatchesFallbackTier(t *testing.T) {
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)

	for agent, source := range sources {
		data, err := contentfs.FS.ReadFile("agents/" + agent + ".md")
		require.NoError(t, err)
		lines := strings.Split(string(data), "\n")
		require.Equal(t, "---", lines[0], "%s has no frontmatter", agent)
		claudeModel := ""
		for _, line := range lines[1:] {
			if line == "---" {
				break
			}
			if value, ok := strings.CutPrefix(line, "model:"); ok {
				claudeModel = strings.TrimSpace(value)
			}
		}
		assert.Equal(t, source.FallbackTier, claudeModel, agent)
	}
}

func TestLoadComposeAgentSourcesFrom_SourceVariants_MatchCodexTransform(t *testing.T) {
	fsys := fstest.MapFS{
		"agents/quiet.md":  {Data: []byte("---\nname: quiet\nmodel: haiku\n---\nbody\n")},
		"agents/loud.md":   {Data: []byte("---\nname: loud\nmodel: fable\neffort: XHigh\n---\nbody\n")},
		"agents/notes.txt": {Data: []byte("not an agent")},
	}

	sources, err := loadComposeAgentSourcesFrom(fsys)

	require.NoError(t, err)
	assert.Equal(t, map[string]composeAgentSource{
		"quiet": {FallbackTier: "haiku", CodexEffort: "medium"},
		"loud":  {FallbackTier: "fable", CodexEffort: "xhigh"},
	}, sources)
	parsed, err := pkgcontent.LoadAgentSourcesFromFS(fsys, "agents")
	require.NoError(t, err)
	for _, src := range parsed {
		rendered := pkgcontent.TransformAgentForCodex(src)
		assert.Contains(t, rendered, src.Meta.Name)
		assert.NotContains(t, rendered, "model =")
		assert.NotContains(t, rendered, "model_reasoning_effort =")
	}
}

func TestLoadComposeAgentSourcesFrom_MissingAgentsDir_ReturnsError(t *testing.T) {
	_, err := loadComposeAgentSourcesFrom(fstest.MapFS{})

	assert.ErrorContains(t, err, "agents")
}

// composeFullCatalog advertises low–max on every rung, so a declared effort
// survives resolution and the cell shows which effort the source declared.
const composeFullCatalog = `{"models":[` +
	`{"slug":"gpt-6-astra","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"},{"effort":"ultra"}]},` +
	`{"slug":"gpt-6.1-sol","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}]},` +
	`{"slug":"gpt-6-luna","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}]}]}`

// Every Codex cell the table computes — sources, the ForProvider(codex) view,
// and the run snapshot through codex.ResolveAgentProfile — equals what the real
// adapter writes when that run generates with the same snapshot.
func TestComposeAgentSources_CodexCells_MatchGeneratedAgentFiles(t *testing.T) {
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)
	stubComposeCatalogProbe(t, composeFullCatalog, nil)

	gapped := func(cfg *config.HarnessConfig) {
		// A partial custom preset: missing agents fall back to their source tier.
		cfg.Quality.Presets["custom"] = config.QualityPreset{Agents: map[string]string{
			"planner": "fable", "reviewer": "haiku", "annotator": "haiku", "executor": "opus",
		}}
		cfg.Quality.Providers = map[string]string{config.QualityProviderCodex: "custom"}
	}
	historicalUltra := func(cfg *config.HarnessConfig) {
		cfg.Quality.Default = "ultra"
		cfg.Quality.SupervisorModelPolicy = config.SupervisorModelPolicyQuality
		cfg.Quality.Presets["ultra"] = config.QualityPreset{Agents: map[string]string{
			"planner": "opus", "executor": "opus", "validator": "opus", "tester": "opus",
			"reviewer": "opus", "architect": "opus", "spec-writer": "opus", "security-auditor": "opus",
			"debugger": "opus", "explorer": "opus", "devops": "opus",
		}}
	}
	fixtures := []struct {
		name string
		edit func(*config.HarnessConfig)
	}{
		{"balanced default", func(*config.HarnessConfig) {}},
		{"historical ultra with gaps", historicalUltra},
		{"codex override to a partial custom preset", gapped},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			installComposeFakeCodex(t, composeCatalogA)
			dir := t.TempDir()
			cfg := composeSnapshotConfig("balanced", "codex")
			fixture.edit(cfg)
			snapshot := captureComposeSnapshot(context.Background(), cfg)

			supported, err := updateHarnessPlatformWith(context.Background(), dir, "codex", cfg, snapshot)
			require.True(t, supported)
			require.NoError(t, err)

			codexView := cfg.Quality.ForProvider(config.QualityProviderCodex)
			for _, agent := range config.CanonicalAgentNames() {
				source := sources[agent]
				cell, err := codex.ResolveAgentProfile(codexView, snapshot.codexCatalog, agent, source.FallbackTier, source.CodexEffort)
				require.NoError(t, err, agent)
				assert.Equal(t, cell.Effective, readComposeCodexProfile(t, dir, agent), agent)
				assert.Equal(t, config.CodexProfile{}, cell.Effective, agent)
				assert.Equal(t, config.CodexResolutionSessionModel, cell.Reason, agent)
			}
		})
	}
}
