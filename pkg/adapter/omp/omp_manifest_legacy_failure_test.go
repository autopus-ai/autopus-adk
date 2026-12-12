package omp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An update that fails after it met an unverified manifest must not leave the
// manifest's claims behind as this machine's own: the next update and a
// remove would act on them.
func TestOMPUpdate_FailedRunLeavesUnverifiedClaimsUntrusted(t *testing.T) {
	t.Parallel()
	root, skillPath, skill := generateWithClaimedUserSkill(t, 0o644)
	ledger := filepath.Join(root, filepath.FromSlash(OMPModelProjectOwnershipRelativePath))
	require.NoError(t, os.Chmod(ledger, 0o644))

	_, err := NewWithRoot(root).Update(context.Background(), configForOMP())
	require.ErrorContains(t, err, "mode 0600", "a ledger copied from git stops the first update")
	// The refusal's advice: move the copy out of .autopus/, then update.
	require.NoError(t, os.Rename(ledger, filepath.Join(t.TempDir(), "moved-ledger.json")))

	_, err = NewWithRoot(root).Update(context.Background(), configForOMP())
	require.NoError(t, err)
	assertUserSkillKept(t, root, skillPath, skill)
	require.NoError(t, NewWithRoot(root).Clean(context.Background()))
	assertUserSkillKept(t, root, skillPath, skill)
}

// Not parallel: the write failure hook is package state.
func TestOMPUpdate_FailedTransactionLeavesUnverifiedClaimsUntrusted(t *testing.T) {
	root, skillPath, skill := generateWithClaimedUserSkill(t, 0o644)
	stale := filepath.Join(root, ".omp", "skills", "auto-doctor", "SKILL.md")
	require.NoError(t, os.WriteFile(stale, []byte("stale\n"), 0o644))
	ompRootedWriteFailureHook = func(_, _ string, _, _ int) error { return errors.New("injected write failure") }
	_, err := NewWithRoot(root).Update(context.Background(), configForOMP())
	ompRootedWriteFailureHook = nil
	require.ErrorContains(t, err, "injected write failure")

	_, err = NewWithRoot(root).Update(context.Background(), configForOMP())
	require.NoError(t, err)
	assertUserSkillKept(t, root, skillPath, skill)
}

func TestOMPUpdate_UnverifiedLegacyManifestStillStripsTheBridge(t *testing.T) {
	project := newClaimProject(t)
	seedOMPLegacyBridge(t, project, "theme:\n  dark: user-theme\n\n")
	require.NoError(t, os.Chmod(filepath.Join(project.root, ".autopus", adapterName+"-manifest.json"), 0o644))

	project.mustRun("update", configForOMP())
	data, ok := project.read(configFile)
	require.True(t, ok)
	assert.Contains(t, data, "user-theme")
	assert.NotContains(t, data, "customDirectories", "the retired bridge block leaves even when the manifest is unverified")
}

func assertUserSkillKept(t *testing.T, root, skillPath string, skill []byte) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, skillPath))
	require.NoError(t, err)
	assert.Equal(t, skill, got)
}

func TestOMPUpdate_UnverifiedLegacyManifestKeepsUserEntriesInTheMarkedBlock(t *testing.T) {
	project := newClaimProject(t)
	seedOMPLegacyBridge(t, project, "theme:\n  dark: user-theme\n\n")
	withUserEntry := markerBeginYml + "\nskills:\n  customDirectories:\n    - .agents/skills\n    - my-team-skills\n" + markerEndYml + "\n"
	project.write(configFile, "theme:\n  dark: user-theme\n\n"+withUserEntry)
	require.NoError(t, os.Chmod(filepath.Join(project.root, ".autopus", adapterName+"-manifest.json"), 0o644))

	_, _ = NewWithRoot(project.root).Update(context.Background(), configForOMP())
	data, ok := project.read(configFile)
	require.True(t, ok)
	assert.Contains(t, data, "my-team-skills", "an unverified claim never strips a marked block that holds user entries")
}
