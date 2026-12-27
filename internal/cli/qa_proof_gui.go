package cli

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/qa/capture"
	"github.com/insajin/autopus-adk/pkg/qa/scenario"
)

// The Playwright reporter pins paths relative to testDir and hashes the
// concatenated spec bodies in the same order as spec_refs. Screen names are
// only meaningful within the compiled spec that emitted them.
func checkProofReplay(root string, index capture.Index, id string) error {
	ref := scenario.GeneratedDirName + "/" + id + ".spec.ts"
	if index.Replay == nil || !slices.Contains(index.Replay.SpecRefs, ref) {
		return fmt.Errorf("no recorded execution of %s", ref)
	}
	dir, _ := scenario.TestDir(root)
	h := sha256.New()
	for _, name := range index.Replay.SpecRefs {
		if !filepath.IsLocal(name) {
			return fmt.Errorf("invalid replay spec %q", name)
		}
		file, err := adapter.SafeWorkspacePath(root, filepath.Join(dir, name))
		if err != nil {
			return err
		}
		info, err := os.Lstat(file)
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("missing replay spec %s", name)
		}
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		_, err = io.Copy(h, f)
		_ = f.Close()
		if err != nil {
			return err
		}
	}
	if fmt.Sprintf("sha256:%x", h.Sum(nil)) != index.Replay.Digest {
		return fmt.Errorf("stale replay digest for %s", id)
	}
	return nil
}
