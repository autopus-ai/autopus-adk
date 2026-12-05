package diskspace

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// harnessOutputDirs are where the harness writes regenerable QA output inside
// a worktree, relative to its root: rejected generator replies, hunt
// findings, and generated scenario candidates awaiting promotion. Each is
// rebuilt by rerunning the command that wrote it. Authored QA input, such as
// .autopus/qa/test-scenarios/INTENT-*.yaml or a promoted scenario, is not
// listed: an untracked one keeps its worktree dirty.
var harnessOutputDirs = []string{
	".autopus/qa/generate/",
	".autopus/qa/hunt/",
	".autopus/qa/test-scenarios/candidates/",
	".autopus/qa/scenarios/candidates/",
}

// underHarnessOutput reports whether rel, a slash-separated path git printed
// relative to the worktree root, lies strictly inside a harness output
// directory. allowDir also accepts a directory entry (trailing slash), the
// form git collapses a wholly untracked directory to.
func underHarnessOutput(rel string, allowDir bool) bool {
	if strings.HasSuffix(rel, "/") && !allowDir {
		return false
	}
	for _, part := range strings.Split(strings.TrimSuffix(rel, "/"), "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	for _, dir := range harnessOutputDirs {
		if strings.HasPrefix(rel, dir) && len(rel) > len(dir) {
			return true
		}
	}
	return false
}

// harnessOutputOnly lists every untracked file of the worktree at path when
// all of them lie inside harness output directories and nothing else is
// modified, staged, or untracked; ok is false otherwise, or when git fails.
// Untracked files are listed one by one, so a collapsed directory never
// hides an authored file.
func harnessOutputOnly(ctx context.Context, run Runner, path string) (files []string, ok bool) {
	out, err := git(ctx, run, path, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, false
	}
	for _, record := range strings.Split(string(out), "\x00") {
		if record == "" {
			continue
		}
		rel, untracked := strings.CutPrefix(record, "?? ")
		if !untracked || !underHarnessOutput(rel, false) {
			return nil, false
		}
		files = append(files, rel)
	}
	slices.Sort(files)
	return files, len(files) > 0
}

// harnessOutputCandidates turns the listed output files of the worktree at
// root into file removal candidates, each relative to its re-identified
// parent directory. ok is false when a file or a directory on its path is a
// symlink or not owned by uid: the worktree is then kept as dirty.
func harnessOutputCandidates(root string, rels []string, uid int) ([]ReclaimCandidate, bool) {
	var out []ReclaimCandidate
	for _, rel := range rels {
		parts := strings.Split(rel, "/")
		dir := root
		for _, part := range parts[:len(parts)-1] {
			dir = filepath.Join(dir, part)
			info, err := os.Lstat(dir)
			if err != nil || !info.IsDir() {
				return nil, false
			}
		}
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			return nil, false
		}
		st := statOf(info)
		if st.uid >= 0 && st.uid != uid {
			return nil, false
		}
		parent, ok := parentRoot(path)
		if !ok {
			return nil, false
		}
		out = append(out, ReclaimCandidate{Kind: ReclaimRegenerable, Path: path, Reason: ReasonHarnessOutput,
			Bytes: st.alloc, ID: st.id, parent: parent,
			entry: Candidate{Rule: ReclaimRegenerable, Entry: Entry{Rel: info.Name(), ID: st.id, UID: st.uid,
				Size: info.Size(), ModTime: info.ModTime(), Newest: info.ModTime(), Bytes: st.alloc}}})
	}
	return out, true
}

// ReasonHarnessOutput names a regenerable harness output file removed as
// part of its worktree's removal.
const ReasonHarnessOutput = "harness_output"

// removeHarnessOutput deletes a candidate's harness output files, each one
// re-identified (identity, size, mtime) and never through a symlink. It
// returns the outcome for the worktree: outcomeDeleted when every file is
// gone, so `git worktree remove`, which keeps refusing any untracked file,
// may run; outcomeFailed with the failures when a removal failed; otherwise
// the worktree changed since the scan.
func removeHarnessOutput(c ReclaimCandidate, uid int) (outcome, []string) {
	if len(c.harnessOutput) == 0 {
		return outcomeDeleted, nil
	}
	counters := ApplyParented(c.harnessOutput, uid)
	switch {
	case counters.Regenerable+counters.Vanished == len(c.harnessOutput):
		return outcomeDeleted, nil
	case counters.Failed > 0:
		return outcomeFailed, counters.Failures
	}
	return outcomeChanged, nil
}
