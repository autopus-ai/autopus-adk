//go:build unix

package changemutate

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// M8: SIGINT during a check kills the go test trees it started and
// removes its scratch directory.
func TestCheck_InterruptCleansUp(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	pidFile := filepath.Join(t.TempDir(), "pid")
	slow := strings.Replace(slowTest, "\ttime.Sleep(20 * time.Second)",
		"\t_ = os.WriteFile(`"+pidFile+"`, []byte(strconv.Itoa(os.Getpid())), 0o600)\n\ttime.Sleep(60 * time.Second)", 1)
	slow = strings.Replace(slow, "import (\n", "import (\n\t\"os\"\n\t\"strconv\"\n", 1)
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": slow})

	done := make(chan Report, 1)
	go func() { done <- checkWith(t, Options{Root: dir}) }()
	var testPID int
	for i := 0; i < 600 && testPID == 0; i++ {
		time.Sleep(100 * time.Millisecond)
		if data, err := os.ReadFile(pidFile); err == nil {
			testPID, _ = strconv.Atoi(string(data))
		}
	}
	if testPID == 0 {
		t.Fatal("the changed test never started")
	}
	scratch, _ := filepath.Glob(filepath.Join(tmp, "autopus-mutate-*"))
	if len(scratch) == 0 {
		t.Fatal("positive control: the scratch directory exists while the check runs")
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	var r Report
	select {
	case r = <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("the check did not stop on SIGINT")
	}
	if !r.Interrupted && r.Unavailable == "" {
		t.Errorf("not reported as interrupted:\n%s", r.Text())
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "autopus-mutate-*")); len(left) != 0 {
		t.Errorf("scratch left behind: %v", left)
	}
	time.Sleep(3 * time.Second) // the kill grace
	if syscall.Kill(testPID, 0) == nil {
		t.Errorf("test process %d still running", testPID)
		_ = syscall.Kill(testPID, syscall.SIGKILL)
	}
}
