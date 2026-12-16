package cli_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdateDoctorWorkspaceApplyOnly(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	root := t.TempDir()
	makeWorkspaceRepo(t, root)
	child := filepath.Join(root, "app")
	makeWorkspaceRepo(t, child)
	writeWorkspaceHarnessConfig(t, child, "app")
	for _, preview := range []bool{true, false} {
		var out bytes.Buffer
		cmd := newTestRootCmd()
		cmd.SetOut(&out)
		args := []string{"update", "--workspace", "--only", "app", "--dir", root, "--yes", "--doctor"}
		if preview {
			args = append(args, "--plan")
		}
		cmd.SetArgs(args)
		require.NoError(t, cmd.Execute())
		if preview {
			require.NotContains(t, out.String(), "Doctor comparison")
		} else {
			require.Contains(t, out.String(), "Doctor comparison")
			require.Contains(t, out.String(), "resolved: doctor.platform.codex")
		}
	}
}
