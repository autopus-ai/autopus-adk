package cli

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/impact"
	"github.com/stretchr/testify/require"
)

func TestImpactFindCleanWorkspace(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"app", "lib"} {
		dir := filepath.Join(root, name)
		require.NoError(t, exec.Command("git", "init", "-q", dir).Run())
		source := "import { normalize } from 'lib'\n"
		if name == "lib" {
			source = "export function normalize() {}\n"
		}
		require.NoError(t, harnessfb.WriteFile(dir, "entry.ts", []byte(source)))
		require.NoError(t, exec.Command("git", "-C", dir, "add", "entry.ts").Run())
		require.NoError(t, exec.Command("git", "-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "base").Run())
	}
	run := func(args ...string) (string, error) {
		var out bytes.Buffer
		c := newImpactCmd()
		c.SetArgs(append([]string{"--workspace", "--dir", root}, args...))
		c.SetOut(&out)
		c.SilenceUsage = true
		c.SilenceErrors = true
		err := c.Execute()
		return out.String(), err
	}
	s, err := run("--find", "normalize", "--json")
	require.NoError(t, err)
	var response struct {
		Projects []impact.Discovery `json:"projects"`
	}
	require.NoError(t, json.Unmarshal([]byte(s), &response))
	require.Len(t, response.Projects, 2)
	require.Equal(t, "app", response.Projects[0].Path)
	require.Len(t, response.Projects[0].References, 1)
	require.Equal(t, "lib", response.Projects[1].Path)
	require.Len(t, response.Projects[1].Definitions, 1)
	s, err = run("--find", "normalize")
	require.NoError(t, err)
	require.Contains(t, s, "entry.ts:1")
	s, err = run("--find", "absent")
	require.NoError(t, err)
	require.Contains(t, s, "No matches")
	_, err = run("--find", "normalize", "--base", "HEAD")
	require.Error(t, err)
}
