package omp

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

// hardenLegacyOMPFilesForUpdate narrows the read-only modes written by
// pre-v0.50.109 releases before update admits their manifest or sensitive
// project config. Clean remains fail-closed and never performs this migration.
//
// A manifest that is not 0600 may come from somewhere other than this machine
// (a git checkout, an archive), so its file claims cannot decide what update
// or a later remove deletes. The manifest is rewritten without them before
// any step that can fail: a mode change alone would leave the claims behind
// as this machine's own once an update fails, and the next run would trust
// them. Both modes are checked before either file changes.
func hardenLegacyOMPFilesForUpdate(workspace *ompRootedWorkspace, platform string) error {
	manifestPath := filepath.Join(".autopus", platform+"-manifest.json")
	manifestLegacy, err := legacyOMPFileNeedsHardening(workspace, manifestPath)
	if err != nil {
		return err
	}
	configLegacy, err := legacyOMPFileNeedsHardening(workspace, configFile)
	if err != nil {
		return err
	}
	if manifestLegacy {
		if err := rewriteUnverifiedOMPManifest(workspace, manifestPath); err != nil {
			return err
		}
	}
	if configLegacy {
		return hardenLegacyOMPFileForUpdate(workspace, configFile)
	}
	return nil
}

// legacyOMPFileNeedsHardening reports whether path holds a legacy read-only
// mode update may narrow, and refuses any other mode that is not 0600.
func legacyOMPFileNeedsHardening(workspace *ompRootedWorkspace, path string) (legacy bool, returnErr error) {
	file, info, err := workspace.openRegular(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { returnErr = errors.Join(returnErr, file.Close()) }()
	perm := info.Mode().Perm()
	if perm == 0o600 {
		return false, nil
	}
	if perm&0o600 != 0o600 || perm&0o022 != 0 || perm&^os.FileMode(0o644) != 0 {
		return false, fmt.Errorf("OMP path %s must have mode 0600", path)
	}
	return true, nil
}

// rewriteUnverifiedOMPManifest replaces a legacy manifest with an owner-only
// copy that keeps its identity and only the claims that trusted records back:
//   - a file whose bytes on disk are exactly what v0.50.92 generated at that
//     path (ompV05092Outputs) is ADK's own output, so update may refresh or
//     prune it as before;
//   - a marker-policy claim on the project config whose marked block is exactly
//     the retired bridge, so update may strip that block.
//
// Every other claim is dropped, so update plans as for a file it never
// managed: an existing file is backed up before it is replaced, an unrecorded
// agent definition is kept, and nothing else is removed on the manifest's
// word. A file the user changed, or one no record can vouch for, therefore
// stays.
func rewriteUnverifiedOMPManifest(workspace *ompRootedWorkspace, path string) error {
	data, _, err := workspace.readFile(path, 4<<20)
	if err != nil {
		return err
	}
	var manifest adapter.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("매니페스트 파싱 실패: %w", err)
	}
	read := func(rel string) ([]byte, error) {
		data, _, err := workspace.readFile(rel, 4<<20)
		return data, err
	}
	out, err := json.MarshalIndent(withoutUnverifiedOMPClaims(&manifest, read, ompV05092Outputs), "", "  ")
	if err != nil {
		return fmt.Errorf("manifest serialize: %w", err)
	}
	if err := workspace.atomicWrite(path, append(out, '\n'), 0o600); err != nil {
		return fmt.Errorf("rewrite unverified OMP manifest %s: %w", path, err)
	}
	return nil
}

