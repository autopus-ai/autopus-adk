package projctx

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/procgroup"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// StepRun is one verification command as it was observed.
type StepRun struct {
	Name     string        `json:"name"`
	Command  string        `json:"command"`
	Elapsed  time.Duration `json:"elapsed"`
	ExitCode int           `json:"exit_code"`
	// Error says why the step did not pass: a failure, a timeout, a
	// missing tool. Empty when it passed.
	Error    string   `json:"error,omitempty"`
	TimedOut bool     `json:"timed_out,omitempty"`
	Skipped  bool     `json:"skipped,omitempty"`
	Packages []PkgRun `json:"packages,omitempty"`
	// Tail is the last lines a failed step printed.
	Tail []string `json:"tail,omitempty"`
}

// Failed reports a step that ran and did not pass.
func (s StepRun) Failed() bool { return !s.Skipped && s.Error != "" }

const tailKeep = 20

// waitAfterKill bounds the wait for a killed step's pipes.
const waitAfterKill = 5 * time.Second

// runStep runs one step in its own process group; ctx's deadline kills the
// whole group. Output is read as it arrives, so a step cut short still
// reports what it printed and, for go test, the packages it finished.
func runStep(ctx context.Context, step verifygate.Step, env []string, now func() time.Time) StepRun {
	run := StepRun{Name: step.Name, Command: displayCommand(step.Argv)}
	if _, err := exec.LookPath(step.Argv[0]); err != nil {
		run.Skipped, run.Error = true, step.Argv[0]+" is not installed"
		return run
	}
	cmd := exec.CommandContext(ctx, step.Argv[0], step.Argv[1:]...)
	cmd.Dir, cmd.Env = step.Dir, env
	group := procgroup.New(cmd, procgroup.Options{Grace: procgroup.DefaultGrace})
	cmd.WaitDelay = waitAfterKill
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	start := now()
	watch := newGoTestWatch(now)
	var tail []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if step.GoTestJSON {
				watch.line(line)
				line = eventOutput(line)
			}
			if line = strings.TrimRight(line, "\n"); line != "" {
				tail = append(tail, line)
				if len(tail) > tailKeep {
					tail = tail[1:]
				}
			}
		}
		_, _ = io.Copy(io.Discard, pr)
	}()
	err := group.Start()
	if err == nil {
		err = cmd.Wait()
	}
	_ = group.Close()
	_ = pw.Close()
	<-done
	run.Elapsed = now().Sub(start)
	if step.GoTestJSON {
		run.Packages = watch.results()
	}
	var exit *exec.ExitError
	switch {
	case err == nil, errors.Is(err, exec.ErrWaitDelay) && cmd.ProcessState != nil && cmd.ProcessState.Success():
		// A child holding the pipes after a clean exit is still a pass.
	case ctx.Err() != nil:
		run.TimedOut, run.Error, run.ExitCode = true, "stopped at the time limit", -1
	case errors.As(err, &exit):
		run.ExitCode = exit.ExitCode()
		run.Error = "exited " + itoa(run.ExitCode)
		for _, ok := range step.PassExit {
			if ok == run.ExitCode {
				run.Error = ""
			}
		}
	default:
		run.Error, run.ExitCode = err.Error(), -1
	}
	if run.Error != "" {
		run.Tail = tail
	}
	return run
}

// eventOutput is the text a go test -json event carries, or the line as
// it is when it is not an event.
func eventOutput(line string) string {
	var ev verifygate.GoTestEvent
	if strings.HasPrefix(line, "{") && json.Unmarshal([]byte(line), &ev) == nil {
		return ev.Output
	}
	return line
}

// displayCommand shortens a long package list for the screen.
func displayCommand(argv []string) string {
	const keep = 6
	if len(argv) <= keep+2 {
		return strings.Join(argv, " ")
	}
	return strings.Join(argv[:keep], " ") + " … (" + itoa(len(argv)-keep) + " more arguments)"
}
