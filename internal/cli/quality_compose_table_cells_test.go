package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// Native role previews must not depend on catalog availability.
func TestComposeTableNativeCellsIgnoreCatalogAvailability(t *testing.T) {
	for _, fixture := range []string{"R", "D"} {
		want := composeTableFor(t, fixture, "CAT-A").layout("ko", nil)
		for _, catalog := range []string{"CAT-B", "CAT-C", "CAT-D"} {
			got := composeTableFor(t, fixture, catalog).layout("ko", nil)
			assert.Equal(t, want, got)
			assert.Equal(t, "세션 모델", composeTableRowTexts(t, got, "reviewer")[4])
		}
	}
}

// Only changed preset metadata gets a star.
func TestComposeTable_ChangedCellsCarryStar(t *testing.T) {
	before := composeTableFor(t, "D", "CAT-A")
	after := composeTableFor(t, "K", "CAT-A")
	layout := after.layout("ko", &before)

	assert.Equal(t, []string{"haiku*", "세션 모델", "세션 모델"}, composeTableRowTexts(t, layout, "frontend-specialist")[2:5])
	for _, row := range layout.rows {
		assert.Equal(t, "세션 모델", row[4])
	}
	assert.Equal(t, "* = 바뀌는 칸", layout.footer[len(layout.footer)-1])

	unchanged := after.layout("ko", &after)
	for _, row := range unchanged.rows {
		for _, cell := range row {
			assert.False(t, strings.HasSuffix(cell, "*"), "%s: %q", row[1], cell)
		}
	}
}

// Refreshing a preset leaves both tools on the session model.
func TestComposeTable_HistoricalRefreshRetainsSessionModels(t *testing.T) {
	before := composeTableFor(t, "R", "CAT-A")
	cfg := composeTableFixture(t, "R")
	defaults := config.DefaultFullConfig("p").Quality.Presets
	cfg.Quality.Presets = map[string]config.QualityPreset{"balanced": defaults["balanced"], "ultra": defaults["ultra"]}
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)
	after := buildComposeTable(cfg, composeTableSnapshot(t, "CAT-A"), sources)

	for _, row := range after.layout("ko", &before).rows {
		assert.Equal(t, []string{"세션 모델", "세션 모델"}, row[3:5])
	}
}

// REQ-MUX-18: a Claude override names its preset in the Claude header and
// drives the Claude cells; an override naming no preset is not in force.
func TestComposeTable_ClaudeOverrideHeader(t *testing.T) {
	cfg := composeTableFixture(t, "D")
	cfg.Quality.Providers = map[string]string{config.QualityProviderClaude: "ultra"}
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)
	layout := buildComposeTable(cfg, composeTableSnapshot(t, "CAT-A"), sources).layout("ko", nil)

	assert.Equal(t, "Claude Code (개별 설정: ultra)", layout.header[3])
	assert.Equal(t, "Codex", layout.header[4])
	assert.Equal(t, "세션 모델", composeTableRowTexts(t, layout, "reviewer")[3])
	assert.Equal(t, "세션 모델", composeTableRowTexts(t, layout, "reviewer")[4])

	cfg.Quality.Providers = map[string]string{config.QualityProviderClaude: "missing"}
	layout = buildComposeTable(cfg, composeTableSnapshot(t, "CAT-A"), sources).layout("ko", nil)
	assert.Equal(t, "Claude Code", layout.header[3])
}

// Trust Model: text from autopus.yaml is printed with control characters
// escaped, so a preset name cannot drive the terminal.
func TestComposeTable_EscapesUserDerivedText(t *testing.T) {
	cfg := composeTableFixture(t, "D")
	name := "evil\x1b[31m\x07"
	cfg.Quality.Presets[name] = cfg.Quality.Presets["ultra"]
	cfg.Quality.Providers = map[string]string{config.QualityProviderCodex: name}
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)
	var out bytes.Buffer
	require.NoError(t, buildComposeTable(cfg, composeTableSnapshot(t, "CAT-A"), sources).render(&out, "ko", nil))

	assert.NotContains(t, out.String(), "\x1b")
	assert.NotContains(t, out.String(), "\x07")
	assert.Contains(t, out.String(), `Codex (개별 설정: evil\x1b[31m\a)`)
}

