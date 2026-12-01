package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func writeVerifyConfig(t *testing.T, verify string) string {
	t.Helper()
	dir := t.TempDir()
	cfg := DefaultFullConfig("p")
	data, err := yaml.Marshal(cfg)
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(data, &doc))
	var v map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(verify), &v))
	doc["verify"] = v
	data, err = yaml.Marshal(doc)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "autopus.yaml"), data, 0o644))
	return dir
}

func TestVerifyChecks_LoadFromYAML(t *testing.T) {
	dir := writeVerifyConfig(t, `
enabled: true
mutation: {max: 7, budget: 90s, parallel: 3, stop: false, stop_budget: 45s}
hostile:
  main: ./cmd/tool
  timeout: 10s
  commands:
    - {name: "verify stop", args: ["--last"], paths: ["internal/**"]}
`)
	cfg, err := Load(dir)
	require.NoError(t, err)
	m, h := cfg.Verify.Mutation, cfg.Verify.Hostile
	assert.Equal(t, 7, m.Max)
	assert.Equal(t, 90*time.Second, Duration(m.Budget, time.Minute))
	assert.False(t, m.IsStopEnabled())
	assert.Equal(t, "./cmd/tool", h.Main)
	require.Len(t, h.Commands, 1)
	assert.Equal(t, []string{"--last"}, h.Commands[0].Args)
	assert.True(t, MutationConf{}.IsStopEnabled(), "unset stop means on")
}

func TestVerifyChecks_RejectBadDurationsAndNamelessCommands(t *testing.T) {
	_, err := Load(writeVerifyConfig(t, "mutation: {budget: soon}"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "verify.mutation.budget")
	_, err = Load(writeVerifyConfig(t, "hostile: {commands: [{args: [x]}]}"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "needs a name")
	_, err = Load(writeVerifyConfig(t, "mutation: {budget: 2m}"))
	require.NoError(t, err, "positive control: a valid duration loads")
}
