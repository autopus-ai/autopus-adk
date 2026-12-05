package absent

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/procgroup"
)

// outputLimit bounds what is kept of each stream; a detector that prints a
// whole file still decides by what it printed, only the report is cut.
const outputLimit = 64 << 10

// waitDelay bounds the wait for pipes a killed detector's descendants hold.
const waitDelay = 2 * time.Second

// Quote makes s one shell word for Shell.
func Quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Script is the shell text run for input.
func Script(detector, input string) string {
	return shellPrelude + strings.ReplaceAll(detector, Placeholder, Quote(input))
}

// runDetector runs the detector on one input and reads it by o.Rule.
func runDetector(parent context.Context, o Options, role, input string) DetectorRun {
	run := DetectorRun{Role: role, Input: input, ExitCode: -1}
	ctx, cancel := context.WithTimeout(parent, o.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, Shell, "-c", Script(o.Detector, input))
	cmd.Dir = o.Dir
	cmd.Env = os.Environ()
	// No stdin: a detector that reads it by mistake ends instead of waiting.
	cmd.Stdin = nil
	var stdout, stderr capped
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = waitDelay
	group := procgroup.New(cmd, procgroup.Options{Grace: 0})
	if err := group.Start(); err != nil {
		run.Error = fmt.Sprintf("cannot start %s: %v", Shell, err)
		return run
	}
	err := cmd.Wait()
	_ = group.Close()
	run.Stdout, run.Stderr = stdout.String(), stderr.String()
	if ctx.Err() == context.DeadlineExceeded {
		run.TimedOut = true
		run.Error = fmt.Sprintf("timed out after %s", o.Timeout)
		return run
	}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		run.ExitCode = 0
	case errors.As(err, &exitErr):
		run.ExitCode = exitErr.ExitCode()
	default:
		run.Error = fmt.Sprintf("detector did not run: %v", err)
		return run
	}
	run.Hit, run.Error = classify(o, run)
	return run
}

// classify reads a finished run. Only exit 0 and exit 1 are answers (1 is
// grep's "no match"); any other status, a signal, or stderr output without
// AllowStderr is an error, never a miss.
func classify(o Options, run DetectorRun) (bool, string) {
	if run.ExitCode != 0 && run.ExitCode != 1 {
		return false, fmt.Sprintf("exit status %d (only 0 and 1 are answers)%s", run.ExitCode, stderrNote(run.Stderr))
	}
	if !o.AllowStderr && strings.TrimSpace(run.Stderr) != "" {
		return false, "wrote to stderr (pass --allow-stderr if that is expected)" + stderrNote(run.Stderr)
	}
	out := strings.TrimSpace(run.Stdout)
	switch o.Rule {
	case RuleExit:
		return run.ExitCode == 0, ""
	case RuleCount:
		n, err := strconv.ParseUint(out, 10, 64)
		if err != nil {
			return false, fmt.Sprintf("count rule needs one non-negative integer on stdout, got %q", clip(out, 80))
		}
		return n > 0, ""
	}
	return out != "", ""
}

func stderrNote(s string) string {
	if s = strings.Join(strings.Fields(s), " "); s != "" {
		return ": " + clip(s, 200)
	}
	return ""
}

// clip shortens s to n bytes for a message.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "") + "…"
}

// capped keeps the first outputLimit bytes written and drops the rest.
type capped struct{ buf bytes.Buffer }

func (c *capped) Write(p []byte) (int, error) {
	if room := outputLimit - c.buf.Len(); room > 0 {
		c.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (c *capped) String() string { return c.buf.String() }
