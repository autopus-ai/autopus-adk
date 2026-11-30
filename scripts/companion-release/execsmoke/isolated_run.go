package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// runIsolatedCommand runs a command whose process group is already configured,
// bounding its output and inherited pipes and killing the whole group on
// timeout and afterwards. err reports a timeout, cleanup failure, inherited
// pipe or output overflow; runErr is the command's own exit error.
func runIsolatedCommand(
	ctx context.Context, command *exec.Cmd, timeout, pipeWait time.Duration, groupLabel string,
) (stdout, stderr *limitedBuffer, runErr, err error) {
	stdout = &limitedBuffer{limit: maximumOutput}
	stderr = &limitedBuffer{limit: maximumOutput}
	command.Stdout, command.Stderr, command.WaitDelay = stdout, stderr, pipeWait
	command.Cancel = func() error {
		if command.Process == nil {
			return os.ErrProcessDone
		}
		return killProcessGroup(command.Process.Pid)
	}
	runErr = command.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, nil, nil, fmt.Errorf("%w after %s", errExecutionTimeout, timeout)
	}
	if command.Process != nil {
		if cleanupErr := killProcessGroup(command.Process.Pid); cleanupErr != nil {
			return nil, nil, nil, fmt.Errorf("clean %s process group: %w", groupLabel, cleanupErr)
		}
	}
	if errors.Is(runErr, exec.ErrWaitDelay) {
		return nil, nil, nil, fmt.Errorf("%w after %s", errInheritedPipe, pipeWait)
	}
	if stdout.exceeded || stderr.exceeded {
		return nil, nil, nil, errOutputLimit
	}
	return stdout, stderr, runErr, nil
}
