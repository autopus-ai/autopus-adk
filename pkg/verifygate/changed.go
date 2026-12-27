// Package verifygate runs the project's own build and tests on the files an
// agent session changed, so a session cannot end on code that does not build
// or pass its tests.
package verifygate

import (
	"bytes"
	"context"
	"os/exec"
	"slices"
	"strings"
)

// ChangedFiles lists the paths that differ from HEAD in dir's work tree,
// including untracked files but excluding removals, relative to the repository root. ok is false
// when dir is not inside a git work tree.
func ChangedFiles(ctx context.Context, dir string) (root string, files []string, ok bool) {
	return changedFiles(ctx, dir, false)
}

// StopChanges also includes removed paths. Deleting an implementation can
// break a caller even if the caller itself has no edits.
func StopChanges(ctx context.Context, dir string) (root string, files []string, ok bool) {
	return changedFiles(ctx, dir, true)
}

func changedFiles(ctx context.Context, dir string, includeDeleted bool) (root string, files []string, ok bool) {
	top, err := gitOutput(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", nil, false
	}
	root = strings.TrimSpace(string(top))
	out, err := gitOutput(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return root, nil, false
	}
	if includeDeleted {
		present, deleted := parseStatusZ(out)
		return root, withoutHarnessPaths(append(present, deleted...)), true
	}
	return root, withoutHarnessPaths(parsePorcelainZ(out)), true
}

// harnessDirs hold harness state and generated platform files. A change
// there is the harness's own output (QA findings, regenerated skills), not
// the product change the gate verifies.
var harnessDirs = []string{".autopus/", ".claude/", ".codex/", ".gemini/", ".opencode/", ".omp/", ".agents/"}

func withoutHarnessPaths(files []string) []string {
	kept := files[:0]
	for _, f := range files {
		if !slices.ContainsFunc(harnessDirs, func(dir string) bool { return strings.HasPrefix(f, dir) }) {
			kept = append(kept, f)
		}
	}
	return kept
}

// parsePorcelainZ reads `git status --porcelain=v1 -z` output: the paths
// that exist in the work tree.
func parsePorcelainZ(out []byte) []string {
	present, _ := parseStatusZ(out)
	return present
}

// parseStatusZ splits `git status --porcelain=v1 -z` output into paths
// that exist in the work tree and paths the change deleted. A rename or
// copy entry is followed by its source path: a rename's source is gone.
func parseStatusZ(out []byte) (present, deleted []string) {
	fields := bytes.Split(out, []byte{0})
	for i := 0; i < len(fields); i++ {
		entry := fields[i]
		if len(entry) < 4 {
			continue
		}
		status, path := string(entry[:2]), string(entry[3:])
		if (status[0] == 'R' || status[0] == 'C') && i+1 < len(fields) {
			i++
			if status[0] == 'R' {
				deleted = append(deleted, string(fields[i]))
			}
		}
		if status[0] == 'D' || status[1] == 'D' {
			deleted = append(deleted, path)
			continue
		}
		present = append(present, path)
	}
	return present, deleted
}

// WorkTreeStatus lists every path root's work tree changes against HEAD,
// harness directories included: the paths that exist (modified, added,
// untracked) and the paths it deleted, relative to root.
func WorkTreeStatus(ctx context.Context, root string) (present, deleted []string, err error) {
	out, err := gitOutput(ctx, root, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, nil, err
	}
	present, deleted = parseStatusZ(out)
	return present, deleted, nil
}

func gitOutput(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	return cmd.Output()
}