// REQ-MUX-22: English labels outside the ko locale; raw values are the same.
func TestComposeTable_EnglishLabels(t *testing.T) {
	r := composeTableFor(t, "R", "CAT-A").layout("en", nil)
	assert.Equal(t, []string{"Group", "Agent", "Tier", "Claude Code", "Codex", "OMP", "OpenCode", "Antigravity"}, r.header)
	assert.Equal(t, []string{"Verification·Review", "qa-explorer", "default(opus)", "session model", "session model",
		"platform default", "platform default", "platform default"}, composeTableRowTexts(t, r, "qa-explorer"))
	assert.Contains(t, strings.Join(r.footer, " "), "session model")

	x := composeTableFor(t, "X", "CAT-A").layout("en", nil)
	assert.Equal(t, "invalid→sonnet", composeTableRowTexts(t, x, "ux-validator")[2])
}

// Table Cell Contract footer: a project whose installed platforms bind no
// per-agent model says so instead of showing a column of defaults only.
func TestComposeTable_NoPerAgentPlatformFooter(t *testing.T) {
	cfg := composeTableFixture(t, "D")
	cfg.Platforms = []string{"opencode", "antigravity-cli", "omp"}
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)
	layout := buildComposeTable(cfg, composeTableSnapshot(t, "CAT-A"), sources).layout("ko", nil)

	assert.Equal(t, []string{"그룹", "에이전트", "등급", "OMP", "OpenCode", "Antigravity"}, layout.header)
	assert.Equal(t, []string{"설치된 플랫폼은 에이전트별 모델을 쓰지 않습니다"}, layout.footer)
}

// Columns line up in terminal cells even though Korean runes are two cells
// wide: every row places its second column at the same display offset.
func TestComposeTable_ColumnsAlignInTerminalCells(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, composeTableFor(t, "R", "CAT-A").render(&out, "ko", nil))
	lines := strings.Split(out.String(), "\n")

	offsets := map[int]bool{}
	for _, line := range lines[:1+len(config.CanonicalAgentNames())] {
		prefix, _, found := strings.Cut(line, "  ")
		require.True(t, found, line)
		rest := strings.TrimLeft(line[len(prefix):], " ")
		offsets[composeTableTextWidth(line[:len(line)-len(rest)])] = true
	}
	assert.Len(t, offsets, 1, "agent column starts at one display offset")
	assert.Equal(t, 4, composeTableTextWidth("한글"))
	assert.Equal(t, 3, composeTableTextWidth("a·b"))
}

// Neither an unrelated model nor a mismatched effort changes inheritance.
func TestComposeTable_RuntimeDefaultNotationMatchesGeneration(t *testing.T) {
	cases := []struct {
		name, catalog string
	}{
		{
			name:    "no model",
			catalog: `{"models":[{"slug":"gpt-6-luna","supported_reasoning_levels":[{"effort":"max"}]}]}`,
		},
		{
			name: "no effort",
			catalog: `{"models":[{"slug":"gpt-6.1-sol","supported_reasoning_levels":[{"effort":"ultra"}]},` +
				`{"slug":"gpt-6-astra","supported_reasoning_levels":[{"effort":"ultra"}]}]}`,
		},
	}
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := composeTableFixture(t, "R2")
			snapshot := driftGenerationSnapshot{codexCatalog: []byte(tc.catalog), codexCatalogFixed: true}
			table := buildComposeTable(cfg, snapshot, sources)
			layout := table.layout("ko", nil)

			assert.Equal(t, "세션 모델", composeTableRowTexts(t, layout, "reviewer")[4])
			assert.NotContains(t, strings.Join(layout.footer, " "), "Codex 기본 세션")
			dir, codexErr := generateComposeTableOracle(t, cfg, snapshot)
			require.NoError(t, codexErr)
			for _, row := range table.rows {
				assert.Equal(t, readComposeCodexProfile(t, dir, row.agent), row.codex, row.agent)
			}
		})
	}
}

// An OMP profile the generator cannot resolve shows `route 오류` in every OMP
// cell instead of a route the generation would never request.
func TestComposeTable_UnresolvableOMPProfile(t *testing.T) {
	cfg := composeTableFixture(t, "O1")
	cfg.RoleModelPolicy.Profile = "missing"
	sources, err := loadComposeAgentSources()
	require.NoError(t, err)
	layout := buildComposeTable(cfg, composeTableSnapshot(t, "CAT-A"), sources).layout("ko", nil)

	assert.Equal(t, "OMP (요청 route · catalog 확인 전)", layout.header[5])
	for _, row := range layout.rows {
		assert.Equal(t, "route 오류", row[5], row[1])
	}
}
