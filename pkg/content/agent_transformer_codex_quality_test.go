package content_test

import (
	"bytes"
	"testing"
	"text/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/content"
)

func TestCodexTemplateDoesNotRouteBySourceMetadata(t *testing.T) {
	for _, tier := range []string{"fable", "opus", "sonnet", "haiku", ""} {
		src := codexProfileSource("frontend-specialist", tier, "max")
		rendered := renderCodexAgentTemplate(t, content.TransformAgentForCodex(src), config.DefaultFullConfig("example").Quality)
		require.Contains(t, rendered, `name = "frontend-specialist"`)
		require.NotContains(t, rendered, "\nmodel =")
		require.NotContains(t, rendered, "model_reasoning_effort")
		require.NotContains(t, rendered, "Source effort default")
	}
}

func TestTransformAgentForCodex_OmitsRuntimeDefaultProfile(t *testing.T) {
	t.Parallel()

	source := codexProfileSource("executor", "sonnet", "medium")
	got := renderCodexAgentTemplateData(t, content.TransformAgentForCodex(source), codexAgentRenderData{
		ProjectName: "test-project",
		IsFullMode:  true,
		OmitProfile: true,
	})

	assert.NotContains(t, got, "model =")
	assert.NotContains(t, got, "model_reasoning_effort =")
}

func codexProfileSource(name, model, effort string) content.AgentSource {
	return content.AgentSource{
		Meta: content.AgentSourceMeta{
			Name:        name,
			Description: "Codex profile test agent",
			Model:       model,
			Effort:      effort,
		},
	}
}

func renderCodexAgentTemplate(t *testing.T, source string, quality config.QualityConf) string {
	t.Helper()

	return renderCodexAgentTemplateData(t, source, codexAgentRenderData{
		ProjectName: "test-project",
		IsFullMode:  true,
		Quality:     quality,
	})
}

func renderCodexAgentTemplateData(t *testing.T, source string, data codexAgentRenderData) string {
	t.Helper()

	tmpl, err := template.New("agent").Parse(source)
	require.NoError(t, err)

	var output bytes.Buffer
	err = tmpl.Execute(&output, data)
	require.NoError(t, err)
	return output.String()
}

type codexAgentRenderData struct {
	ProjectName string
	IsFullMode  bool
	Quality     config.QualityConf
	OmitProfile bool
}

func (d codexAgentRenderData) CodexAgentModel(agentName, sourceTier, declaredEffort string) string {
	if d.OmitProfile {
		return ""
	}
	return d.Quality.CodexAgentProfile(agentName, sourceTier, declaredEffort).Model
}

func (d codexAgentRenderData) CodexAgentEffort(agentName, sourceTier, declaredEffort string) string {
	if d.OmitProfile {
		return ""
	}
	return d.Quality.CodexAgentEffort(agentName, sourceTier, declaredEffort)
}
