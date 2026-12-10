package config

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestHistoricalQualityPresets_RowsMatchShippedLayouts fixes every registry row
// against SPEC-MODELUX-001's Historical Preset Registry table: preset, commit,
// runtime-standard mark, and the exact shipped agent map.
func TestHistoricalQualityPresets_RowsMatchShippedLayouts(t *testing.T) {
	want := map[string]struct {
		preset          string
		commit          string
		runtimeStandard bool
		agents          map[string]string
	}{
		"HB1": {preset: "balanced", commit: "c95806e2", agents: shippedBalancedHB1},
		"HB2": {preset: "balanced", commit: "c21f7316", runtimeStandard: true, agents: shippedBalancedHB2},
		"HB4": {preset: "balanced", commit: "aaeae52d", agents: shippedBalancedHB4},
		"HB5": {preset: "balanced", commit: "001830fd", runtimeStandard: true, agents: shippedBalancedHB5},
		"HB6": {preset: "balanced", commit: "fbe502c0", runtimeStandard: true, agents: shippedBalancedHB6},
		"HB7": {preset: "balanced", commit: "28c5bc4d", runtimeStandard: true, agents: shippedBalancedHB7},
		"HB8": {preset: "balanced", commit: "a04cd8e6", runtimeStandard: true, agents: shippedBalancedHB8},
		"HU1": {preset: "ultra", commit: "c95806e2", agents: shippedUltraHU1},
		"HU2": {preset: "ultra", commit: "aaeae52d", agents: shippedUltraHU2},
		"HU3": {preset: "ultra", commit: "001830fd", agents: shippedUltraHU3},
		"HU4": {preset: "ultra", commit: "28c5bc4d", agents: shippedUltraHU4},
	}
	require.Len(t, historicalQualityPresets, len(want))
	for _, row := range historicalQualityPresets {
		expected, ok := want[row.id]
		require.True(t, ok, "unexpected registry row %q", row.id)
		assert.Equal(t, expected.preset, row.preset, row.id)
		assert.Equal(t, expected.commit, row.commit, row.id)
		assert.Equal(t, expected.runtimeStandard, row.runtimeStandard, row.id)
		assert.Equal(t, expected.agents, row.agents, row.id)
		assert.NotEmpty(t, row.shipped, row.id)
	}
}

// TestHistoricalQualityPresets_RowInvariants pins the four REQ-MUX-10 row rules:
// names an Autopus release generated only (the current agents plus the legacy
// ones the verification harness dropped), at most one entry per such agent,
// valid tiers, and never the current default, so classification can never
// confuse a row with an up-to-date file.
func TestHistoricalQualityPresets_RowInvariants(t *testing.T) {
	canonical := append(CanonicalAgentNames(), legacyAgentNames...)
	for _, row := range historicalQualityPresets {
		t.Run(row.id, func(t *testing.T) {
			assert.LessOrEqual(t, len(row.agents), len(canonical))
			for agent, tier := range row.agents {
				assert.Contains(t, canonical, agent)
				normalized, valid := NormalizeQualityTier(tier)
				assert.True(t, valid && normalized == tier, "%s=%q", agent, tier)
			}
			current := DefaultFullConfig("history").Quality.Presets[row.preset].Agents
			require.NotEmpty(t, current, "row %s must name a built-in preset", row.id)
			assert.False(t, maps.Equal(current, row.agents), "row %s equals the current default", row.id)
		})
	}
}

func TestClassifyBuiltinQualityPreset_EveryRegistryRowIsHistorical(t *testing.T) {
	for _, row := range historicalQualityPresets {
		q := QualityConf{Presets: map[string]QualityPreset{row.preset: {Agents: maps.Clone(row.agents)}}}
		status, ok := ClassifyBuiltinQualityPreset(q, row.preset)
		require.True(t, ok, row.id)
		assert.Equal(t, BuiltinQualityPresetHistorical, status.Class, row.id)
		assert.Equal(t, row.id, status.Row, row.id)
		assert.Equal(t, row.runtimeStandard, status.RuntimeStandard, row.id)
	}
}

