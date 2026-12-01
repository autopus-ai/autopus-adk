//go:build unix

package hostile

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// M8: SIGINT during the scenario set kills the running command and
// removes the scratch directory.
func TestRun_InterruptCleansUp(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	pidFile := filepath.Join(t.TempDir(), "pid")
	dir := fixtureRepo(t)
	writeFiles(t, dir, map[string]string{"internal/cli/sleep.go": strings.Replace(fixtureSleep, "time.Minute", "2*time.Minute", 1)})
	done := make(chan Report, 1)
	go func() {
		done <- Run(context.Background(), Options{Root: dir, Budget: 4 * time.Minute, Timeout: 2 * time.Minute,
			Declared: []Declared{{Name: "sleep", Args: []string{pidFile}}}})
	}()
	var pid int
	for i := 0; i < 1200 && pid == 0; i++ {
		time.Sleep(100 * time.Millisecond)
		if data, err := os.ReadFile(pidFile); err == nil {
			pid, _ = strconv.Atoi(string(data))
		}
	}
	if pid == 0 {
		t.Fatal("the command never started")
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "autopus-hostile-*")); len(left) == 0 {
		t.Fatal("positive control: the scratch directory exists while it runs")
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	var r Report
	select {
	case r = <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("the scenario set did not stop on SIGINT")
	}
	if !r.Interrupted || r.Status == "same" {
		t.Errorf("not reported as interrupted: %s\n%s", r.Status, r.Text())
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "autopus-hostile-*")); len(left) != 0 {
		t.Errorf("scratch left behind: %v", left)
	}
	time.Sleep(3 * time.Second)
	if syscall.Kill(pid, 0) == nil {
		t.Errorf("command %d still running", pid)
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}
