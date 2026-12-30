package cli

// SPEC-MODELUX-003 T9 (REQ-MUX3-03; Effort Option Contract): which agents an
// effort select covers, which levels it offers, and which choices store an
// effort, through the form flow of a real session.

import (
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// writeComposeToolPresetFixture saves D with tool bound to its custom preset:
// D's balanced tiers overlaid with tiers.
func writeComposeToolPresetFixture(t *testing.T, provider string, tiers map[string]string) string {
	t.Helper()
	cfg := composeFixtureConfig("claude-code", "codex")
	agents := maps.Clone(cfg.Quality.Presets["balanced"].Agents)
	maps.Copy(agents, tiers)
	name := provider + "-custom"
	cfg.Quality.Presets[name] = config.QualityPreset{Description: "custom", Agents: agents}
	cfg.Quality.Providers = map[string]string{provider: name}
	dir := t.TempDir()
	require.NoError(t, config.Save(dir, cfg))
	return dir
}

// runComposeEffortSession runs a real file session's forms over dir with the
// run's catalog probe answering catalog.
func runComposeEffortSession(t *testing.T, dir, catalog string, lines ...string) string {
	t.Helper()
	composeSessionCatalog(t, catalog)
	_, out, err := runComposeForms(t, newComposeFormSession(t, dir), composeFormOptions{Presets: true}, lines...)
	require.NoError(t, err, out)
	return out
}

// All selected members retain the explicit metadata in the saved preset.
func TestComposeEffortOptions_GoldenClaudeIncludesHaiku(t *testing.T) {
	dir := writeComposeToolPresetFixture(t, "claude", map[string]string{"ux-validator": "haiku"})

	out := runComposeEffortSession(t, dir, "CAT-A",
		"2\n", "2\n", "\n", "\n", "\n", "\n", "4\n", "2\n", "\n")

	menu := composeSelectBlock(t, out, "검증·리뷰 effort ")
	assert.Contains(t, menu, "6. max\n", "the haiku member is offered every level")
	assertComposeTableGolden(t, "effort-claude-haiku.golden", []byte(menu))
	assert.Equal(t, composeEfforts("high", "reviewer", "qa-explorer", "ux-validator"), composeBindLoad(t, dir).Quality.Presets["claude-custom"].Efforts)
}

// A group whose every member is haiku still asks its Claude effort.
func TestComposeEffortOptions_AllHaikuGroupAsksEffort(t *testing.T) {
	dir := writeComposeFixture(t, "claude-code", "codex")

	out := runComposeEffortSession(t, dir, "CAT-A", "2\n", "2\n", "\n", "5\n", "\n", "\n", "\n", "\n")

	assert.Contains(t, out, "검증·리뷰 effort \n")
	assert.Contains(t, out, "프론트엔드 QA effort \n1. 그대로 — -\n2. low\n")
	assert.Contains(t, out, "적용할까요? \n")
}

// Codex preset metadata remains editable without inventing a model.
func TestComposeEffortOptions_CodexKeepsStoredLevelsWithoutBinding(t *testing.T) {
	dir := writeComposeToolPresetFixture(t, "codex", nil)

	// 구성 편집, Codex, 역할 그룹, every tier and effort kept up to 검증·리뷰
	// effort xhigh, 적용.
	out := runComposeEffortSession(t, dir, "CAT-E",
		"2\n", "3\n", "\n", "\n", "\n", "\n", "5\n", "2\n", "\n")

	assert.Contains(t, out, "검증·리뷰 effort \n1. 그대로 — -\n2. low\n3. medium\n4. high\n5. xhigh\n6. max\n7. 이전 프리셋의 effort 지우기\n")
	assert.Equal(t, composeEfforts("xhigh", "reviewer", "qa-explorer", "ux-validator"), composeBindLoad(t, dir).Quality.Presets["codex-custom"].Efforts)
}

// Saving metadata preserves explicit Claude aliases and omits inherited effort.
func TestComposeEffortOptions_EffortMetadataIsSeparateFromGeneration(t *testing.T) {
	dir := writeComposeFixture(t, "claude-code", "codex")

	out := runComposeEffortSession(t, dir, "CAT-A",
		"2\n", "2\n", "\n", "\n", "\n", "\n", "3\n", "2\n", "\n")

	assert.Contains(t, out, "검증·리뷰 effort \n1. 그대로 — -\n2. low\n3. medium\n4. high\n5. xhigh\n6. max\n")
	saved := composeBindLoad(t, dir).Quality
	assert.Equal(t, composeEfforts("medium", "reviewer", "qa-explorer", "ux-validator"), saved.Presets["claude-custom"].Efforts)
	for _, agent := range []string{"qa-explorer", "ux-validator"} {
		_, effort := saved.ClaudeAgentProfile(agent, "sonnet")
		assert.Empty(t, effort)
	}
}

// Clearing an already empty legacy value keeps the file unchanged.
func TestComposeEffortOptions_ClearWithoutOverrideIsNoChange(t *testing.T) {
	dir := writeComposeFixture(t, "claude-code", "codex")
	before := composeSessionHash(t, dir)
	out := runComposeEffortSession(t, dir, "CAT-A", "2\n", "2\n", "\n", "\n", "7\n", "\n", "\n", "\n")
	assert.Contains(t, out, "프론트엔드 QA effort \n1. 그대로 — -\n")
	assert.Contains(t, out, "변경 없음\n")
	assert.Equal(t, before, composeSessionHash(t, dir))
}

func TestComposeEffortOptions_AllToolsTabAsksNoEffort(t *testing.T) {
	dir := writeComposeFixture(t, "claude-code", "codex")

	out := runComposeEffortSession(t, dir, "CAT-A", "2\n", "1\n", "\n", "2\n", "\n", "\n", "\n", "\n", "\n")

	assert.NotContains(t, out, " effort \n")
	assert.Contains(t, out, "적용할까요? \n")
}

// composeSelectBlock is one select of out: its header line and the numbered
// options right after it.
func composeSelectBlock(t *testing.T, out, header string) string {
	t.Helper()
	start := strings.Index(out, header+"\n")
	require.GreaterOrEqual(t, start, 0, "select %q not shown:\n%s", header, out)
	lines := strings.SplitAfter(out[start:], "\n")
	block := lines[0]
	for _, line := range lines[1:] {
		if line == "" || line[0] < '1' || line[0] > '9' {
			break
		}
		block += line
	}
	return block
}
