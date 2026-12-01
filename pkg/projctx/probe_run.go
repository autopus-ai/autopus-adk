package projctx

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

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
	Error    string `json:"error,omitempty"`
	TimedOut bool   `json:"timed_out,omitempty"`
	// Interrupted marks a step a signal (Ctrl-C) or the caller stopped.
	Interrupted bool `json:"interrupted,omitempty"`
	// Skipped marks a step that could not run here (the machine's problem,
	// not the code's): a missing tool, missing dependencies, a command
	// inside it not found.
	Skipped bool `json:"skipped,omitempty"`
	// Prepared names CI's preparation (a Makefile target or a script) a
	// failure here is explained by: the step needs it, it did not fail.
	Prepared string   `json:"prepared,omitempty"`
	Packages []PkgRun `json:"packages,omitempty"`
	// Tail is the last lines a failed step printed.
	Tail []string `json:"tail,omitempty"`
}

// Failed reports a step that ran and did not pass.
func (s StepRun) Failed() bool { return !s.Skipped && s.Error != "" }

const tailKeep = 20

// stepEnv is what runStep needs beyond the step and its environment: the
// clock, whether a stop is an interrupt, and which packages declare tests.
type stepEnv struct {
	now      func() time.Time
	hard     func() bool
	declares func(string) bool
}

// runStep runs one step through verifygate's process-group runner. Output
// is read as it arrives, so a step cut short still reports what it printed
// and, for go test, the packages it finished.
func runStep(ctx context.Context, step verifygate.Step, env []string, se *stepEnv) StepRun {
	if se == nil {
		se = &stepEnv{}
	}
	if se.now == nil {
		se.now = time.Now
	}
	run := StepRun{Name: step.Name, Command: displayCommand(step.Argv)}
	if skip, ok := verifygate.Precheck(step); ok {
		run.Skipped, run.Error = true, skip.Reason
		return run
	}
	pr, pw := io.Pipe()
	watch := newGoTestWatch(se.now, se.declares)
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
				tail = append(tail[max(0, len(tail)-tailKeep+1):], line)
			}
		}
		_, _ = io.Copy(io.Discard, pr)
	}()
	start := se.now()
	proc, err := verifygate.StartStep(ctx, step, env, pw, se.hard)
	if err == nil {
		err = proc.Wait()
	}
	_ = pw.Close()
	<-done
	run.Elapsed = se.now().Sub(start)
	if step.GoTestJSON {
		run.Packages = watch.results()
	}
	switch {
	case err == nil, proc != nil && proc.ExitedClean(err):
	case errors.Is(ctx.Err(), context.Canceled):
		run.Interrupted, run.Error, run.ExitCode = true, "interrupted", -1
	case ctx.Err() != nil:
		run.TimedOut, run.Error, run.ExitCode = true, "stopped at the time limit", -1
	case proc == nil:
		run.Skipped, run.Error, run.ExitCode = true, "could not start: "+err.Error(), -1
	default:
		run.ExitCode = proc.ExitCode()
		run.Error = "exited " + itoa(run.ExitCode)
		switch {
		case step.Unavailable(run.ExitCode):
			run.Skipped, run.Error = true, "a command it runs was not found (exit "+itoa(run.ExitCode)+")"
		case slices.Contains(step.PassExit, run.ExitCode):
			run.Error = ""
		}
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
	const keep = 10
	if len(argv) <= keep+2 {
		return strings.Join(argv, " ")
	}
	return strings.Join(argv[:keep], " ") + " … (" + itoa(len(argv)-keep) + " more arguments)"
}
