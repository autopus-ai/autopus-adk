package omp

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testdata/v0.50.92 holds files copied from a project v0.50.92 initialised:
// executor.md, an agent the current release no longer generates, and
// reviewer.md, one it still generates with different bytes.
var ompV05092Samples = []string{".omp/agents/executor.md", ".omp/agents/reviewer.md"}

func readV05092Sample(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "v0.50.92", filepath.FromSlash(rel)))
	require.NoError(t, err)
	return data
}

func TestOMPV05092Outputs_RecordTheBytesThatReleaseWrote(t *testing.T) {
	t.Parallel()
	for _, rel := range ompV05092Samples {
		assert.Equal(t, ompV05092Outputs[rel], adapter.Checksum(string(readV05092Sample(t, rel))), rel)
	}
	assert.NotContains(t, ompV05092Outputs, configFile, "the config is judged by its marked block, never by its bytes")
}

// A real v0.50.92 install upgrades like any other: the outputs it generated
// are refreshed or pruned, while a claimed file the user changed stays.
func TestOMPUpdate_UnverifiedLegacyManifestStillManagesV05092Outputs(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	adapterUnderTest := NewWithRoot(root)
	_, err := adapterUnderTest.Generate(context.Background(), configForOMP())
	require.NoError(t, err)
	current, err := os.ReadFile(filepath.Join(root, ".omp", "agents", "reviewer.md"))
	require.NoError(t, err)
	require.NoFileExists(t, filepath.Join(root, ".omp", "agents", "executor.md"),
		"premise: the current release no longer generates executor.md")

	manifest, err := adapter.LoadManifest(root, adapterName)
	require.NoError(t, err)
	for _, rel := range ompV05092Samples {
		data := readV05092Sample(t, rel)
		require.NoError(t, os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), data, 0o644))
		manifest.Files[rel] = adapter.ManifestFile{Checksum: adapter.Checksum(string(data)), Policy: adapter.OverwriteAlways}
	}
	edited := append(readV05092Sample(t, ".omp/agents/executor.md"), []byte("\nmy own note\n")...)
	editedRel := ".omp/agents/architect.md"
	require.NoError(t, os.WriteFile(filepath.Join(root, filepath.FromSlash(editedRel)), edited, 0o644))
	manifest.Files[editedRel] = adapter.ManifestFile{Checksum: adapter.Checksum(string(edited)), Policy: adapter.OverwriteAlways}
	require.NoError(t, manifest.Save(root))
	require.NoError(t, os.Chmod(filepath.Join(root, ".autopus", adapterName+"-manifest.json"), 0o644))

	_, err = adapterUnderTest.Update(context.Background(), configForOMP())
	require.NoError(t, err)

	assert.NoFileExists(t, filepath.Join(root, ".omp", "agents", "executor.md"), "a v0.50.92 output no longer generated is pruned")
	got, err := os.ReadFile(filepath.Join(root, ".omp", "agents", "reviewer.md"))
	require.NoError(t, err)
	assert.Equal(t, current, got, "a v0.50.92 output still generated is refreshed")
	got, err = os.ReadFile(filepath.Join(root, filepath.FromSlash(editedRel)))
	require.NoError(t, err)
	assert.Equal(t, edited, got, "a claimed file no trusted record matches stays")
}

func TestPreviewManifest_KeepsOnlyClaimsTrustedRecordsBack(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	rel := ".omp/agents/executor.md"
	sample := readV05092Sample(t, rel)
	full := filepath.Join(root, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	manifest := adapter.NewManifest(adapterName)
	manifest.Files[rel] = adapter.ManifestFile{Checksum: adapter.Checksum(string(sample)), Policy: adapter.OverwriteAlways}
	require.NoError(t, manifest.Save(root))
	require.NoError(t, os.Chmod(filepath.Join(root, ".autopus", adapterName+"-manifest.json"), 0o644))

	require.NoError(t, os.WriteFile(full, sample, 0o644))
	assert.Contains(t, PreviewManifest(root, manifest).Files, rel, "bytes v0.50.92 wrote keep their claim")

	require.NoError(t, os.WriteFile(full, append(sample, '\n'), 0o644))
	assert.NotContains(t, PreviewManifest(root, manifest).Files, rel, "edited bytes lose it")
}

// v0.50.92 keyed its manifest with filepath.Join, so on Windows a key holds
// backslashes while the record uses slashes. On other systems the native key
// already is the slash form, and this only pins that the lookup still works.
func TestWithoutUnverifiedOMPClaims_MatchesTheRecordUnderANativeKey(t *testing.T) {
	t.Parallel()
	rel := ".omp/agents/executor.md"
	sample := readV05092Sample(t, rel)
	native := filepath.FromSlash(rel)
	manifest := adapter.NewManifest(adapterName)
	manifest.Files[native] = adapter.ManifestFile{Checksum: "unverified", Policy: adapter.OverwriteAlways}
	read := func(got string) ([]byte, error) {
		require.Equal(t, native, got)
		return sample, nil
	}

	kept := withoutUnverifiedOMPClaims(manifest, read, ompV05092Outputs)
	require.Contains(t, kept.Files, native)
	assert.Equal(t, ompV05092Outputs[rel], kept.Files[native].Checksum)
}
