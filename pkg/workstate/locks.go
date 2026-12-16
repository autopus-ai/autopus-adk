package workstate

import (
	"context"
	"errors"
	"os"
	"os/exec"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/oslock"
)

func checkUntracked(ctx context.Context, root string) error {
	tracked, err := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--", stateDir).Output()
	if err != nil || len(tracked) != 0 {
		return errors.New("workstate must be untracked")
	}
	return nil
}

func runLock(ctx context.Context, root, id string) (*filelock.Lock, error) {
	if !identifier.MatchString(id) {
		return nil, errors.New("invalid checkpoint id")
	}
	name, err := adapter.SafeWorkspacePath(root, stateDir+"/run-"+id+".lock")
	if err != nil {
		return nil, err
	}
	return filelock.Acquire(ctx, name, 0)
}

// Inspect an existing lease without creating a lock or touching user state.
// A crashed process drops its kernel lock even if its PID is later reused.
func workerActive(root, id string) (bool, error) {
	path, err := adapter.SafeWorkspacePath(root, stateDir+"/run-"+id+".lock")
	if err != nil {
		return false, err
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return false, errors.New("unsafe worker lease")
	}
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return false, errors.New("worker lease changed")
	}
	busy, err := oslock.TryLock(f)
	if err != nil || busy {
		return busy, err
	}
	return false, oslock.Unlock(f)
}
