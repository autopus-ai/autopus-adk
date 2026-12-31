package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func evidenceRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(debtStopRepo(t))
	require.NoError(t, err)
	return dir
}

func evidenceLast(t *testing.T, dir string) string {
	t.Helper()
	var buf bytes.Buffer
	cmd := newVerifyStopCmd()
	cmd.SetContext(t.Context())
	cmd.SetOut(&buf)
	require.NoError(t, printLastRun(cmd, &buf, dir))
	return buf.String()
}

// Delay only the index inventory. Both paths delegate all git work to real git.
func installDebtGit(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX git wrapper")
	}
	git, err := exec.LookPath("git")
	require.NoError(t, err)
	dir := t.TempDir()
	script := `#!/bin/sh
case "$*" in
 *"ls-files -z --cached --others --exclude-standard"*)
   case "$DEBT_PROBE" in
    slow) sleep 1.2 ;;
    error) exit 42 ;;
    hang) touch "$DEBT_READY"; exec sleep 15 ;;
   esac ;;
esac
exec "$REAL_GIT" "$@"
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0755))
	t.Setenv("REAL_GIT", git)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestStopDebtIncompleteIsVisibleUntilScanFinishes(t *testing.T) {
	dir := evidenceRepo(t)
	installDebtGit(t)
	for i := 0; i < 95; i++ {
		name := fmt.Sprintf("unit%03d.ts", i)
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(fmt.Sprintf("export const value%d = %d\n", i, i)), 0644))
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "z.test.ts"), []byte("test('missing', () => { const v = 2; });\n"), 0644))
	t.Setenv("DEBT_PROBE", "slow")
	cmd := newVerifyStopCmd()
	cmd.SetContext(t.Context())
	in := stopHookInput{Cwd: dir, SessionID: t.Name()}
	first := verifyStopInput(cmd, in, 8*time.Minute, false)
	require.Contains(t, first.SystemMessage, "indexing")
	require.Contains(t, evidenceLast(t, dir), "indexing")
	last, ok := readLastRun(dir)
	require.True(t, ok)
	require.NotEqual(t, "pass", last.Kind)
	next := runStop(t, dir, in.SessionID)
	require.Equal(t, "block", next.Decision, next.SystemMessage)
	require.Contains(t, next.Reason, "z.test.ts")
}

func TestStopDebtExplicitBudgetFinishesColdScan(t *testing.T) {
	dir := evidenceRepo(t)
	installDebtGit(t)
	for i := 0; i < 100; i++ {
		require.NoError(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("file%03d.md", i)), []byte("notes"), 0644))
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "z.test.ts"), []byte("test('missing', () => { const v = 2; });\n"), 0644))
	t.Setenv("DEBT_PROBE", "slow")
	out := runStop(t, dir, t.Name())
	require.Equal(t, "block", out.Decision, out.SystemMessage)
	require.Contains(t, out.Reason, "z.test.ts")
}

func TestStopDebtErrorMasksCachedPass(t *testing.T) {
	dir := evidenceRepo(t)
	installDebtGit(t)
	session := t.Name()
	runStop(t, dir, session)
	require.Contains(t, evidenceLast(t, dir), ", pass at ")
	t.Setenv("DEBT_PROBE", "error")
	failed := runStop(t, dir, session)
	require.Contains(t, failed.SystemMessage, "debt")
	require.Contains(t, evidenceLast(t, dir), "unverified")
	t.Setenv("DEBT_PROBE", "")
	runStop(t, dir, session)
	require.Contains(t, evidenceLast(t, dir), ", pass at ")
}

func TestStopLastTracksDeadProcessAndRecovery(t *testing.T) {
	if dir := os.Getenv("ADK_TEST_STOP_CHILD_ROOT"); dir != "" {
		stopStateDir = os.Getenv("ADK_TEST_STOP_CHILD_STATE")
		cmd := newVerifyStopCmd()
		cmd.SetContext(context.Background())
		data, _ := json.Marshal(stopHookInput{Cwd: dir, SessionID: "child"})
		runVerifyStop(cmd, bytes.NewReader(data), 3*time.Minute, false)
		return
	}
	dir := evidenceRepo(t)
	installDebtGit(t)
	runStop(t, dir, t.Name())
	require.Contains(t, evidenceLast(t, dir), ", pass at ")
	ready := filepath.Join(t.TempDir(), "ready")
	child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestStopLastTracksDeadProcessAndRecovery$")
	child.Env = append(os.Environ(), "ADK_TEST_STOP_CHILD_ROOT="+dir, "ADK_TEST_STOP_CHILD_STATE="+stopStateDir, "DEBT_PROBE=hang", "DEBT_READY="+ready)
	require.NoError(t, child.Start())
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	require.Eventually(t, func() bool { _, err := os.Stat(ready); return err == nil }, 10*time.Second, 20*time.Millisecond)
	running := evidenceLast(t, dir)
	require.NoError(t, child.Process.Kill())
	require.Error(t, child.Wait())
	stopped := evidenceLast(t, dir)
	require.Contains(t, running, "in progress")
	require.Contains(t, stopped, "abnormally")
	require.NotContains(t, stopped, ", pass at ")
	runStop(t, dir, t.Name())
	require.Contains(t, evidenceLast(t, dir), ", pass at ")
}

// A terminal may provide no session id. Two clones can have the same HEAD
// and edits but different installed tools. Neither inherits the other's pass.
func TestStopAnonymousEvidenceBelongsToTheCheckout(t *testing.T) {
	first := newStopRepo(t, addSwapped)
	second := filepath.Join(t.TempDir(), "second")
	runGitCommand(t, first, "clone", "-q", "--local", first, second)
	writeTestFile(t, second, "add.go", addSwapped)
	runStop(t, first, "")
	real, err := filepath.EvalSymlinks(first)
	require.NoError(t, err)
	require.Contains(t, evidenceLast(t, real), ", pass at ")
	withoutGo(t)
	other := runStop(t, second, "")
	require.Contains(t, other.Reason+other.SystemMessage, "not installed")
}
