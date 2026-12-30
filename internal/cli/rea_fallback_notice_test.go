package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

func TestReaFallbackLine_FormTextPerCatalogAndLanguage(t *testing.T) {
	t.Parallel()
	codex := adapter.ReaFallback{Catalog: "Codex", Agent: "reverse-engineer", Requested: "gpt-6.1-sol/xhigh"}
	omp := adapter.ReaFallback{Catalog: "OMP", Agent: "reverse-engineer", Requested: "openai-codex/gpt-6.1-sol"}
	assert.Equal(t, "reverse-engineer: gpt-6.1-sol/xhigh not in Codex catalog → session model", reaFallbackLine(codex, "en"))
	assert.Equal(t, "reverse-engineer: gpt-6.1-sol/xhigh이 Codex catalog에 없어 세션 모델을 씁니다", reaFallbackLine(codex, "ko"))
	assert.Equal(t, "reverse-engineer: openai-codex/gpt-6.1-sol not in catalog → session model", reaFallbackLine(omp, "en"))
	assert.Equal(t, "reverse-engineer: openai-codex/gpt-6.1-sol이 OMP catalog에 없어 세션 모델을 씁니다", reaFallbackLine(omp, "ko"))

	var out bytes.Buffer
	notice := &reaFallbackNotice{out: &out, lang: "en", seen: map[adapter.ReaFallback]bool{}}
	notice.report(codex)
	notice.report(codex)
	notice.report(omp)
	assert.Equal(t, "  "+reaFallbackLine(codex, "en")+"\n  "+reaFallbackLine(omp, "en")+"\n", out.String(),
		"a fact a preview and the apply both report prints once")
}

// A catalog miss is irrelevant when the native CLI owns model selection.
func TestReaFallbackNotice_CodexUpdateInheritsWithoutCatalog(t *testing.T) {
	for _, lang := range []string{"ko", "en"} {
		t.Run(lang, func(t *testing.T) {
			newComposeUpdateRun(t, false, "")
			useComposeLanguage(t, lang)
			dir := writeComposeFixture(t, "claude-code", "codex")
			out, err := runComposeUpdate(t, strings.NewReader(""), "--dir", dir, "--yes")
			require.NoError(t, err, out)
			assert.NotContains(t, out, "qa-explorer: gpt-")
			for _, role := range []string{"qa-explorer", "reviewer"} {
				agent, err := os.ReadFile(filepath.Join(dir, ".codex", "agents", role+".toml"))
				require.NoError(t, err)
				assert.Contains(t, string(agent), `name = "`+role+`"`)
				assert.NotContains(t, string(agent), "\nmodel = ")
				assert.NotContains(t, string(agent), "model_reasoning_effort")
			}
		})
	}
}

func TestReaFallbackNotice_InteractiveUpdateInherits(t *testing.T) {
	newComposeUpdateRun(t, true, "")
	composeSessionCatalog(t, "CAT-B")
	dir := writeComposeFixture(t, "claude-code", "codex")

	out, err := runComposeUpdate(t, strings.NewReader("\n"), "--dir", dir)

	require.NoError(t, err, out)
	assert.NotContains(t, out, "qa-explorer: gpt-")
	agent, err := os.ReadFile(filepath.Join(dir, ".codex", "agents", "qa-explorer.toml"))
	require.NoError(t, err)
	assert.Contains(t, string(agent), `name = "qa-explorer"`)
	assert.NotContains(t, string(agent), "\nmodel = ")
}
