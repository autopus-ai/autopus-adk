package opencode

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fakeAutoScript stands in for `auto` in the live gate fixture: it logs
// each call, blocks the first stop (stop_hook_active false) and allows the
// answer, and returns a marker notice.
const fakeAutoScript = `#!/bin/sh
in=$(cat)
python3 -I -c 'import json,sys; print(json.dumps({"args": sys.argv[2:], "stdin": sys.argv[1]}))' "$in" "$@" >> "$AUTO_FAKE_LOG"
case "$1 $2" in
  "verify stop")
    case "$in" in
      *'"stop_hook_active":false'*) printf '{"decision":"block","reason":"AUTOPUS_GATE_REASON"}\n' ;;
      *) printf '{}\n' ;;
    esac ;;
  "rules notice") printf '{"additionalContext":"AUTOPUS_NOTICE_MARKER"}\n' ;;
esac
`

// TestNativeOpenCodeV2StopGate runs the generated V2 plugin in the installed
// OpenCode host: the session's finished execution reaches `auto verify stop`
// with a Claude Code Stop payload, a block comes back as the next user turn,
// the answer is judged with stop_hook_active set, and the rule notice
// reaches the system prompt.
func TestNativeOpenCodeV2StopGate(t *testing.T) {
	if os.Getenv("AUTOPUS_OPENCODE_V2_LIVE") != "1" {
		t.Skip("set AUTOPUS_OPENCODE_V2_LIVE=1 for installed OpenCode native gate integration")
	}
	if runtime.GOOS == "windows" {
		t.Skip("native fixture requires POSIX shell/process-group cleanup")
	}
	binary, err := exec.LookPath("opencode")
	require.NoError(t, err)
	python, err := exec.LookPath("python3")
	require.NoError(t, err)
	root := t.TempDir()
	plugin, err := renderHookPluginV2WithGate(nil, openCodeGate{Checks: []string{"stop"}, Notice: true, Timeout: 30 * time.Second})
	require.NoError(t, err)
	pluginDir := filepath.Join(root, ".opencode", "plugins")
	require.NoError(t, os.MkdirAll(pluginDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "autopus-hooks.js"), []byte(plugin), 0o600))
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "auto"), []byte(fakeAutoScript), 0o700))
	autoLog := filepath.Join(t.TempDir(), "auto.jsonl")
	runner, err := filepath.Abs("testdata/native_v2_gate_probe.py")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, python, runner, root, binary, autoLog)
	command.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1", "AUTO_FAKE_LOG="+autoLog,
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	command.Cancel = func() error { return command.Process.Signal(syscall.SIGTERM) }
	command.WaitDelay = 12 * time.Second
	output, err := command.CombinedOutput()
	require.NoError(t, err, "%s", output)
	require.True(t, strings.Contains(string(output), "NATIVE_V2_GATE_PASS"), "%s", output)
}
