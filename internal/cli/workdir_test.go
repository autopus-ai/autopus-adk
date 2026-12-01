package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// symlinkedProject makes a harness project and a symlink to it, and returns
// the project's real path and the link.
func symlinkedProject(t *testing.T) (real, link string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	real = filepath.Join(base, "project")
	require.NoError(t, os.Mkdir(real, 0o755))
	require.NoError(t, config.Save(real, config.DefaultFullConfig("symlinked")))
	link = filepath.Join(base, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	return real, link
}

// enter puts the process in dir the way a shell does after `cd dir`: the
// kernel's working directory is the real one, $PWD keeps the path typed.
func enter(t *testing.T, dir string) {
	t.Helper()
	t.Chdir(dir)
	t.Setenv("PWD", dir)
}

func TestUseRealWorkingDir_ProjectFoundThroughASymlink(t *testing.T) {
	real, link := symlinkedProject(t)

	// Positive control: the same project by its real path.
	enter(t, real)
	got, err := resolveProjectDir("")
	require.NoError(t, err)
	assert.Equal(t, real, got)

	// The bug: through the link, os.Getwd names the link and the loader
	// refuses it, so the project read as missing.
	enter(t, link)
	_, err = resolveProjectDir("")
	require.Error(t, err, "precondition: without the fix the link is refused")

	useRealWorkingDir()
	got, err = resolveProjectDir("")
	require.NoError(t, err)
	assert.Equal(t, real, got)
}

// The commands that failed through a symlink (update, doctor, check,
// platform list, rules list) all take the project from the working
// directory; platform list and rules list stand for them here, run the way
// Execute runs them.
func TestUseRealWorkingDir_CommandsRunThroughASymlink(t *testing.T) {
	_, link := symlinkedProject(t)
	enter(t, link)
	useRealWorkingDir()
	for _, args := range [][]string{{"platform", "list"}, {"rules", "list"}} {
		root := NewRootCmd()
		root.SetArgs(args)
		var out, errOut bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&errOut)
		code, failed := runRootCommand(context.Background(), root, &errOut)
		assert.False(t, failed, "%v exit %d: %s", args, code, errOut.String())
	}
}

// An explicit --dir that is itself a symlink is still refused (a planted
// link must not redirect the config), but the message says why instead of
// claiming autopus.yaml is missing.
func TestRequireHarnessProject_SymlinkedDirSaysSymlink(t *testing.T) {
	real, link := symlinkedProject(t)
	err := requireHarnessProject(link)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "심볼릭 링크")
	assert.Contains(t, err.Error(), real)
	assert.NotContains(t, err.Error(), "autopus.yaml 부재")

	// A directory without a config still says the config is missing.
	err = requireHarnessProject(t.TempDir())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "autopus.yaml 부재")
}

// Without $PWD (or with it already real) nothing changes.
func TestUseRealWorkingDir_LeavesARealPathAlone(t *testing.T) {
	real, _ := symlinkedProject(t)
	enter(t, real)
	useRealWorkingDir()
	assert.Equal(t, real, os.Getenv("PWD"))
	t.Setenv("PWD", "")
	useRealWorkingDir()
	assert.Empty(t, os.Getenv("PWD"))
}
