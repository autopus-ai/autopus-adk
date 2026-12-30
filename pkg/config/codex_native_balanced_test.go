package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCodexNativeQualitySettingsNeverSelectAnAgentModel(t *testing.T) {
	for _, mode := range []string{"balanced", "ultra", "custom"} {
		q := DefaultFullConfig("quality").Quality
		q.Default = mode
		q.Presets[mode] = QualityPreset{Agents: map[string]string{"frontend-specialist": "fable"}, Efforts: map[string]string{"frontend-specialist": "high"}}
		for _, name := range append(RoleNames(), "frontend_specialist", "custom-agent") {
			got := q.CodexAgentProfile(name, "opus", "max")
			require.Equal(t, CodexProfile{}, got, name)
		}
		require.Equal(t, "fable", q.Presets[mode].Agents["frontend-specialist"])
	}
}
