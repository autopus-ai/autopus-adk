//go:build !unix

package processprobe

import "os/exec"

// KillProcessGroupOnCancel keeps exec's default cancel, which kills the direct
// child, where POSIX process groups are unavailable (Windows). WaitDelay still
// bounds how long Wait waits for inherited pipes.
func KillProcessGroupOnCancel(*exec.Cmd) {}
