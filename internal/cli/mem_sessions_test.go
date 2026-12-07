package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sessionsHome points every transcript root and the index at a temporary
// home with one Claude transcript; Codex and omp have none.
func sessionsHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	dir := filepath.Join(home, ".claude", "projects", "p")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	line := `{"type":"user","sessionId":"s1","cwd":"/w","timestamp":"2026-12-01T00:00:00Z","message":{"role":"user","content":"deploy-checklist with sk-ant-api03-EXAMPLESECRET"}}` + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "s1.jsonl"), []byte(line), 0o600))
	return home
}

func runSessions(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := newMemSessionsCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(append(args, "--index-dir", filepath.Join(os.Getenv("HOME"), "index")))
	cmd.SetContext(t.Context())
	err := cmd.Execute()
	return out.String(), errOut.String(), err
}

func TestMemSessions_SearchPrintsRedactedHitsAndMissingSources(t *testing.T) {
	sessionsHome(t)
	out, errOut, err := runSessions(t, "search", "deploy-checklist")
	require.NoError(t, err)
	assert.Contains(t, out, dataNotice)
	assert.Contains(t, out, "claude s1 line 1 user")
	assert.Contains(t, out, "[REDACTED_SECRET]")
	assert.NotContains(t, out, "EXAMPLESECRET")
	assert.Contains(t, errOut, "codex: no transcripts found")
	assert.Contains(t, errOut, "omp: no transcripts found")
}

// A term nobody wrote prints a plain notice and exits 0; a secret used as a
// term is not echoed back.
func TestMemSessions_NoMatch(t *testing.T) {
	sessionsHome(t)
	out, _, err := runSessions(t, "search", "zzz-no-such-text")
	require.NoError(t, err)
	assert.Contains(t, out, `No entry matched "zzz-no-such-text".`)
	out, _, err = runSessions(t, "search", "sk-ant-api03-EXAMPLESECRET")
	require.NoError(t, err)
	assert.NotContains(t, out, "EXAMPLESECRET")
	assert.Contains(t, out, "No entry matched")
}

func TestMemSessions_RejectsBadUse(t *testing.T) {
	sessionsHome(t)
	for _, args := range [][]string{
		{"search"},
		{"search", "  "},
		{"search", "x", "--source", "gemini"},
		{"search", "x", "--kind", "thinking"},
		{"search", "x", "--since", "yesterday"},
		{"show", "s1"},
		{"search", "x", "--limit", "0"},
		{"show", "s1", "--line", "1", "--around", "-1"},
	} {
		_, _, err := runSessions(t, args...)
		assert.Error(t, err, args)
	}
	_, _, err := runSessions(t, "search", "x", "--source", "gemini")
	assert.ErrorContains(t, err, "use claude, codex or omp")
}

func TestMemSessions_ShowPrintsTheLine(t *testing.T) {
	sessionsHome(t)
	out, _, err := runSessions(t, "show", "s1", "--line", "1")
	require.NoError(t, err)
	assert.Contains(t, out, "deploy-checklist")
	assert.NotContains(t, out, "EXAMPLESECRET")
}

func TestParseSince(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"":           "",
		"36h":        "2026-12-06T00:00:00Z",
		"7d":         "2026-11-30T12:00:00Z",
		"2026-12-01": "2026-12-01T00:00:00Z",
	}
	for in, want := range cases {
		got, err := parseSince(in, now)
		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}
	for _, bad := range []string{"7x", "-1d", "d", "1.5d"} {
		_, err := parseSince(bad, now)
		assert.Error(t, err, bad)
	}
}
