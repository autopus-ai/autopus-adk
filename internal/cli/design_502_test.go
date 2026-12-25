package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/design"
)

func runDesign(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newDesignCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestDesignInit_PrinciplesReachTheAgent(t *testing.T) {
	dir := t.TempDir()
	_, err := runDesign(t, "init", "--dir", dir)
	require.NoError(t, err)
	for _, sub := range []string{"context", "pack"} {
		out, err := runDesign(t, sub, "--dir", dir)
		require.NoError(t, err)
		assert.Contains(t, out, "Show, Don't Explain")
		assert.Contains(t, out, "the amount to pay") // the last line of the section
	}
}

func TestDesignInit_LeavesALinkedFileAlone(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "docs/mine.md", "mine\n")
	require.NoError(t, os.Symlink("docs/mine.md", filepath.Join(dir, "DESIGN.md")))
	_, err := runDesign(t, "init", "--force", "--dir", dir)
	require.Error(t, err)
	data, err := os.ReadFile(filepath.Join(dir, "docs/mine.md"))
	require.NoError(t, err)
	assert.Equal(t, "mine\n", string(data))
}

func TestDesignContext_UsesTheConfiguredLimit(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "DESIGN.md", "# D\none\ntwo\nthree\n")
	writeFile(t, dir, "autopus.yaml", "mode: full\nproject_name: demo\nplatforms: [claude-code]\ndesign:\n  enabled: true\n  max_context_lines: 3\n")
	out, err := runDesign(t, "context", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "two")
	assert.NotContains(t, out, "three")
	out, err = runDesign(t, "context", "--dir", dir, "--max-lines", "9")
	require.NoError(t, err)
	assert.Contains(t, out, "three")
}

func TestDesignText_FailsOnlyWhenNothingWasCompared(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a/home.txt", "short")
	writeFile(t, dir, "b/home.txt", string(bytes.Repeat([]byte("x"), 300)))
	writeFile(t, dir, "c/other.txt", "short")
	out, err := runDesign(t, "text", "--before", filepath.Join(dir, "a"), "--after", filepath.Join(dir, "b"))
	require.NoError(t, err)
	assert.Contains(t, out, "| home | 5 | 300 | +295 **grew** |")
	_, err = runDesign(t, "text", "--before", filepath.Join(dir, "a"), "--after", filepath.Join(dir, "c"))
	require.ErrorIs(t, err, design.ErrNothingCompared)
}

func TestDebtCheck_RefusesANewImportAroundASharedComponent(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "autopus.yaml", "mode: full\nproject_name: demo\nplatforms: [claude-code]\nlint:\n  shared_components:\n"+
		"    - path: src/ui/dialog.tsx\n      replaces: [\"@radix-ui/react-dialog\"]\n")
	writeFile(t, dir, "src/old.tsx", "import * as D from '@radix-ui/react-dialog'\n")
	writeFile(t, dir, ".autopus/debt/baseline.json", "{\"version\": 6, \"items\": []}\n")
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "base"}} {
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	t.Chdir(dir)
	check := func() (string, error) {
		cmd := newDebtCheckCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"--base", "HEAD"})
		err := cmd.ExecuteContext(t.Context())
		return out.String(), err
	}
	_, err := check()
	require.NoError(t, err)
	writeFile(t, dir, "src/new.tsx", "import * as D from '@radix-ui/react-dialog'\n")
	out, err := check()
	require.Error(t, err)
	assert.Contains(t, out, "src/new.tsx:1 shared-component")
	assert.Contains(t, out, "use src/ui/dialog.tsx")
	assert.NotContains(t, out, "src/old.tsx")

	// A configuration that does not load must not switch the check off.
	writeFile(t, dir, "autopus.yaml", "mode: full\nproject_name: demo\nplatforms: [claude-code]\nlint:\n  shared_components:\n    - path: src/ui/dialog.tsx\n")
	_, err = check()
	require.ErrorContains(t, err, "lint.shared_components is not checked")
	_, warning := changeGate(t.Context(), stopHookInput{SessionID: t.Name()}, dir, nil)
	assert.Contains(t, warning, "lint.shared_components is not checked")
}

func TestChecklistRecord_ProposesAPrincipleAtTheSecondDesignCorrection(t *testing.T) {
	record := func(source, cause, path string) string {
		cmd := newChecklistRecordCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"--source", source, "--cause", cause, "--pattern", "too much text", "--resolution", "cut it",
			"--missed-by", "ux-first", "--when-path", path})
		require.NoError(t, cmd.Execute())
		return out.String()
	}
	dir := t.TempDir()
	out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput()
	require.NoError(t, err, string(out))
	t.Chdir(dir)
	const proposal = "`First Principle` section of DESIGN.md"
	assert.NotContains(t, record("user", "design:text", "src/**/*.tsx"), proposal)
	assert.NotContains(t, record("user", "design:color", "src/**/*.tsx"), proposal)
	assert.NotContains(t, record("review", "design:text", "src/**/*.tsx"), proposal)
	assert.Contains(t, record("user", "design:text", "src/a.css"), proposal)
	for i, path := range []string{"src/A.vue", "src/ui/**", "src/**/*.{ts,tsx}"} {
		cause := "text" + string(rune('a'+i))
		assert.NotContains(t, record("user", cause, path), proposal)
		assert.Contains(t, record("user", cause, path), proposal)
	}
	record("user", "timeout", "api/*.go")
	assert.NotContains(t, record("user", "timeout", "api/*.go"), proposal)
}
