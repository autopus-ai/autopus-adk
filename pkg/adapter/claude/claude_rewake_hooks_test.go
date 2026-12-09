package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// settingsHandlers returns every handler of one event in the generated
// settings.json, keyed by command.
func settingsHandlers(t *testing.T, root, event string) map[string]map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, ".claude", "settings.json"))
	require.NoError(t, err)
	var doc struct {
		Hooks map[string][]struct {
			Hooks []map[string]any `json:"hooks"`
		} `json:"hooks"`
	}
	require.NoError(t, json.Unmarshal(data, &doc))
	out := map[string]map[string]any{}
	for _, entry := range doc.Hooks[event] {
		for _, h := range entry.Hooks {
			cmd, _ := h["command"].(string)
			out[cmd] = h
		}
	}
	return out
}

// The rewake Stop hook is registered async with a timeout that covers its
// wait, next to the synchronous gate, and the TeammateIdle hook beside them;
// update keeps one of each, and hooks.verify_stop: false removes both.
func TestGenerate_RewakeAndTeammateIdleHooks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root := t.TempDir()
	cfg := config.DefaultFullConfig("rewake")
	a := NewWithRoot(root)
	_, err := a.Generate(ctx, cfg)
	require.NoError(t, err)
	_, err = a.Update(ctx, cfg)
	require.NoError(t, err)

	stop := settingsHandlers(t, root, "Stop")
	require.Contains(t, stop, "auto verify stop")
	_, syncAsync := stop["auto verify stop"]["asyncRewake"]
	assert.False(t, syncAsync, "the verification gate stays synchronous")
	rewake := stop["auto verify rewake"]
	require.NotNil(t, rewake)
	assert.Equal(t, true, rewake["asyncRewake"])
	assert.EqualValues(t, 3600, rewake["timeout"])
	idle := settingsHandlers(t, root, "TeammateIdle")
	require.Contains(t, idle, "auto verify teammate-idle")
	assert.EqualValues(t, 10, idle["auto verify teammate-idle"]["timeout"])

	data, err := os.ReadFile(filepath.Join(root, ".claude", "settings.json"))
	require.NoError(t, err)
	var doc struct {
		Hooks map[string][]any `json:"hooks"`
	}
	require.NoError(t, json.Unmarshal(data, &doc))
	assert.Len(t, doc.Hooks["TeammateIdle"], 1, "update keeps one entry")

	off := false
	cfg.Hooks.VerifyStop = &off
	_, err = a.Update(ctx, cfg)
	require.NoError(t, err)
	assert.NotContains(t, settingsHandlers(t, root, "Stop"), "auto verify rewake")
	assert.Empty(t, settingsHandlers(t, root, "TeammateIdle"))
}