// withoutUnverifiedOMPClaims returns a copy of manifest that keeps its
// identity and only the claims rewriteUnverifiedOMPManifest keeps. read
// returns a project file's bytes; outputs maps a path to the checksum of the
// bytes a trusted release generated there.
func withoutUnverifiedOMPClaims(
	manifest *adapter.Manifest,
	read func(rel string) ([]byte, error),
	outputs map[string]string,
) *adapter.Manifest {
	untrusted := *manifest
	untrusted.Files = map[string]adapter.ManifestFile{}
	for rel, previous := range manifest.Files {
		// v0.50.92 keyed its manifest with the OS separator; the record uses
		// slashes.
		want, known := outputs[filepath.ToSlash(rel)]
		if filepath.ToSlash(rel) != configFile && !known {
			continue
		}
		data, err := read(rel)
		if err != nil {
			// Missing, unsafe or unreadable: nothing shows it is ADK's output,
			// so the file is left as it is.
			continue
		}
		if filepath.ToSlash(rel) == configFile {
			if previous.Policy == adapter.OverwriteMarker && ompMarkedBlockIsLegacyBridge(string(data)) {
				untrusted.Files[rel] = adapter.ManifestFile{Checksum: previous.Checksum, Policy: adapter.OverwriteMarker}
			}
			continue
		}
		if adapter.Checksum(string(data)) == want {
			// Built from the trusted record, not the unverified entry: v0.50.92
			// recorded every one of these files under the always policy.
			untrusted.Files[rel] = adapter.ManifestFile{Checksum: want, Policy: adapter.OverwriteAlways}
		}
	}
	return &untrusted
}

// ompLegacyBridgeLines is the marked block a pre-v0.50.118 release kept in the
// project config, one trimmed line each.
var ompLegacyBridgeLines = []string{"skills:", "customDirectories:", "- .agents/skills"}

// ompMarkedBlockIsLegacyBridge reports whether config holds one marked block
// and that block is exactly the retired bridge.
func ompMarkedBlockIsLegacyBridge(config string) bool {
	lines := splitOMPRawLines(config)
	span, found, err := findOMPMarkerSpan(config, lines)
	if err != nil || !found || span.endLine-span.beginLine-1 != len(ompLegacyBridgeLines) {
		return false
	}
	for i, want := range ompLegacyBridgeLines {
		if strings.TrimSpace(lines[span.beginLine+1+i].text) != want {
			return false
		}
	}
	return true
}

// PreviewManifest returns the manifest an OMP update would plan from: the
// loaded manifest when root holds it at 0600, and otherwise a copy without the
// claims update drops from an unverified manifest, so a preview reports what
// the update does.
func PreviewManifest(root string, manifest *adapter.Manifest) *adapter.Manifest {
	if manifest == nil {
		return nil
	}
	info, err := os.Lstat(filepath.Join(root, ".autopus", adapterName+"-manifest.json"))
	if err == nil && info.Mode().IsRegular() && info.Mode().Perm() == 0o600 {
		return manifest
	}
	// The same rooted read as update, so a symlink anywhere on a path drops
	// its claim here exactly as it does there.
	workspace, err := openOMPRootedWorkspace(root)
	if err != nil {
		return withoutUnverifiedOMPClaims(manifest, func(string) ([]byte, error) { return nil, err }, ompV05092Outputs)
	}
	defer func() { _ = workspace.Close() }()
	read := func(rel string) ([]byte, error) {
		data, _, err := workspace.readFile(rel, 4<<20)
		return data, err
	}
	return withoutUnverifiedOMPClaims(manifest, read, ompV05092Outputs)
}

func hardenLegacyOMPFileForUpdate(
	workspace *ompRootedWorkspace,
	path string,
) (returnErr error) {
	file, before, err := workspace.openRegular(path)
	if err != nil {
		return err
	}
	defer func() { returnErr = errors.Join(returnErr, file.Close()) }()

	if perm := before.Mode().Perm(); perm&0o600 != 0o600 || perm&0o022 != 0 || perm&^os.FileMode(0o644) != 0 {
		return fmt.Errorf("OMP path %s must have mode 0600", path)
	}
	if err := file.Chmod(0o600); err != nil {
		return fmt.Errorf("harden legacy OMP path %s: %w", path, err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync hardened OMP path %s: %w", path, err)
	}
	after, err := file.Stat()
	if err != nil || !os.SameFile(before, after) || after.Mode().Perm() != 0o600 {
		return fmt.Errorf("OMP path %s changed while hardening legacy permissions", path)
	}
	return nil
}
