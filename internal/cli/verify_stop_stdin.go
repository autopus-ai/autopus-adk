package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/term"
)

// Hook writers send one JSON value and may keep the pipe open for the
// response. An interactive invocation instead verifies the current directory.
func stopStdin(ctx context.Context, stdin io.Reader, stderr io.Writer) (io.Reader, error) {
	empty := func() (io.Reader, error) {
		fmt.Fprintln(stderr, "auto verify stop: no hook payload on stdin, continuing without input")
		return bytes.NewReader(nil), nil
	}
	if f, ok := stdin.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		return empty()
	}

	// Inherited blocking pipes need not support SetReadDeadline. Bound the
	// wait in the command instead, without closing the caller's stdin.
	started := make(chan struct{})
	done := make(chan error, 1)
	var payload json.RawMessage
	go func(first chan struct{}) {
		r := bufio.NewReader(stdin)
		if _, err := r.Peek(1); err != nil {
			done <- err
			return
		}
		close(first)
		done <- json.NewDecoder(r).Decode(&payload)
	}(started)

	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			if started != nil {
				return empty()
			}
			return nil, fmt.Errorf("auto verify stop: incomplete hook payload on stdin")
		case <-started:
			started = nil
			timer.Reset(2 * time.Second)
		case err := <-done:
			if err != nil && !errors.Is(err, io.EOF) {
				return nil, fmt.Errorf("auto verify stop: read stdin: %w", err)
			}
			return bytes.NewReader(payload), nil
		}
	}
}
