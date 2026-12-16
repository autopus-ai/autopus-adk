package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOMPCanaryRecordMaintenance(t *testing.T) {
	root := canaryFixture(t)
	tools := t.TempDir()
	path := filepath.Join(tools, "omp")
	require.NoError(t, os.WriteFile(path, []byte("fixture"), 0700))
	t.Setenv("PATH", tools)
	_, identity, err := canonicalPipelineOMPExecutable(path)
	require.NoError(t, err)
	cfg, err := loadHarnessConfigForDir(root, globalFlags{})
	require.NoError(t, err)
	policy, _, err := workflowContextPolicyFromConfig(cfg)
	require.NoError(t, err)
	makeRecord := func(id string, age time.Duration) string {
		r := newValidOMPContextDoctorReceiptFixture(time.Now().UTC().Add(-age))
		r.TaskID, r.SessionID, r.WorkspaceID = installedCanaryTask, id, workflowContextRuntimeHash(root)[7:]
		r.OptionsHash = canaryOptionsDigest(identity, policy)
		r.CanaryDigest = installedCanaryDigest(r)
		return writeOMPContextDoctorReceiptFixture(t, root, r)
	}
	expired := makeRecord("expired", 25*time.Hour)
	fresh := makeRecord("fresh", time.Hour)
	soon := makeRecord("soon", 23*time.Hour)
	run := func(args ...string) (string, error) {
		cmd := NewRootCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"doctor", "omp-canary", "--dir", root}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run("status", "--json")
	require.NoError(t, err)
	require.Contains(t, out, "expiring")
	require.Contains(t, out, "expires_at")
	out, err = run("refresh", "--id", "fresh", "--if-needed")
	require.NoError(t, err)
	require.Contains(t, out, "fresh")
	out, err = run("prune")
	require.NoError(t, err)
	require.Contains(t, out, "expired")
	require.FileExists(t, expired)
	_, err = run("prune", "--apply")
	require.NoError(t, err)
	require.NoFileExists(t, expired)
	require.FileExists(t, fresh)
	require.FileExists(t, soon)
	require.NoError(t, os.Symlink(fresh, filepath.Join(filepath.Dir(expired), "receipt.json")))
	_, err = run("prune", "--apply")
	require.Error(t, err)
	require.FileExists(t, fresh)
}
