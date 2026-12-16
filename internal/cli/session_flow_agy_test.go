package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSessionFlowAgy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX executable fixture")
	}
	root, bin := t.TempDir(), t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", root).Run())
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	require.NoError(t, os.WriteFile(filepath.Join(root, "input.txt"), []byte("original"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(bin, "agy"), []byte(`#!/bin/sh
set -eu
test "$1" = --sandbox
test "$2" = --disable-slash-commands
test "$3" = --output-format
test "$4" = stream-json
case "$5" in -p=*inspect*) ;; *) exit 10;; esac
test "$(cat input.txt)" = original
test ! -e .git
echo changed > input.txt
echo '{"event":"step_update","step_update":{"usage":{"total_tokens":30}}}'
echo '{"event":"result","result":{"status":"SUCCESS","response":"inspected","usage":{"input_tokens":20,"output_tokens":10,"thinking_tokens":3,"cache_read_tokens":2,"total_tokens":30}}}'
`), 0700))
	run := func(args ...string) (string, error) { return runFlowTest(t, root, newSessionCmd(), args...) }
	_, err := run("checkpoint", "x", "--request", "inspect")
	require.NoError(t, err)
	_, err = run("run", "x", "--agent", "agy", "--fallback", "antigravity-cli")
	require.Error(t, err)
	out, err := run("run", "x", "--agent", "agy", "--json")
	require.NoError(t, err, out)
	require.Contains(t, out, "inspected")
	require.Contains(t, out, `"tokens": 30`)
	original, err := os.ReadFile(filepath.Join(root, "input.txt"))
	require.NoError(t, err)
	require.Equal(t, "original", string(original))
	work := func(args ...string) (string, error) { return runFlowTest(t, root, newWorkCmd(), args...) }
	_, err = work("claim", "w", "--owner", "qa", "--request", "inspect", "--path", "input.txt")
	require.NoError(t, err)
	out, err = work("run", "w", "--agent", "antigravity-cli", "--owner", "qa")
	require.NoError(t, err, out)
	require.Contains(t, out, "provider=agy")
}

func TestSessionFlowAgyDenialAndFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX executable fixture")
	}
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	require.NoError(t, os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\ncat >/dev/null\necho '{\"type\":\"result\",\"result\":\"fallback-ok\"}'\n"), 0700))
	for _, tc := range []struct {
		response string
		retry    bool
	}{
		{`{"event":"result","result":{"status":"SUCCESS","response":"ok","denied_actions":[{"action":"write_file"}]}}`, false},
		{`{"event":"result","result":{"status":"ERROR","error":"quota exceeded"}}`, true},
		{`{"event":"step_update","step_update":{"text_delta":"done"}}`, false},
	} {
		root := t.TempDir()
		require.NoError(t, exec.Command("git", "init", "-q", root).Run())
		require.NoError(t, os.WriteFile(filepath.Join(bin, "agy"), []byte("#!/bin/sh\necho '"+tc.response+"'\n"), 0700))
		_, err := runFlowTest(t, root, newSessionCmd(), "checkpoint", "--request", "inspect")
		require.NoError(t, err)
		out, err := runFlowTest(t, root, newSessionCmd(), "run", "--agent", "gemini", "--fallback", "claude")
		if tc.retry {
			require.NoError(t, err, out)
			require.Contains(t, out, "fallback-ok")
		} else {
			require.Error(t, err, out)
			require.NotContains(t, out, "fallback-ok")
		}
	}
}
