package replay

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Run runs driver (a shell command) in dir with one JSON string input per
// line on stdin, and returns its output lines: one decision per input, in
// order. tree is "base" or "head", for the driver to see.
func Run(ctx context.Context, dir, driver, tree string, inputs []string) ([]string, error) {
	return runDriver(ctx, exec.CommandContext(ctx, "sh", "-c", driver), dir, tree, inputs, 0)
}

// RunExecutable runs one explicitly supplied executable with a fixed environment
// label across all revisions. No case or candidate text becomes shell input.
func RunExecutable(ctx context.Context, dir, executable string, inputs []string) ([]string, error) {
	return runDriver(ctx, exec.CommandContext(ctx, executable), dir, "comparison", inputs, 8<<20)
}

func runDriver(ctx context.Context, cmd *exec.Cmd, dir, tree string, inputs []string, limit int) ([]string, error) {
	var in bytes.Buffer
	enc := json.NewEncoder(&in) // one JSON string per line, & < > as they are
	enc.SetEscapeHTML(false)
	for _, s := range inputs {
		_ = enc.Encode(s)
	}

	ownGroup(cmd)
	cmd.WaitDelay = 2 * time.Second // a child that keeps the pipes open is not waited for
	cmd.Dir = dir
	cmd.Stdin = &in
	cmd.Env = append(os.Environ(), "AUTOPUS_REPLAY_TREE="+tree)
	var out tail
	out.max = limit
	errb := &tail{max: 4 << 10} // only the start is reported; a chatty driver is not kept in memory
	cmd.Stdout, cmd.Stderr = &out, errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, &TimeoutError{Tree: tree}
		}
		lines := strings.SplitN(strings.TrimSpace(errb.String()), "\n", 3)
		msg := strings.Join(lines[:min(2, len(lines))], " / ")
		return nil, fmt.Errorf("%w: %s", err, msg)
	}
	var lines []string
	if out.overflow {
		return nil, fmt.Errorf("driver output exceeded %d bytes", limit)
	}
	sc := bufio.NewScanner(&out.buf)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading the driver's decisions: %w (a decision line over 16 MB?)", err)
	}
	if len(lines) != len(inputs) {
		return nil, &CountError{Inputs: len(inputs), Lines: len(lines)}
	}
	return lines, nil
}

// CountError is a driver that printed another number of lines than it
// got inputs: its decisions cannot be matched to them.
type CountError struct{ Inputs, Lines int }

func (e *CountError) Error() string {
	return fmt.Sprintf("the driver printed %d lines for %d inputs: it must print one decision per input line", e.Lines, e.Inputs)
}

// tail keeps the first max bytes written to it.
type tail struct {
	buf      bytes.Buffer
	max      int
	overflow bool
}

func (t *tail) Write(p []byte) (int, error) {
	if t.max == 0 {
		return t.buf.Write(p)
	}
	if len(p) > t.max-t.buf.Len() {
		t.overflow = true
	}
	if room := t.max - t.buf.Len(); room > 0 {
		t.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (t *tail) String() string { return t.buf.String() }

// TimeoutError is a driver that did not finish in the time allowed.
type TimeoutError struct{ Tree string }

func (e *TimeoutError) Error() string {
	return "the driver was stopped (--timeout or a signal) in the " + e.Tree + " tree"
}

// ExtractTree writes the files of commit ref of the repository at root into
// a new temporary directory through a temporary index (read-tree, then
// checkout-index): no worktree, ref or index of the repository changes, and
// unlike git archive every tracked file is there (export-ignore included).
// The caller removes the directory.
func ExtractTree(ctx context.Context, root, ref string) (string, error) {
	dir, err := os.MkdirTemp("", "autopus-replay-base-")
	if err != nil {
		return "", err
	}
	index := filepath.Join(dir, ".autopus-replay-index")
	git := func(args ...string) error {
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+index)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s: %w %s", strings.Join(args[:min(2, len(args))], " "), err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	err = git("read-tree", ref)
	if err == nil {
		err = git("--work-tree="+dir, "checkout-index", "--all", "--force")
	}
	_ = os.Remove(index)
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("extract %s: %w", ref, err)
	}
	return filepath.Clean(dir), nil
}
