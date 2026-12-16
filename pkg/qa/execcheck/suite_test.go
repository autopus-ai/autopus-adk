package execcheck

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSuiteRestoresOnlyIntoPrivateBin(t *testing.T) {
	parent := t.TempDir()
	outside := t.TempDir()
	bin := filepath.Join(parent, "bin")
	require.NoError(t, os.Mkdir(bin, 0700))
	target := filepath.Join(outside, "file")
	require.NoError(t, os.WriteFile(target, []byte("keep"), 0600))
	if err := os.Symlink(target, filepath.Join(bin, "tool")); err != nil {
		t.Skip(err)
	}
	binary := compiledBinary{data: []byte("new"), mode: 0700}
	require.Error(t, binary.restore(bin, "tool"))
	alias := filepath.Join(parent, "alias")
	require.NoError(t, os.Symlink(outside, alias))
	require.Error(t, binary.restore(alias, "tool"))
	require.NoError(t, binary.restore(bin, "other"))
	for path, want := range map[string]string{target: "keep", filepath.Join(bin, "other"): "new"} {
		got, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, want, string(got))
	}
}
