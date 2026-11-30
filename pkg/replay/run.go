package replay

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Run runs driver (a shell command) in dir with one JSON string input per
// line on stdin, and returns its output lines: one decision per input, in
// order. tree is "base" or "head", for the driver to see.
func Run(ctx context.Context, dir, driver, tree string, inputs []string) ([]string, error) {
	var in bytes.Buffer
	for _, s := range inputs {
		b, _ := json.Marshal(s)
		in.Write(b)
		in.WriteByte('\n')
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", driver)
	cmd.Dir = dir
	cmd.Stdin = &in
	cmd.Env = append(os.Environ(), "AUTOPUS_REPLAY_TREE="+tree)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		lines := strings.SplitN(strings.TrimSpace(errb.String()), "\n", 3)
		msg := strings.Join(lines[:min(2, len(lines))], " / ")
		return nil, fmt.Errorf("%w: %s", err, msg)
	}
	var lines []string
	sc := bufio.NewScanner(&out)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		lines = append(lines, sc.Text())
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

// ExtractTree writes the files of commit ref of the repository at root into
// a new temporary directory, with git archive: no worktree, ref or index
// of the repository changes. The caller removes the directory.
func ExtractTree(ctx context.Context, root, ref string) (string, error) {
	dir, err := os.MkdirTemp("", "autopus-replay-base-")
	if err != nil {
		return "", err
	}
	archive := exec.CommandContext(ctx, "git", "-C", root, "archive", "--format=tar", ref)
	untar := exec.CommandContext(ctx, "tar", "-x", "-C", dir)
	pipe, err := archive.StdoutPipe()
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	untar.Stdin = pipe
	var errb bytes.Buffer
	archive.Stderr = &errb
	if err := untar.Start(); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	aerr := archive.Run()
	uerr := untar.Wait()
	if err := errors.Join(aerr, uerr); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("extract %s: %w %s", ref, err, strings.TrimSpace(errb.String()))
	}
	return filepath.Clean(dir), nil
}
