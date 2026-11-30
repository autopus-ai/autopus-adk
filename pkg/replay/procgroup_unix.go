//go:build unix

package replay

import (
	"os/exec"
	"syscall"
)

// ownGroup runs cmd in its own process group and kills the whole group on
// cancel: `go run` leaves the driver binary as a child that would keep the
// output pipe open, and the wait, after sh is killed.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
