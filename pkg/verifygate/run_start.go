package verifygate

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os/exec"
	"time"

	"github.com/insajin/autopus-adk/pkg/procgroup"
)

// Precheck reports a step that cannot run here, as the gate would skip it:
// its command is not installed, or a path it requires (installed
// dependencies) is absent. Neither is a verdict on the code.
func Precheck(step Step) (Skip, bool) {
	if _, err := exec.LookPath(step.Argv[0]); err != nil {
		return lookPathSkip(step, err), true
	}
	if missing := firstMissing(step.Requires); missing != "" {
		return Skip{Name: step.Name, Reason: missing + " does not exist (dependencies are not installed)"}, true
	}
	return Skip{}, false
}

// Proc is a step's running process group.
type Proc struct {
	cmd   *exec.Cmd
	group *procgroup.Group
}

// StartStep starts step's command in a process group of its own, output to
// w, env as the environment (nil keeps this process's). The end of ctx
// stops the whole tree, since `go test` leaves its test binaries (and the
// servers they start) running when only `go` is killed; with no grace when
// hard reports an interrupt (Ctrl-C wants it gone now).
func StartStep(ctx context.Context, step Step, env []string, w io.Writer, hard func() bool) (*Proc, error) {
	cmd := exec.CommandContext(ctx, step.Argv[0], step.Argv[1:]...)
	cmd.Dir, cmd.Env = step.Dir, env
	group := procgroup.New(cmd, procgroup.Options{Grace: procgroup.DefaultGrace})
	cmd.Cancel = func() error {
		if hard != nil && hard() {
			return group.KillNow()
		}
		return group.Kill()
	}
	// A child that outlives the kill must not hold the caller on the pipes.
	cmd.WaitDelay = waitDelay
	cmd.Stdout, cmd.Stderr = w, w
	if err := group.Start(); err != nil {
		return nil, err
	}
	return &Proc{cmd: cmd, group: group}, nil
}

// Wait waits for the step and releases its process group.
func (p *Proc) Wait() error {
	err := p.cmd.Wait()
	_ = p.group.Close()
	return err
}

// ExitedClean reports a step that exited 0 although Wait returned err: a
// child kept the pipes open after a clean exit.
func (p *Proc) ExitedClean(err error) bool {
	return errors.Is(err, exec.ErrWaitDelay) && p.cmd.ProcessState != nil && p.cmd.ProcessState.Success()
}

// ExitCode is the step's exit status, -1 when it did not exit normally.
func (p *Proc) ExitCode() int {
	if p.cmd.ProcessState == nil {
		return -1
	}
	return p.cmd.ProcessState.ExitCode()
}

// Unavailable reports an exit status for which the step has no verdict.
func (s Step) Unavailable(code int) bool {
	for _, c := range s.UnavailableExit {
		if c == code {
			return true
		}
	}
	return false
}

// UnavailableReason keeps the probe and Stop hook consistent about a
// missing tool (127) versus an incomplete QA run (2).
func (s Step) UnavailableReason(code int) string {
	if code == 2 {
		return "QA unverified (exit 2)"
	}
	return fmt.Sprintf("a command it runs was not found (exit %d)", code)
}

// lookPathSkip is the skip of a step whose command LookPath refused. Only a
// command that is not there is "not installed"; one that is there but cannot
// be run (not executable) is a start error, named with its cause.
func lookPathSkip(step Step, err error) Skip {
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return Skip{Name: step.Name, Reason: step.Argv[0] + " is not installed"}
	}
	return Skip{Name: step.Name, Reason: startReason(step, err)}
}

// startSkip is the skip of a step whose process did not start (exec format
// error, permission denied, a missing working directory). Nothing ran, so it
// is an environment problem: not a failure charged to the change, not a
// timeout, and never a HEAD answer. A start refused because the step's
// window had already ended is the budget's, not the command's.
func startSkip(step Step, err error, budget time.Duration) Skip {
	if errors.Is(err, context.DeadlineExceeded) {
		return Skip{Name: step.Name, Reason: noTimeLeft + budget.String() + " budget to run it"}
	}
	return Skip{Name: step.Name, Reason: startReason(step, err)}
}

func startReason(step Step, err error) string {
	return "could not start " + step.Argv[0] + ": " + err.Error()
}
