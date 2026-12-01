package projctx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// writeRepo lays out a synthetic repository under a temporary directory.
func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, text := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(text), 0o644))
	}
	return root
}

// gitRepo is writeRepo inside a fresh git repository, with its store.
func gitRepo(t *testing.T, files map[string]string) Store {
	t.Helper()
	root := writeRepo(t, files)
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	s, err := Open(t.Context(), root)
	require.NoError(t, err)
	return s
}

// ids are the ids of facts, in order.
func ids(facts []Fact) []string {
	out := []string{}
	for _, f := range facts {
		out = append(out, f.ID)
	}
	return out
}

// tree records every file under dir with its content, for before/after
// comparisons.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			data, _ := os.ReadFile(p)
			out[p] = string(data)
		}
		return nil
	})
	return out
}

const goMod = "module example.com/m\n\ngo 1.22\n"

func workflow(body string) string {
	return "name: ci\non: [push, pull_request]\njobs:\n" + body
}
