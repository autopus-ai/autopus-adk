package omp

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// generateWithClaimedUserSkill installs OMP, adds a user skill and records it
// in the manifest as if ADK managed it, leaving the manifest at mode perm.
func generateWithClaimedUserSkill(t *testing.T, perm os.FileMode) (root, skillPath string, skill []byte) {
	t.Helper()
	root = t.TempDir()
	_, err := NewWithRoot(root).Generate(context.Background(), configForOMP())
	require.NoError(t, err)

	skillPath = filepath.Join(".omp", "skills", "user-skill", "SKILL.md")
	skill = []byte("user-owned skill\n")
	full := filepath.Join(root, skillPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, skill, 0o644))

	manifest, err := adapter.LoadManifest(root, adapterName)
	require.NoError(t, err)
	manifest.Files[skillPath] = adapter.ManifestFile{
		Checksum: adapter.Checksum(string(skill)),
		Policy:   adapter.OverwriteAlways,
	}
	require.NoError(t, manifest.Save(root))
	require.NoError(t, os.Chmod(filepath.Join(root, ".autopus", adapterName+"-manifest.json"), perm))
	return root, skillPath, skill
}

func TestOMPUpdate_OwnerOnlyManifestClaimRemovesTheFile(t *testing.T) {
	t.Parallel()
	// Control: a manifest this machine wrote (0600) is trusted, so a claim on a
	// file the new generation no longer produces removes it.
	root, skillPath, _ := generateWithClaimedUserSkill(t, 0o600)

	_, err := NewWithRoot(root).Update(context.Background(), configForOMP())
	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(root, skillPath))
}

func TestOMPUpdate_HardenedLegacyManifestClaimsNothing(t *testing.T) {
	t.Parallel()
	root, skillPath, skill := generateWithClaimedUserSkill(t, 0o644)
	adapterUnderTest := NewWithRoot(root)

	_, err := adapterUnderTest.Update(context.Background(), configForOMP())
	require.NoError(t, err)
	got, err := os.ReadFile(filepath.Join(root, skillPath))
	require.NoError(t, err)
	assert.Equal(t, skill, got, "update keeps a file only the unverified manifest claimed")

	manifest, err := adapter.LoadManifest(root, adapterName)
	require.NoError(t, err)
	assert.NotContains(t, manifest.Files, skillPath, "the claim is not carried into the rewritten manifest")
	require.NotEmpty(t, manifest.Files, "generated files are still recorded")

	require.NoError(t, adapterUnderTest.Clean(context.Background()))
	got, err = os.ReadFile(filepath.Join(root, skillPath))
	require.NoError(t, err)
	assert.Equal(t, skill, got, "a later remove keeps it too")
	for path := range manifest.Files {
		assert.NoFileExists(t, filepath.Join(root, path), "remove still deletes what this machine generated")
	}
}

func TestOMPUpdate_HardenedLegacyManifestKeepsGeneratedFilesCurrent(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	adapterUnderTest := NewWithRoot(root)
	_, err := adapterUnderTest.Generate(context.Background(), configForOMP())
	require.NoError(t, err)
	before, err := adapter.LoadManifest(root, adapterName)
	require.NoError(t, err)
	require.NotEmpty(t, before.Files)
	// A generated skill is template output with no state of its own; agent
	// definitions are kept as the user's when the manifest is unverified.
	var generated string
	for _, path := range slices.Sorted(maps.Keys(before.Files)) {
		if strings.HasPrefix(filepath.ToSlash(path), ".omp/skills/") {
			generated = path
			break
		}
	}
	require.NotEmpty(t, generated)
	want, err := os.ReadFile(filepath.Join(root, generated))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, generated), []byte("stale\n"), 0o644))
	require.NoError(t, os.Chmod(filepath.Join(root, ".autopus", adapterName+"-manifest.json"), 0o644))

	_, err = adapterUnderTest.Update(context.Background(), configForOMP())
	require.NoError(t, err)
	got, err := os.ReadFile(filepath.Join(root, generated))
	require.NoError(t, err)
	assert.Equal(t, want, got, "a generated file is rewritten from the current templates")
	after, err := adapter.LoadManifest(root, adapterName)
	require.NoError(t, err)
	assert.Contains(t, after.Files, generated)
}

func TestPreviewManifest_PlansFromWhatUpdateTrusts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		perm    os.FileMode
		trusted bool
	}{{0o600, true}, {0o644, false}} {
		root, skillPath, _ := generateWithClaimedUserSkill(t, tc.perm)
		manifest, err := adapter.LoadManifest(root, adapterName)
		require.NoError(t, err)

		planned := PreviewManifest(root, manifest)
		_, claimed := planned.Files[skillPath]
		assert.Equal(t, tc.trusted, claimed, "mode %#o", tc.perm)
	}
}
