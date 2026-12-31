package verifyci

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"sync"

	"github.com/insajin/autopus-adk/pkg/processprobe"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Go writes some setup errors to stderr instead of its event stream.
type testLog struct {
	sync.Mutex
	dest io.Writer
}

func (l *testLog) Write(p []byte) (int, error) {
	l.Lock()
	defer l.Unlock()
	return l.dest.Write(p)
}

func testPackages(ctx context.Context, root string, patterns []string, stderr io.Writer) ([]string, error) {
	cmd := exec.CommandContext(ctx, "go", append([]string{"test", "-json", "-count=1"}, patterns...)...)
	processprobe.KillProcessGroupOnCancel(cmd)
	cmd.Dir = root
	log := &testLog{dest: stderr}
	cmd.Stderr = log
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	pkgs, parseErr := passedPackages(out, log)
	// Always drain before Wait, including after a malformed event.
	if parseErr != nil {
		_, _ = io.Copy(io.Discard, out)
	}
	if err = cmd.Wait(); err != nil {
		return nil, fmt.Errorf("go test: %w", err)
	}
	return pkgs, parseErr
}

type packageRun struct {
	active                map[string]bool
	passed, skipped, done bool
}

// Only packages with actual completed tests can certify coverage. A Go
// package can report "pass" even when no test ran, or a subtest skipped.
func passedPackages(in io.Reader, log io.Writer) ([]string, error) {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	runs := map[string]*packageRun{}
	var failed bool
	for sc.Scan() {
		var e verifygate.GoTestEvent
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("invalid go test JSON: %w", err)
		}
		if e.Output != "" {
			if _, err := io.WriteString(log, e.Output); err != nil {
				return nil, err
			}
		}
		switch e.Action {
		case "build-output":
			continue
		case "build-fail":
			failed = true
			continue
		}
		run := runs[e.Package]
		if e.Package == "" {
			return nil, errors.New("missing package in go test JSON")
		}
		if e.Action == "start" && e.Test == "" && run == nil {
			runs[e.Package] = &packageRun{active: map[string]bool{}}
			continue
		}
		if run == nil || run.done {
			return nil, fmt.Errorf("unexpected go test event for %s", e.Package)
		}
		switch e.Action {
		case "output", "pause", "cont", "attr", "artifacts":
		case "run":
			if e.Test == "" || run.active[e.Test] {
				return nil, fmt.Errorf("invalid test start for %s", e.Package)
			}
			run.active[e.Test] = true
		case "pass", "fail", "skip":
			failed = failed || e.Action == "fail"
			run.skipped = run.skipped || e.Action == "skip"
			if e.Test == "" {
				run.done = true
				continue
			}
			if !run.active[e.Test] {
				return nil, fmt.Errorf("test did not start: %s.%s", e.Package, e.Test)
			}
			delete(run.active, e.Test)
			run.passed = run.passed || e.Action == "pass"
		default:
			return nil, fmt.Errorf("unexpected go test action %q", e.Action)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if failed {
		return nil, errors.New("go test reported a failure")
	}
	pkgs := []string{}
	for pkg, run := range runs {
		if !run.done || len(run.active) > 0 {
			return nil, fmt.Errorf("incomplete go test stream for %s", pkg)
		}
		if run.passed && !run.skipped {
			pkgs = append(pkgs, pkg)
		}
	}
	slices.Sort(pkgs)
	return pkgs, nil
}
