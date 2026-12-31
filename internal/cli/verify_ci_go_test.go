package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVerifyCIGoStdoutIsOnlyAReceipt(t *testing.T) {
	dir := newManifestRepo(t, map[string]string{
		"go.mod": "module example.com/ci\n\ngo 1.26\n",
		"one/x_test.go": `package one
import "testing"
func TestOne(t *testing.T) { t.Log("visible on stderr") }
`,
	}, nil)
	t.Chdir(dir)
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOENV", "off")
	t.Setenv("GOWORK", "off")
	t.Setenv("GITHUB_SHA", strings.TrimSpace(runGitCommand(t, dir, "rev-parse", "HEAD")))
	t.Setenv("GITHUB_REPOSITORY", "acme/project")
	t.Setenv("GITHUB_RUN_ID", "42")
	t.Setenv("GITHUB_RUN_ATTEMPT", "3")

	var stdout, stderr bytes.Buffer
	execute := func(args ...string) error {
		stdout.Reset()
		stderr.Reset()
		root := NewRootCmd()
		root.SetOut(&stdout)
		root.SetErr(&stderr)
		root.SetArgs(append([]string{"verify", "ci-go"}, args...))
		return root.ExecuteContext(t.Context())
	}
	require.NoError(t, execute("./one"))
	var receipt struct{ Packages []string }
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &receipt))
	require.Equal(t, []string{"example.com/ci/one"}, receipt.Packages)
	require.Contains(t, stderr.String(), "visible on stderr")
	for _, args := range [][]string{{"-run=TestOnly"}, {"--", "-skip=TestFails"}} {
		require.Error(t, execute(args...))
		require.Empty(t, stdout.String(), "a rejected invocation must not issue a receipt")
	}
}
