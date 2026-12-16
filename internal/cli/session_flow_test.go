package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func runFlowTest(t *testing.T, root string, c *cobra.Command, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(append([]string{"--dir", root}, args...))
	err := c.ExecuteContext(t.Context())
	return out.String(), err
}

func TestSessionFlowAndWorkCLI(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", root).Run())
	_, err := runFlowTest(t, root, newSessionCmd(), "resume")
	require.ErrorContains(t, err, "checkpoint")
	require.NoDirExists(t, filepath.Join(root, ".autopus"))
	out, err := runFlowTest(t, root, newSessionCmd(), "checkpoint", "--request", "test", "--done", "build", "--next", "review")
	require.NoError(t, err)
	require.Contains(t, out, "review")
	for _, sub := range []string{"status", "resume", "handoff"} {
		out, err = runFlowTest(t, root, newSessionCmd(), sub, "--json")
		require.NoError(t, err)
		require.Contains(t, out, "review")
		require.Contains(t, out, "build")
	}
	work := func(args ...string) (string, error) { return runFlowTest(t, root, newWorkCmd(), args...) }
	_, err = work("claim", "lib", "--owner", "amy", "--path", "src/lib")
	require.NoError(t, err)
	_, err = work("claim", "code", "--owner", "tom", "--path", "src/lib/a.go")
	require.Error(t, err)
	out, err = work("conflicts")
	require.Error(t, err)
	require.Contains(t, out, "tom")
	require.Contains(t, out, "amy")
	_, err = work("release", "lib", "--owner", "amy")
	require.NoError(t, err)
	out, err = work("conflicts")
	require.NoError(t, err)
	require.Contains(t, out, "no conflicts")
}

func TestWorkFlowReadOnlyDispatch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX CLI fixture")
	}
	root, bin := t.TempDir(), t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", root).Run())
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	require.NoError(t, os.WriteFile(filepath.Join(bin, "claude"), []byte(`#!/bin/sh
cat >/dev/null
echo '{"type":"result","result":"ok","usage":{"input_tokens":4,"output_tokens":3,"cache_read_input_tokens":2},"total_cost_usd":0.014}'
`), 0700))
	work := func(args ...string) (string, error) { return runFlowTest(t, root, newWorkCmd(), args...) }
	for _, id := range []string{"a", "b", "c"} {
		args := []string{"claim", id, "--owner", "dev", "--path", id, "--request", "check"}
		if id == "c" {
			args = append(args, "--after", "a,b")
		}
		_, err := work(args...)
		require.NoError(t, err)
	}
	out, err := work("graph")
	require.NoError(t, err)
	require.Contains(t, out, "blocked")
	_, err = work("run", "a", "b", "c", "--owner", "other", "--agent", "claude")
	require.Error(t, err)
	out, err = work("run", "a", "b", "c", "--owner", "dev", "--agent", "claude", "--jobs", "2")
	require.NoError(t, err, out)
	require.Contains(t, out, "tokens=9")
	require.Contains(t, out, "0.014")
	out, err = work("status")
	require.NoError(t, err)
	require.Contains(t, out, "completed")
}

func TestSessionFlowRealFallbackInvocation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX CLI fixture")
	}
	root, bin := t.TempDir(), t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", root).Run())
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	require.NoError(t, os.WriteFile(filepath.Join(bin, "claude"), []byte(`#!/bin/sh
cat >/dev/null
echo '{"type":"result","result":"rate limit exceeded","is_error":true}'
exit 1
`), 0700))
	require.NoError(t, os.WriteFile(filepath.Join(bin, "codex"), []byte(`#!/bin/sh
set -eu
test "$1" = exec
test "$2" = --json
test "$3" = --skip-git-repo-check
test "$4" = --sandbox
test "$5" = read-only
test "$6" = -o
grep -q rate_limit
echo '{"type":"turn.completed","usage":{"input_tokens":8,"cached_input_tokens":5,"output_tokens":2}}'
echo inspected > "$7"
`), 0700))
	_, err := runFlowTest(t, root, newSessionCmd(), "checkpoint", "review", "--request", "read files")
	require.NoError(t, err)
	out, err := runFlowTest(t, root, newSessionCmd(), "run", "review", "--agent", "claude", "--fallback", "codex", "--json")
	require.NoError(t, err, out)
	require.Contains(t, out, "inspected")
	require.Contains(t, out, "rate_limit")
	require.Contains(t, out, `"retries": 1`)
	require.Contains(t, out, `"tokens": 10`)
	require.Contains(t, out, `"cost_usd": null`)
}
