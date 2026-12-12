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
// copy that keeps its identity but none of its file claims. Update then plans
// as for files it never managed: an existing file is backed up before it is
// replaced, an unrecorded agent definition is kept, and nothing is removed on
// the manifest's word. The one claim kept is a marker-policy claim on the
// project config whose marked block is exactly the retired bridge a
// pre-v0.50.118 release wrote: it lets update strip that block, which holds
// nothing of the user's. A marked block with anything else loses the claim,
// as stripping it would take user entries with it. Genuine
// stale files of a legacy install stay behind; that costs disk, while
// trusting a foreign claim costs the user's files.
func rewriteUnverifiedOMPManifest(workspace *ompRootedWorkspace, path string) error {
	data, _, err := workspace.readFile(path, 4<<20)
	if err != nil {
		return err
	}
	var manifest adapter.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("매니페스트 파싱 실패: %w", err)
	}
	config, _, err := workspace.readFile(configFile, 4<<20)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	out, err := json.MarshalIndent(withoutUnverifiedOMPClaims(&manifest, config), "", "  ")
	if err != nil {
		return fmt.Errorf("manifest serialize: %w", err)
	}
	if err := workspace.atomicWrite(path, append(out, '\n'), 0o600); err != nil {
		return fmt.Errorf("rewrite unverified OMP manifest %s: %w", path, err)
	}
	return nil
}

// withoutUnverifiedOMPClaims returns a copy of manifest that keeps its
// identity and only the claims rewriteUnverifiedOMPManifest keeps; config is
// the project config's current bytes, nil when it is missing.
func withoutUnverifiedOMPClaims(manifest *adapter.Manifest, config []byte) *adapter.Manifest {
	untrusted := *manifest
	untrusted.Files = map[string]adapter.ManifestFile{}
	previous, ok := manifest.Files[configFile]
	if ok && previous.Policy == adapter.OverwriteMarker && ompMarkedBlockIsLegacyBridge(string(config)) {
		untrusted.Files[configFile] = previous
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
	// A read failure drops the config claim, as update does for a config it
	// cannot show to be the bridge.
	config, _ := os.ReadFile(filepath.Join(root, configFile))
	return withoutUnverifiedOMPClaims(manifest, config)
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
