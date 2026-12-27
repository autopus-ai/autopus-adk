package cli

import (
	"context"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCIAdviseLocalFailurePreventsLiveRead(t *testing.T) {
	root := newStopRepo(t, "")
	gitRun(t, root, "remote", "add", "origin", "https://github.com/example/app")
	old := ciNewAPI
	t.Cleanup(func() { ciNewAPI = old })
	called := false
	ciNewAPI = func(context.Context, string, int) (ciAPI, error) { called = true; return &ciFixtureAPI{}, nil }
	git, err := exec.LookPath("git")
	require.NoError(t, err)
	run := func(ref string) diskResult {
		return runDiskCLI(t, "ci", "advise", "--live", "--workflow-id", "1", "--json", "--", git, "rev-parse", "--verify", ref)
	}
	t.Chdir(root)
	failed := run("NOT_A_REAL_REF")
	require.NotZero(t, failed.code)
	require.Contains(t, failed.stdout, "fix_local")
	require.False(t, called)
	_ = run("HEAD")
	require.True(t, called)
}
