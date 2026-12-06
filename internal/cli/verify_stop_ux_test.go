package cli

import (
	"bytes"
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
		assert.Contains(t, got.Reason, "auto ux serve")
		assert.Contains(t, got.Reason, "auto ux waive")
	}
	got := runStop(t, dir, session)
	assert.Empty(t, got.Decision, "the gate never loops")
	assert.Contains(t, got.SystemMessage, "no approved prototype")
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

func TestUXApprove_NeedsAnInteractiveTerminal(t *testing.T) {
	dir := newUXRepo(t, "")
	_, err := runUX(t, dir, "", "start", "checkout", "--flow", "guest checkout", "--screen", "app/checkout/**")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".autopus/ux/checkout/proto/index.html"), []byte("<p>pay</p>"), 0o644))
	approval := filepath.Join(dir, ".autopus/ux/checkout/approval.json")

	old := uxStdinIsTerminal
	t.Cleanup(func() { uxStdinIsTerminal = old })
	uxStdinIsTerminal = func() bool { return false }
	_, err = runUX(t, dir, "y\n", "approve", "checkout")
	assert.ErrorContains(t, err, "interactive terminal")
	assert.NoFileExists(t, approval)

	uxStdinIsTerminal = func() bool { return true }
	_, err = runUX(t, dir, "n\n", "approve", "checkout")
	assert.ErrorContains(t, err, "not approved")
	assert.NoFileExists(t, approval)
	out, err := runUX(t, dir, "y\n", "approve", "checkout")
	require.NoError(t, err)
	assert.Contains(t, out, "approved checkout")
	assert.FileExists(t, approval)

	addCheckoutPage(t, dir)
	session := "ux-" + t.Name()
	t.Cleanup(func() { resetStopState(session) })
	assert.Empty(t, runStop(t, dir, session).Decision, "the approval covers the new page")
}

func TestUXNotes_PrintsOnlyOpenNotes(t *testing.T) {
	dir := newUXRepo(t, "")
	_, err := runUX(t, dir, "", "start", "checkout", "--flow", "guest checkout")
	require.NoError(t, err)
	notes := `{"id":"a1","selector":"#pay","snippet":"Pay","text":"make it primary","at":"2026-12-06T00:00:00Z"}
{"id":"b2","selector":"h1","text":"shorter title","at":"2026-12-06T00:00:00Z"}
{"id":"c3","selector":"footer","text":"drop it","at":"2026-12-06T00:00:00Z"}
{"resolves":"c3","selector":"","text":"","at":"2026-12-06T00:00:00Z"}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".autopus/ux/checkout/notes.jsonl"), []byte(notes), 0o644))
	out, err := runUX(t, dir, "", "notes", "checkout")
	require.NoError(t, err)
	assert.Contains(t, out, "make it primary")
	assert.Contains(t, out, "#pay")
	assert.Contains(t, out, `"Pay"`)
	assert.Contains(t, out, "shorter title")
	assert.NotContains(t, out, "drop it")
	out, err = runUX(t, dir, "", "notes", "checkout", "--resolve", "a1,b2")
	require.NoError(t, err)
	assert.Contains(t, out, "resolved 2")
	out, err = runUX(t, dir, "", "notes", "checkout")
	require.NoError(t, err)
	assert.Contains(t, out, "no open notes")
}
