package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// symlinkedProject makes a harness project and a symlink to it, and returns
// the project's real path and the link.
func symlinkedProject(t *testing.T) (resolved, link string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	resolved = filepath.Join(base, "project")
	require.NoError(t, os.Mkdir(resolved, 0o755))
	require.NoError(t, config.Save(resolved, config.DefaultFullConfig("symlinked")))
	link = filepath.Join(base, "link")
	if err := os.Symlink(resolved, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	return resolved, link
}

// enter puts the process in dir the way a shell does after `cd dir`: the
// kernel's working directory is the real one, $PWD keeps the path typed.
func enter(t *testing.T, dir string) {
	t.Helper()
	t.Chdir(dir)
	t.Setenv("PWD", dir)
}

// skipWithoutPWD skips where os.Getwd ignores $PWD (Windows): the shell's
// symlinked path never reaches the process there.
func skipWithoutPWD(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("os.Getwd ignores $PWD on Windows")
	}
}

func TestUseRealWorkingDir_ProjectFoundThroughASymlink(t *testing.T) {
	skipWithoutPWD(t)
	resolved, link := symlinkedProject(t)

	// Positive control: the same project by its real path.
	enter(t, resolved)
	got, err := resolveProjectDir("")
	require.NoError(t, err)
	assert.Equal(t, resolved, got)

	// The bug: through the link, os.Getwd names the link and the loader
	// refuses it, so the project read as missing.
	enter(t, link)
	_, err = resolveProjectDir("")
	require.Error(t, err, "precondition: without the fix the link is refused")

	useRealWorkingDir()
	got, err = resolveProjectDir("")
	require.NoError(t, err)
	assert.Equal(t, resolved, got)
}

// The commands that failed through a symlink (update, doctor, check,
// platform list, rules list) all take the project from the working
// directory; platform list and rules list stand for them here, run the way
// Execute runs them.
func TestUseRealWorkingDir_CommandsRunThroughASymlink(t *testing.T) {
	skipWithoutPWD(t)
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
	resolved, link := symlinkedProject(t)
	err := requireHarnessProject(link)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "심볼릭 링크")
	assert.Contains(t, err.Error(), resolved)
	assert.NotContains(t, err.Error(), "autopus.yaml 부재")

	// A link to a directory without a config, and a dangling link, keep the
	// missing-config message: the real path would fail as well.
	base := filepath.Dir(resolved)
	empty := filepath.Join(base, "empty")
	require.NoError(t, os.Mkdir(empty, 0o755))
	for name, target := range map[string]string{"to-empty": empty, "dangling": filepath.Join(base, "gone")} {
		l := filepath.Join(base, name)
		require.NoError(t, os.Symlink(target, l))
		err := requireHarnessProject(l)
		require.Error(t, err, name)
		assert.Contains(t, err.Error(), "autopus.yaml 부재", name)
		assert.NotContains(t, err.Error(), "실제 경로", name)
	}

	// A directory without a config still says the config is missing.
	err = requireHarnessProject(t.TempDir())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "autopus.yaml 부재")
}

// Without $PWD (or with it already real) nothing changes.
func TestUseRealWorkingDir_LeavesARealPathAlone(t *testing.T) {
	resolved, _ := symlinkedProject(t)
	enter(t, resolved)
	useRealWorkingDir()
	assert.Equal(t, resolved, os.Getenv("PWD"))
	t.Setenv("PWD", "")
	useRealWorkingDir()
	assert.Empty(t, os.Getenv("PWD"))
}

// executeHelperEnv runs Execute itself in a child process of the test
// binary: what the wiring in Execute does cannot be seen from a test that
// calls the pieces.
const executeHelperEnv = "AUTOPUS_TEST_EXECUTE_ARGS"

// TestExecuteHelper is the child: it runs `auto <args>` through Execute and
// exits with its status. It does nothing in an ordinary test run.
func TestExecuteHelper(t *testing.T) {
	args := os.Getenv(executeHelperEnv)
	if args == "" {
		t.Skip("helper process only")
	}
	os.Args = append([]string{"auto"}, strings.Fields(args)...)
	Execute()
	os.Exit(0)
}

// Execute resolves a working directory reached through a symlink: run as a
// shell runs it after `cd link` (the kernel in the real directory, $PWD the
// link), `auto platform list` finds the project. Removing the call from
// Execute fails this test.
func TestExecute_RunsThroughASymlinkedWorkingDir(t *testing.T) {
	skipWithoutPWD(t)
	_, link := symlinkedProject(t)
	exe, err := os.Executable()
	require.NoError(t, err)
	cmd := exec.Command(exe, "-test.run=^TestExecuteHelper$")
	cmd.Dir = link
	cmd.Env = append(os.Environ(), "PWD="+link, executeHelperEnv+"=platform list")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "through the link: %s", out)
	assert.NotContains(t, string(out), "autopus.yaml 부재")
}
