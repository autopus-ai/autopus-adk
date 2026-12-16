package impact

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/stretchr/testify/require"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	file := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0700))
	require.NoError(t, os.WriteFile(file, []byte(body), 0600))
}
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}
func repo(t *testing.T, files map[string]string) setup.RepoComponent {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	for name, body := range files {
		write(t, dir, name, body)
	}
	git(t, dir, "add", ".")
	git(t, dir, "-c", "user.name=test", "-c", "user.email=test@example.org", "commit", "-qm", "base")
	r, err := setup.ScanRepoComponent(dir)
	require.NoError(t, err)
	return *r
}

func TestImpactGoImportersAndBase(t *testing.T) {
	r := repo(t, map[string]string{
		"go.mod":           "module example.org/app\n\ngo 1.22\n",
		"lib/x.go":         "package lib\n",
		"client/x.go":      "package client\nimport _ \"example.org/app/lib\"\n",
		"client/y_test.go": "package client\n",
		"service/x.go":     "package service\nimport _ \"example.org/app/client\"\n",
		"other/x.go":       "package other\n",
	})
	write(t, r.AbsPath, "lib/x.go", "package lib\nconst Value=12\n")
	git(t, r.AbsPath, "-c", "user.name=test", "-c", "user.email=test@example.org", "commit", "-qam", "feature")
	out, err := Analyze(t.Context(), []setup.RepoComponent{r}, "HEAD~1")
	require.NoError(t, err)
	require.Equal(t, []string{"lib/x.go"}, out[0].Changed)
	require.ElementsMatch(t, []string{"lib/x.go", "client/x.go", "client/y_test.go", "service/x.go"}, out[0].Affected)
	require.False(t, out[0].Full)
	git(t, r.AbsPath, "rm", "-q", "lib/x.go")
	out, err = Analyze(context.Background(), []setup.RepoComponent{r}, "HEAD")
	require.NoError(t, err)
	require.True(t, out[0].Full)
	_, err = Analyze(t.Context(), []setup.RepoComponent{r}, "--help")
	require.Error(t, err)
}

func TestImpactTypescriptWorkspace(t *testing.T) {
	lib := repo(t, map[string]string{"package.json": `{"name":"@x/lib"}`, "lib.ts": "export const x = 1", "client.ts": "export {x} from './lib.js'", "client.test.ts": "import './client'", "other.ts": "export const ignored=true"})
	client := repo(t, map[string]string{"package.json": `{"name":"consumer","dependencies":{"@x/lib":"*"}}`, "use.ts": "import '@x/lib'"})
	extra := repo(t, map[string]string{"go.mod": "module example.org/other\n", "x.go": "package other"})
	projects := []setup.RepoComponent{lib, client, extra}
	write(t, lib.AbsPath, "lib.ts", "export const x=2")
	out, err := Analyze(t.Context(), projects, "")
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"lib.ts", "client.ts", "client.test.ts"}, out[0].Affected)
	require.True(t, out[1].Full)
	require.Empty(t, out[2].Affected)
	for _, name := range []string{"db/migrations/1.sql", "api/openapi.yaml", "sdk/client.generated.ts"} {
		write(t, lib.AbsPath, name, "change")
		out, err = Analyze(t.Context(), projects, "")
		require.NoError(t, err)
		require.True(t, out[2].Full, name)
		require.NoError(t, os.Remove(filepath.Join(lib.AbsPath, name)))
	}
}
