package claude

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	contentfs "github.com/insajin/autopus-adk/content"
)

func TestStatusLineSettings_RefreshOnlyForTheAutopusScript(t *testing.T) {
	assert.Equal(t, claudeStatusLineRefresh, defaultClaudeStatusLine()["refreshInterval"])
	assert.NotContains(t, defaultClaudeCombinedStatusLine(), "refreshInterval")

	// A refresh the user set on the managed entry is kept.
	got := projectClaudeStatusLine(map[string]any{"command": autopusClaudeStatusLineCommand, "refreshInterval": float64(12)},
		defaultClaudeStatusLine())
	assert.Equal(t, float64(12), got["refreshInterval"])
	got = projectClaudeStatusLine(nil, defaultClaudeStatusLine())
	assert.Equal(t, claudeStatusLineRefresh, got["refreshInterval"])

	// The refresh an earlier version wrote moves to the current one.
	require.NotEqual(t, claudeStatusLineRefreshBefore, claudeStatusLineRefresh)
	got = projectClaudeStatusLine(map[string]any{"command": autopusClaudeStatusLineCommand,
		"refreshInterval": float64(claudeStatusLineRefreshBefore)}, defaultClaudeStatusLine())
	assert.Equal(t, claudeStatusLineRefresh, got["refreshInterval"])
}

func TestStatusLineScript_CallsInflight(t *testing.T) {
	a := NewWithRoot(t.TempDir())
	files, err := a.prepareStatuslineFiles(nil)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(".claude", "statusline.sh"), files[0].TargetPath)
	assert.Contains(t, string(files[0].Content), "| auto statusline inflight 2>/dev/null || true)")
}

// runStatusScript runs the shipped statusline.sh with a fake auto on PATH.
func runStatusScript(t *testing.T, fakeAuto string) string {
	t.Helper()
	bin := t.TempDir()
	script, err := contentfs.FS.ReadFile("statusline.sh")
	require.NoError(t, err)
	path := filepath.Join(bin, "statusline.sh")
	require.NoError(t, os.WriteFile(path, script, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(bin, "auto"), []byte("#!/bin/sh\n"+fakeAuto+"\n"), 0o755))
	cmd := exec.Command("bash", path)
	// A fake curl keeps the version check offline.
	require.NoError(t, os.WriteFile(filepath.Join(bin, "curl"), []byte("#!/bin/sh\nexit 1\n"), 0o755))
	cmd.Env = append(os.Environ(), "PATH="+bin+":/usr/bin:/bin:/opt/homebrew/bin:/usr/local/bin", "HOME="+t.TempDir())
	cmd.Stdin = strings.NewReader(`{"session_id":"s","model":{"display_name":"Opus"},"context_window":{"used_percentage":10}}`)
	out, err := cmd.Output()
	require.NoError(t, err, "the statusline must not fail")
	return string(out)
}

func TestStatusLineScript_AppendsInflightSegment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash script")
	}
	for _, tool := range []string{"bash", "jq", "bc"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}
	segment := `case "$1 $2" in "statusline inflight") cat >/dev/null; printf '⏳ 2 in flight · go test \\n x';; *) echo 1.0.0;; esac`
	out := runStatusScript(t, segment)
	assert.Contains(t, out, "│ ⏳ 2 in flight · go test \\n x\n", "the segment is appended and its backslash printed literally")
	for _, seg := range []string{"◷ 1 in flight · go test", "⚠ 2 stalled · lint"} {
		out = runStatusScript(t, `case "$1 $2" in "statusline inflight") cat >/dev/null; printf '`+seg+`';; *) echo 1.0.0;; esac`)
		assert.Contains(t, out, "│ "+seg+"\n", "a turning or stalled segment is appended too")
	}

	// Silence or a failing auto leaves the line without the segment.
	for _, fake := range []string{
		`case "$1" in statusline) cat >/dev/null;; *) echo 1.0.0;; esac`,
		`case "$1" in statusline) echo broken >&2; exit 3;; *) echo 1.0.0;; esac`,
		// An older auto without the command prints its help and exits 0.
		`case "$1" in statusline) printf 'Autopus-ADK help\n\nUsage:\n  auto [command]\n';; *) echo 1.0.0;; esac`,
	} {
		out := runStatusScript(t, fake)
		assert.Contains(t, out, "Opus", "the line is still printed")
		assert.NotContains(t, out, "⏳")
		assert.True(t, strings.HasSuffix(strings.TrimRight(out, "\n"), "↑0\x1b[0m"), "%q", out)
	}
}
