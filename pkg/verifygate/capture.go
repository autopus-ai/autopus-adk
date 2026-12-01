package verifygate

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"
)

// Captured is the outcome of one bounded command.
type Captured struct {
	Exit     int
	Output   []byte
	TimedOut bool
}

// RunCaptured runs step to completion within timeout, its whole process
// tree stopped when the timeout or ctx ends, and returns its exit status and
// combined output. err is set only when the command could not start or ctx
// was cancelled; a non-zero exit is a result, not an error.
func RunCaptured(ctx context.Context, step Step, env []string, timeout time.Duration) (Captured, error) {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var out bytes.Buffer
	proc, err := StartStep(cctx, step, env, &out, nil)
	if err != nil {
		return Captured{}, err
	}
	err = proc.Wait()
	res := Captured{Output: out.Bytes()}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	if errors.Is(cctx.Err(), context.DeadlineExceeded) {
		res.TimedOut, res.Exit = true, -1
		return res, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.Exit = exitErr.ExitCode()
		return res, nil
	}
	return res, err
}

// ChangedGoTests returns the top-level Test functions declared in the
// changed _test.go files among changed, and the ./dir patterns of the
// packages that hold them.
func ChangedGoTests(root string, changed []string) (names, pkgs []string) {
	return changedGoTests(root, changed)
}