func TestClassifyBuiltinQualityPreset_CurrentDefaultsAreCurrent(t *testing.T) {
	q := DefaultFullConfig("current").Quality
	for _, name := range []string{"balanced", "ultra"} {
		status, ok := ClassifyBuiltinQualityPreset(q, name)
		require.True(t, ok, name)
		assert.Equal(t, BuiltinQualityPresetStatus{Class: BuiltinQualityPresetCurrent}, status, name)
	}
}

func TestClassifyBuiltinQualityPreset_ExactMatchIgnoringDescription(t *testing.T) {
	ultraWithout := func(agent string) map[string]string {
		agents := maps.Clone(shippedUltraHU1)
		delete(agents, agent)
		return agents
	}
	ultraWith := func(agent, tier string) map[string]string {
		agents := maps.Clone(shippedUltraHU1)
		agents[agent] = tier
		return agents
	}
	currentWith := func(name, agent, tier string) map[string]string {
		agents := maps.Clone(DefaultFullConfig("custom").Quality.Presets[name].Agents)
		if tier == "" {
			delete(agents, agent)
		} else {
			agents[agent] = tier
		}
		return agents
	}
	executorPromotion := maps.Clone(shippedBalancedHB2) // 0cb6296b never shipped alone
	executorPromotion["executor"] = "opus"
	tests := []struct {
		name        string
		preset      string
		value       QualityPreset
		wantClass   BuiltinQualityPresetClass
		wantRow     string
		wantStd     bool
		wantDiffers int
	}{
		{name: "description-only edit of HB2", preset: "balanced",
			value:     QualityPreset{Description: "my words", Agents: maps.Clone(shippedBalancedHB2)},
			wantClass: BuiltinQualityPresetHistorical, wantRow: "HB2", wantStd: true,
			wantDiffers: canonicalDiffs("balanced", shippedBalancedHB2)},
		{name: "HU1 without devops", preset: "ultra", value: QualityPreset{Agents: ultraWithout("devops")},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: canonicalDiffs("ultra", ultraWithout("devops"))},
		{name: "HU1 with an invalid tester tier", preset: "ultra",
			value:     QualityPreset{Agents: ultraWith("tester", "gpt")},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: canonicalDiffs("ultra", ultraWith("tester", "gpt"))},
		{name: "current balanced missing one agent", preset: "balanced",
			value:     QualityPreset{Agents: currentWith("balanced", "ux-validator", "")},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: 1},
		{name: "current balanced with one moved agent", preset: "balanced",
			value:     QualityPreset{Agents: currentWith("balanced", "frontend-specialist", "fable")},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: 1},
		{name: "current ultra with a non-canonical spelling", preset: "ultra",
			value:     QualityPreset{Agents: currentWith("ultra", "ux-validator", "Opus")},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: 1},
		{name: "current ultra with an extra agent", preset: "ultra",
			value:     QualityPreset{Agents: currentWith("ultra", "my-agent", "opus")},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: 0},
		{name: "balanced written with an ultra row", preset: "balanced",
			value:     QualityPreset{Agents: maps.Clone(shippedUltraHU2)},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: canonicalDiffs("balanced", shippedUltraHU2)},
		{name: "ultra written with a balanced row", preset: "ultra",
			value:     QualityPreset{Agents: maps.Clone(shippedBalancedHB4)},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: canonicalDiffs("ultra", shippedBalancedHB4)},
		{name: "unshipped executor promotion", preset: "balanced", value: QualityPreset{Agents: executorPromotion},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: canonicalDiffs("balanced", executorPromotion)},
		{name: "preset without agents", preset: "balanced", value: QualityPreset{Description: "empty"},
			wantClass: BuiltinQualityPresetCustomized, wantDiffers: len(CanonicalAgentNames())},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			q := QualityConf{Default: "ultra", Presets: map[string]QualityPreset{test.preset: test.value}}
			status, ok := ClassifyBuiltinQualityPreset(q, test.preset)
			require.True(t, ok)
			assert.Equal(t, test.wantClass, status.Class)
			assert.Equal(t, test.wantRow, status.Row)
			assert.Equal(t, test.wantStd, status.RuntimeStandard)
			assert.Equal(t, test.wantDiffers, status.Differs)
		})
	}
}

