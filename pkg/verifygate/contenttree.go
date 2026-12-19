package verifygate

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ContentTree is the git tree object id of root's working tree as it is
// now: the tree `git add -A && git commit` would record, with untracked
// files under the harness directories left out (TreeHash leaves them out
// too). A commit of exactly this work has this tree, so a result recorded
// for the working tree can be matched with a commit made after it (TreeHash
// cannot: it includes HEAD). "" when git cannot build it.
//
// git's own `add -A` runs on a private copy of the repository's index, so
// ignore rules, file modes, filters and links follow git exactly and the
// copy's stat cache keeps it from hashing unchanged files. New objects go
// to a private object directory that borrows the repository's objects as an
// alternate: neither the repository's index nor its object store changes.
func ContentTree(ctx context.Context, root string) string {
	paths, err := gitOutput(ctx, root, "rev-parse", "--path-format=absolute", "--git-path", "index", "--git-path", "objects")
	if err != nil {
		return ""
	}
	p := strings.Split(strings.TrimSpace(string(paths)), "\n")
	if len(p) != 2 {
		return ""
	}
	untracked, err := gitOutput(ctx, root, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return ""
	}
	var harness bytes.Buffer
	for _, f := range strings.Split(string(untracked), "\x00") {
		if f != "" && isHarnessPath(f) {
			harness.WriteString(f + "\x00")
		}
	}
	dir, err := os.MkdirTemp("", "autopus-content-tree-")
	if err != nil {
		return ""
	}
	// autopus:allow unsafe-write removes the private temporary directory this function just created with MkdirTemp
	defer func() { _ = os.RemoveAll(dir) }()
	index, objects := filepath.Join(dir, "index"), filepath.Join(dir, "objects")
	if os.Mkdir(objects, 0o700) != nil {
		return ""
	}
	env := append(os.Environ(), "GIT_INDEX_FILE="+index, "GIT_OBJECT_DIRECTORY="+objects,
		"GIT_ALTERNATE_OBJECT_DIRECTORIES="+p[1])
	if !copyIndex(p[0], index) {
		if _, err := gitEnv(ctx, root, env, nil, "read-tree", "HEAD"); err != nil {
			return ""
		}
	}
	steps := [][]string{{"add", "-A", "--", "."}}
	if harness.Len() > 0 {
		steps = append(steps, []string{"update-index", "--force-remove", "-z", "--stdin"})
	}
	for _, args := range steps {
		var in *bytes.Buffer
		if args[0] == "update-index" {
			in = &harness
		}
		if _, err := gitEnv(ctx, root, env, in, args...); err != nil {
			return ""
		}
	}
	out, err := gitEnv(ctx, root, env, nil, "write-tree")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// copyIndex copies the repository's index into the private directory; false
// when there is none yet (a repository with no staged file).
func copyIndex(from, to string) bool {
	// Git uses the index timestamp to decide which same-size entries
	// might be racily clean. A newer copy timestamp hides those edits.
	// Read bytes and timestamp from the same inode across index renames.
	f, err := os.Open(from)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return false
	}
	// autopus:allow unsafe-write writes into the private temporary directory ContentTree just created with MkdirTemp
	if os.WriteFile(to, data, 0600) != nil {
		return false
	}
	return os.Chtimes(to, info.ModTime(), info.ModTime()) == nil
}

func gitEnv(ctx context.Context, dir string, env []string, stdin *bytes.Buffer, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir, cmd.Env = dir, env
	if stdin != nil {
		cmd.Stdin = stdin
	}
	return cmd.Output()
}
