//go:build unix

package processprobe

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// KillProcessGroupOnCancel starts cmd in its own process group and makes its
// context cancellation SIGKILL the whole group, so a timeout kills the child
// together with every helper it spawned. Killing only the direct child would
// leave grandchildren running with the caller's pipes open.
func KillProcessGroupOnCancel(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}
