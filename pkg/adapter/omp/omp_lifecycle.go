package omp

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

// Validate checks the validity of installed OMP files.
func (a *Adapter) Validate(ctx context.Context) ([]adapter.ValidationError, error) {
	return a.validateInstalledSurface(ctx)
}

// Clean removes files created by this adapter.
func (a *Adapter) Clean(ctx context.Context) error {
	_, err := a.CleanWithReceipt(ctx)
	return err
}

// cleanPruneRoots includes current native roots and legacy roots. Clean still
// selects only paths recorded in the OMP manifest, so foreign files are safe.
func (a *Adapter) cleanPruneRoots() []string {
	return ompExclusivePruneRoots()
}

func isPruneEligible(path string, roots []string) bool {
	return adapter.IsPruneEligible(path, roots)
}

func removeEmptyParents(root, dir string) error {
	cleanRoot := filepath.Clean(root)
	current := filepath.Clean(dir)
	for current != cleanRoot && current != "." {
		// The same parent-symlink hazard applies to directory removal, so stop
		// the walk as soon as a level cannot be proven to live in the workspace.
		if !withinWorkspace(cleanRoot, current) {
			return nil
		}
		if ascend, err := adapter.RemoveEmptyDirLevel(current); err != nil || !ascend {
			return err
		}
		current = filepath.Dir(current)
	}
	return nil
}

// withinWorkspace reports whether candidate resolves inside root once every
// symlink on both paths is followed. A directory that resolves elsewhere is not
// ours to remove.
func withinWorkspace(root, candidate string) bool {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	realCandidate, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		// A path that no longer exists cannot be removed through a link either.
		return os.IsNotExist(err)
	}
	return realCandidate == realRoot ||
		strings.HasPrefix(realCandidate, realRoot+string(os.PathSeparator))
}