func TestClassifyBuiltinQualityPreset_AbsentAndNonBuiltinNames(t *testing.T) {
	q := QualityConf{Default: "custom", Presets: map[string]QualityPreset{
		"custom": {Agents: map[string]string{"planner": "fable"}},
	}}
	status, ok := ClassifyBuiltinQualityPreset(q, "balanced")
	require.True(t, ok)
	assert.Equal(t, BuiltinQualityPresetAbsent, status.Class)
	assert.Equal(t, len(CanonicalAgentNames()), status.Differs)

	status, ok = ClassifyBuiltinQualityPreset(QualityConf{}, "ultra")
	require.True(t, ok)
	assert.Equal(t, BuiltinQualityPresetAbsent, status.Class)

	for _, name := range []string{"custom", "Balanced", " ultra", ""} {
		_, ok := ClassifyBuiltinQualityPreset(q, name)
		assert.False(t, ok, "%q is not a built-in preset name", name)
	}
}

// TestClassifyBuiltinQualityPreset_DecodedRepositoryFileIsHistorical decodes
// the quality block this repository's autopus.yaml carried when the SPEC was
// written (fixture R): balanced is HB2 and ultra is HU1.
func TestClassifyBuiltinQualityPreset_DecodedRepositoryFileIsHistorical(t *testing.T) {
	const fixture = `
default: ultra
supervisor_model_policy: quality
presets:
    balanced:
        description: 핵심 분석은 Opus, 기본 작업은 Sonnet. Haiku 미사용.
        agents:
            architect: opus
            debugger: sonnet
            devops: sonnet
            executor: sonnet
            explorer: sonnet
            planner: opus
            reviewer: sonnet
            security-auditor: opus
            spec-writer: opus
            tester: sonnet
            validator: sonnet
    ultra:
        description: 모든 에이전트를 Opus로 실행. 최고 품질.
        agents:
            architect: opus
            debugger: opus
            devops: opus
            executor: opus
            explorer: opus
            planner: opus
            reviewer: opus
            security-auditor: opus
            spec-writer: opus
            tester: opus
            validator: opus
`
	var q QualityConf
	require.NoError(t, yaml.Unmarshal([]byte(fixture), &q))
	got := map[string]BuiltinQualityPresetStatus{}
	for _, name := range []string{"balanced", "ultra"} {
		status, ok := ClassifyBuiltinQualityPreset(q, name)
		require.True(t, ok, name)
		got[name] = status
	}
	assert.Equal(t, BuiltinQualityPresetStatus{
		Class: BuiltinQualityPresetHistorical, Row: "HB2", RuntimeStandard: true,
		Differs: canonicalDiffs("balanced", shippedBalancedHB2),
	}, got["balanced"])
	assert.Equal(t, BuiltinQualityPresetStatus{
		Class: BuiltinQualityPresetHistorical, Row: "HU1", Differs: canonicalDiffs("ultra", shippedUltraHU1),
	}, got["ultra"])
}

// canonicalDiffs is Differs by its documented definition: the canonical
// agents whose tier in written, absence included, is not the current
// default's. The relative cases above (one missing, one moved, one extra)
// pin that definition with literals; this keeps the cases that compare a
// whole historical row with today's defaults true when an agent joins or a
// default moves.
func canonicalDiffs(preset string, written map[string]string) int {
	current := DefaultFullConfig("oracle").Quality.Presets[preset].Agents
	n := 0
	for _, agent := range CanonicalAgentNames() {
		w, inWritten := written[agent]
		c, inCurrent := current[agent]
		if inWritten != inCurrent || w != c {
			n++
		}
	}
	return n
}
