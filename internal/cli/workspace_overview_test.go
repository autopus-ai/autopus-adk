package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWorkspaceOverviewHeadBoundAndNested(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "services", "api")
	runGitCommand(t, root, "init", "-q", "-b", "main", nested)
	runGitCommand(t, nested, "-c", "user.name=test", "-c", "user.email=dev@example.org", "commit", "--allow-empty", "-m", "initial")
	runGitCommand(t, nested, "tag", "v1.2.3")
	sha := strings.TrimSpace(runGitCommand(t, nested, "rev-parse", "HEAD"))
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".autopus"), 0755))
	writeTestFile(t, root, ".autopus/workspace.yaml", "repositories: [services/api]\n")
	writeTestFile(t, nested, "autopus.yaml", "mode: full\n")
	dir := filepath.Join(nested, ".autopus", "runtime", "workspace")
	require.NoError(t, os.MkdirAll(dir, 0755))
	writeTestFile(t, dir, "ci.json", fmt.Sprintf(`{"sha":%q,"status":"success","observed_at":"2026-01-10T10:00:00Z"}`, sha))
	writeTestFile(t, dir, "deployment.json", fmt.Sprintf(`{"sha":%q,"status":"success","observed_at":"2026-01-10T10:00:00Z"}`, strings.Repeat("a", 40)))
	for _, fn := range []func(string, string) ([]workspaceUpdateTarget, []workspaceUpdateSkip, error){collectWorkspaceUpdateTargets, doctorWorkspaceTargets} {
		targets, _, err := fn(root, "services/api")
		require.NoError(t, err)
		require.Len(t, targets, 1)
		require.Equal(t, "services/api", targets[0].Path)
	}
	read := func() workspaceSummary {
		cmd := newWorkspaceCmd()
		cmd.SetArgs([]string{"status", "--dir", root, "--json"})
		var out bytes.Buffer
		cmd.SetOut(&out)
		require.NoError(t, cmd.Execute())
		var report struct {
			Data struct {
				Repositories []workspaceSummary `json:"repositories"`
			}
		}
		require.NoError(t, json.Unmarshal(out.Bytes(), &report))
		require.Len(t, report.Data.Repositories, 1)
		return report.Data.Repositories[0]
	}
	row := read()
	require.Equal(t, "main", row.Branch)
	require.Equal(t, sha, row.Head)
	require.Equal(t, "dirty", row.Tree)
	require.Equal(t, "v1.2.3", row.Version)
	require.Equal(t, "success", row.CI.Status)
	require.Equal(t, "mismatch", row.Deployment.Status)
	writeTestFile(t, dir, "ci.json", `{"status":"success"}`)
	require.Equal(t, "unknown", read().CI.Status)
}

func TestWorkspaceRejectsAmbiguousShortName(t *testing.T) {
	repos := []workspaceUpdateTarget{{Path: "api", Name: "api"}, {Path: "services/api", Name: "api"}}
	_, err := filterWorkspaceTargets(repos, "api")
	require.ErrorContains(t, err, "ambiguous")
	for _, path := range []string{"./api", "services/api"} {
		list, err := filterWorkspaceTargets(repos, path)
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, strings.TrimPrefix(path, "./"), list[0].Path)
	}
}
