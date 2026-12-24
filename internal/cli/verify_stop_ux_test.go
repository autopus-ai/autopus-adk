package cli

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newUXRepo is a committed web project: a package with a UI framework and
// one existing page, and no build scripts for the gate to run.
func newUXRepo(t *testing.T, config string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, body string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o644))
	}
	write("package.json", `{"dependencies":{"react":"19.0.0","next":"15.0.0"}}`)
	write("app/page.tsx", "export default function Home() { return <main>home</main> }\n")
	if config != "" {
		write("autopus.yaml", "mode: full\nproject_name: ux\nplatforms: [claude-code]\n"+config)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	return dir
}

func addCheckoutPage(t *testing.T, dir string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "app/checkout"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "app/checkout/page.tsx"),
		[]byte("export default function Checkout() { return <main>pay</main> }\n"), 0o644))
}

// runUX runs an `auto ux` subcommand in dir.
func runUX(t *testing.T, dir string, stdin string, args ...string) (string, error) {
	t.Helper()
	t.Chdir(dir)
	cmd := newUXCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestVerifyStop_UXBlocksANewScreenThenGivesUp(t *testing.T) {
	dir := newUXRepo(t, "")
	addCheckoutPage(t, dir)
	session := "ux-" + t.Name()
	t.Cleanup(func() { resetStopState(session) })
	for i := 0; i < uxMaxBlocks; i++ {
		got := runStop(t, dir, session)
		require.Equal(t, "block", got.Decision, "stop %d", i+1)
		assert.Contains(t, got.Reason, "app/checkout/page.tsx")
		assert.Contains(t, got.Reason, "auto ux start")
		assert.Contains(t, got.Reason, "auto ux refs")
		assert.Contains(t, got.Reason, "auto ux waive")
	}
	got := runStop(t, dir, session)
	assert.Empty(t, got.Decision, "the gate never loops")
	assert.Contains(t, got.SystemMessage, "no references")
	assert.Contains(t, got.SystemMessage, "app/checkout/page.tsx")
}

func TestVerifyStop_UXWaiverLiftsTheBlockAndIsCounted(t *testing.T) {
	dir := newUXRepo(t, "")
	addCheckoutPage(t, dir)
	session := "ux-" + t.Name()
	t.Cleanup(func() { resetStopState(session) })
	require.Equal(t, "block", runStop(t, dir, session).Decision, "positive control")

	_, err := runUX(t, dir, "", "waive", "checkout", "--screen", "app/checkout/**")
	assert.ErrorContains(t, err, "--reason")
	out, err := runUX(t, dir, "", "waive", "checkout", "--reason", "internal admin screen", "--screen", "app/checkout/**")
	require.NoError(t, err)
	assert.Contains(t, out, "internal admin screen")
	got := runStop(t, dir, session)
	assert.Empty(t, got.Decision)
	assert.NotContains(t, got.SystemMessage, "UX")

	out, err = runUX(t, dir, "", "status", "checkout")
	require.NoError(t, err)
	assert.Contains(t, out, "waived")
	assert.Contains(t, out, "internal admin screen")

	s, err := fieldSummary(t.Context(), dir, uxNow().Add(-3600e9))
	require.NoError(t, err)
	assert.Equal(t, 1, s.UX.Waivers)
	assert.Equal(t, 1, s.UX.Blocks)
}

func TestVerifyStop_UXGateWarnOffAndNoUI(t *testing.T) {
	warn := newUXRepo(t, "ux:\n  gate: warn\n")
	addCheckoutPage(t, warn)
	session := "ux-" + t.Name()
	t.Cleanup(func() { resetStopState(session) })
	got := runStop(t, warn, session)
	assert.Empty(t, got.Decision)
	assert.Contains(t, got.SystemMessage, "ux.gate: warn")
	assert.Contains(t, got.SystemMessage, "app/checkout/page.tsx")

	off := newUXRepo(t, "ux:\n  gate: off\n")
	addCheckoutPage(t, off)
	got = runStop(t, off, session+"-off")
	assert.Empty(t, got.Decision)
	assert.NotContains(t, got.SystemMessage, "UX")

	t.Setenv("AUTOPUS_UX_STOP", "off")
	blocked := newUXRepo(t, "")
	addCheckoutPage(t, blocked)
	assert.Empty(t, runStop(t, blocked, session+"-env").Decision)
}

// A change that only edits an existing page, or touches no UI at all, is
// not the gate's business.
func TestVerifyStop_UXIgnoresEditsAndNonUIChanges(t *testing.T) {
	dir := newUXRepo(t, "")
	session := "ux-" + t.Name()
	t.Cleanup(func() { resetStopState(session) })
	require.NoError(t, os.WriteFile(filepath.Join(dir, "app/page.tsx"), []byte("export default function Home() { return <main>new copy</main> }\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "NOTES.txt"), []byte("x\n"), 0o644))
	got := runStop(t, dir, session)
	assert.Empty(t, got.Decision)
	assert.NotContains(t, got.SystemMessage, "UX")
}

// The whole path a session takes: blocked, two product references recorded
// through the CLI, then free to stop.
func TestVerifyStop_UXReferencesLiftTheBlock(t *testing.T) {
	dir := newUXRepo(t, "")
	addCheckoutPage(t, dir)
	session := "ux-" + t.Name()
	t.Cleanup(func() { resetStopState(session) })
	_, err := runUX(t, dir, "", "start", "checkout", "--flow", "guest checkout", "--screen", "app/checkout/**")
	require.NoError(t, err)
	for i, name := range []string{"a.png", "b.png"} {
		require.Equal(t, "block", runStop(t, dir, session).Decision, "with %d references", i)
		var buf bytes.Buffer
		require.NoError(t, png.Encode(&buf, image.NewGray(image.Rect(0, 0, 4+i, 4))))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".autopus/ux/checkout/refs", name), buf.Bytes(), 0o644))
		_, err = runUX(t, dir, "", "refs", "checkout", "--kind", "product", "--url", "https://example.com/"+name, "--screenshot", name,
			"--observed", "payment step", "--pattern", "one page", "--why", "fewer steps", "--adaptation", "our radio group")
		require.NoError(t, err)
	}
	got := runStop(t, dir, session)
	assert.Empty(t, got.Decision)
	assert.NotContains(t, got.SystemMessage, "UX")
	out, err := runUX(t, dir, "", "status", "checkout")
	require.NoError(t, err)
	assert.Contains(t, out, "researched")
}

// A session still following the old skill gets an error, not a help page
// with exit 0 that reads as success.
func TestUX_RemovedCommandsFail(t *testing.T) {
	dir := newUXRepo(t, "")
	_, err := runUX(t, dir, "", "start", "checkout", "--flow", "guest checkout")
	require.NoError(t, err, "positive control")
	for _, args := range [][]string{{"serve", "checkout"}, {"notes", "checkout"}, {"approve", "checkout"}, {"start", "checkout", "--choice", "A"}} {
		_, err := runUX(t, dir, "", args...)
		assert.Error(t, err, args)
	}
}
