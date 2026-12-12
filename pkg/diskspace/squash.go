package diskspace

import (
	"context"
	"os"
	"strings"
)

// Merge kinds: how a candidate's HEAD or tip was proven to be in the base.
const (
	// MergeAncestor is a HEAD or tip that is an ancestor of the base.
	MergeAncestor = "merged"
	// MergeSquash is a HEAD or tip whose changes the base already holds
	// although its commits are not in it: a squash merge, or a merge of a
	// bundle branch that was itself squash-merged (squashMerged).
	MergeSquash = "squash_merged"
)

// inBase re-reads, right before a removal or deletion, that head is still in
// base by the kind of merge that selected it: an ancestor, or, only for a
// candidate selected as squash-merged, squash-merged. A git failure is false.
func inBase(ctx context.Context, run Runner, dir, head, base, kind string) bool {
	if base == "" {
		return false
	}
	_, err := git(ctx, run, dir, "merge-base", "--is-ancestor", head, base)
	switch exitCode(err) {
	case 0:
		return true
	case 1:
		return kind == MergeSquash && squashMerged(ctx, run, dir, head, base)
	}
	return false
}

// squashMerged reports whether head, not an ancestor of base, changed
// something since their merge base and merging it into base changes nothing:
// `git merge-tree --write-tree base head` succeeds without a conflict and its
// tree is base's tree. That holds after a squash merge even when base later
// edited the same files. Only refs already in the repository are read; new
// trees merge-tree writes go to a throwaway object directory. Git still
// freshens the mtime of an object it would rewrite, so merge-tree runs only
// after onlyPathsBaseChanged: a branch with a change base never touched, the
// usual unmerged one, is rejected without it and leaves the repository
// byte-identical. Any git failure, a conflict included, is false.
func squashMerged(ctx context.Context, run Runner, dir, head, base string) bool {
	out, err := git(ctx, run, dir, "merge-base", head, base)
	mb := strings.TrimSpace(string(out))
	if err != nil || mb == "" {
		return false
	}
	// head and base are commit ids, HEAD, or full refs: never options. Both
	// --verify (one argument only) and --end-of-options (echoed back) are
	// unusable here.
	out, err = git(ctx, run, dir, "rev-parse", mb+"^{tree}", head+"^{tree}", base+"^{tree}")
	trees := strings.Fields(string(out))
	if err != nil || len(trees) != 3 || trees[0] == trees[1] {
		// An empty branch, or one whose commits cancel out, merged nothing.
		return false
	}
	if !onlyPathsBaseChanged(ctx, run, dir, mb, head, base) {
		return false
	}
	merged, ok := quarantinedMergeTree(ctx, run, dir, base, head)
	return ok && merged == trees[2]
}

// onlyPathsBaseChanged reports whether every path head changed since mb was
// changed by base too. A path only head changed would change base when
// merged, so false proves "not squash-merged" with reads alone; true proves
// nothing and leaves the answer to merge-tree. Renames are not followed,
// which can only turn a squash merge into a false (kept) answer.
func onlyPathsBaseChanged(ctx context.Context, run Runner, dir, mb, head, base string) bool {
	changed := func(to string) (map[string]bool, bool) {
		out, err := git(ctx, run, dir, "diff", "--name-only", "-z", "--no-renames", "--no-ext-diff",
			"--ignore-submodules=none", mb, to, "--")
		if err != nil {
			return nil, false
		}
		paths := map[string]bool{}
		for _, p := range strings.Split(string(out), "\x00") {
			if p != "" {
				paths[p] = true
			}
		}
		return paths, true
	}
	headPaths, ok := changed(head)
	if !ok {
		return false
	}
	basePaths, ok := changed(base)
	if !ok {
		return false
	}
	for p := range headPaths {
		if !basePaths[p] {
			return false
		}
	}
	return true
}

// quarantinedMergeTree runs `git merge-tree --write-tree base head` with a
// temporary object directory in front of the repository's, as git's own
// receive-pack quarantine does, and returns the merged tree. ok is false on
// a conflict (exit 1) or any other failure.
//
// The merge is git's built-in one: a merge driver named by attributes or
// merge.default could resolve a real change away (merge=union does) and
// would run a configured program during a read-only scan. Attributes come
// from an empty tree with the global and system files off, merge.default is
// cleared, and a repository with info/attributes, which no flag turns off,
// is never squash-merged. Lazy fetches of a partial clone are refused:
// missing objects make the answer false instead of a network call.
func quarantinedMergeTree(ctx context.Context, run Runner, dir, base, head string) (string, bool) {
	out, err := git(ctx, run, dir, "rev-parse", "--path-format=absolute", "--git-path", "objects", "--git-path", "info/attributes")
	paths := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(paths) != 2 || paths[0] == "" {
		return "", false
	}
	if info, err := os.Stat(paths[1]); err == nil && info.Size() > 0 || err != nil && !os.IsNotExist(err) {
		return "", false
	}
	empty, err := git(ctx, run, dir, "hash-object", "-t", "tree", os.DevNull)
	if err != nil || strings.TrimSpace(string(empty)) == "" {
		return "", false
	}
	quarantine, err := os.MkdirTemp("", "autopus-squash-")
	if err != nil {
		return "", false
	}
	// autopus:allow unsafe-write the directory is the fresh os.MkdirTemp one made above, holding only merge-tree's objects
	defer func() { _ = os.RemoveAll(quarantine) }()
	alternates := paths[0]
	if inherited := os.Getenv("GIT_ALTERNATE_OBJECT_DIRECTORIES"); inherited != "" {
		alternates += string(os.PathListSeparator) + inherited
	}
	env := []string{"GIT_OBJECT_DIRECTORY=" + quarantine, "GIT_ALTERNATE_OBJECT_DIRECTORIES=" + alternates,
		"GIT_ATTR_NOSYSTEM=1", "GIT_NO_LAZY_FETCH=1"}
	out, err = run(ctx, dir, env, "git", "--no-optional-locks", "--attr-source="+strings.TrimSpace(string(empty)),
		"-c", "core.attributesFile="+os.DevNull, "-c", "merge.default=", "-c", "merge.renormalize=false",
		"merge-tree", "--write-tree", base, head)
	if err != nil {
		return "", false
	}
	tree, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(tree), true
}

// restoreCommand is the command, run anywhere, that recreates branch name at
// tip in the repository whose main worktree is root.
func restoreCommand(root, name, tip string) string {
	prefix := "git -C " + ShellQuote(root) + " "
	if strings.HasPrefix(name, "-") || name == "HEAD" {
		// git branch refuses these names, which update-ref may have created;
		// the empty old value refuses to overwrite a branch made since.
		return prefix + "update-ref " + ShellQuote("refs/heads/"+name) + " " + tip + " ''"
	}
	return prefix + "branch -- " + ShellQuote(name) + " " + tip
}
