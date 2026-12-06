package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUXConf_GateModeAndValidation(t *testing.T) {
	assert.Equal(t, UXGateBlock, UXConf{}.GateMode(), "unset blocks")
	assert.Equal(t, UXGateWarn, UXConf{Gate: "warn"}.GateMode())
	assert.NoError(t, UXConf{Gate: "off", ScreenGlobs: []string{"src/**/Screen.tsx"}}.Validate())
	assert.ErrorContains(t, UXConf{Gate: "strict"}.Validate(), "ux.gate")
	assert.ErrorContains(t, UXConf{ScreenGlobs: []string{""}}.Validate(), "screen_globs")
}

// The key loads through the strict loader, and a bad value is refused there.
func TestUXConf_LoadsFromAutopusYAML(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "autopus.yaml"), []byte(body), 0o644))
	}
	base := "mode: full\nproject_name: x\nplatforms: [claude-code]\n"
	write(base + "ux:\n  gate: warn\n  screen_globs: [\"src/features/**/Screen.tsx\"]\n")
	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, "warn", cfg.UX.GateMode())
	assert.Equal(t, []string{"src/features/**/Screen.tsx"}, cfg.UX.ScreenGlobs)

	write(base + "ux:\n  gate: sometimes\n")
	_, err = Load(dir)
	assert.ErrorContains(t, err, "ux.gate")
	write(base + "ux:\n  gaet: warn\n")
	_, err = Load(dir)
	assert.Error(t, err, "a misspelled key is rejected")
}

// The defaults never write the key: an older binary rejects unknown keys.
func TestUXConf_DefaultConfigDoesNotWriteTheKey(t *testing.T) {
	assert.Equal(t, UXConf{}, DefaultFullConfig("x").UX)
}
