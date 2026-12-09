package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// legacyRouterBlock is the shape of the router and telemetry blocks that
// autopus.yaml files written before 2026-08 still carry.
const legacyRouterBlock = `router:
  strategy: category
  tiers:
    fast: claude-haiku-4-6
    smart: claude-opus-4-6
  categories:
    review: smart
  intent_gate: true
telemetry:
  enabled: true
  retention_days: 30
  cost_tracking: true
`

// A file that still holds the retired top-level blocks loads, and the load
// reports them so the CLI can point at "auto update".
func TestLoad_ToleratesAndReportsRetiredTopLevelBlocks(t *testing.T) {
	reports := recordRetiredKeys(t)

	cfg, err := Load(writeStrictConfig(t, strictBaseConfig+legacyRouterBlock))
	require.NoError(t, err)
	assert.Equal(t, "strict", cfg.ProjectName)
	assert.Equal(t, [][]string{{"router", "telemetry"}}, *reports)
}

// The positive control: a key that was never in the schema still fails, so
// the tolerance above is the retired list at work, not a lax decoder.
func TestLoad_StillRejectsAnUnknownTopLevelBlock(t *testing.T) {
	_, err := Load(writeStrictConfig(t, strictBaseConfig+"routr:\n  strategy: category\n"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "routr")
}
