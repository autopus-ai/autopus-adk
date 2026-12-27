package verifygate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// retryDeadline ends a real command with DeadlineExceeded as soon as its
// second HEAD attempt is running. WithCancel alone would test interruption,
// a different verdict that discards the evidence from the first attempt.
type retryDeadline struct {
	context.Context
	expired <-chan struct{}
}

func (d retryDeadline) Done() <-chan struct{} { return d.expired }
func (d retryDeadline) Err() error {
	select {
	case <-d.expired:
		return context.DeadlineExceeded
	default:
		return nil
	}
}

func expireOnRetry(t *testing.T, marker string) context.Context {
	t.Helper()
	expired := make(chan struct{})
	stop := t.Context().Done()
	go func() {
		defer close(expired)
		tick := time.NewTicker(50 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				if _, err := os.Stat(marker); err == nil {
					// Give go test -json time to forward the first result before
					// the deadline kills the compiler driver and the test binary.
					time.Sleep(500 * time.Millisecond)
					return
				}
			}
		}
	}()
	return retryDeadline{Context: context.Background(), expired: expired}
}

// Review F and F3 (#376): HEAD finishes one run and is cut off on its
// second. A pass or a different failure overrides an older "got 4" answer.
// A matching partial result still permits recall.
func TestRunCharged_ThisHEADRunOverridesRecall(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	const (
		kTest = "package basegate\n\nimport \"testing\"\n\nfunc TestK(t *testing.T) {\n\tif v := Val(); v != 3 {\n\t\tt.Fatalf(\"got %d\", v)\n\t}\n}\n"
		bad   = "package basegate\n\nfunc Val() int { return 4 }\n"
	)
	for name, value := range map[string]string{"HEAD passes it": "3", "HEAD fails it differently": "5", "HEAD repeats it": "4"} {
		t.Run(name, func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "retry")
			t.Setenv("VERIFYGATE_RETRY_MARKER", marker)
			head := `package basegate
import ("os"; "time")
var ran bool
func Val() int {
	if ran {
		if err:=os.Mkdir(os.Getenv("VERIFYGATE_RETRY_MARKER"),0700); err!=nil {panic(err)}
		time.Sleep(2*time.Minute)
	}
	ran=true
	return ` + value + `
}
`
			dir := useBaselineCache(t)
			saved := BaselineCacheSession
			BaselineCacheSession = "s2"
			t.Cleanup(func() { BaselineCacheSession = saved })
			root := redRepo(t, map[string]string{"go.mod": baseModule, "val.go": head, "k_test.go": kTest},
				map[string]string{"val.go": bad})
			line := []string{"k_test.go:7: got 4"}
			writeEntries(t, cacheFile(t, dir, root), map[string]baselineEntry{"basegate.TestK": {
				Runs: []testRun{{Failed: true, Lines: line}, {Failed: true, Lines: line}}, At: time.Now().Add(-time.Hour),
				Session: "old", Root: root}})
			_, changed, ok := ChangedFiles(context.Background(), root)
			require.True(t, ok)

			// Retain the long budget for cold builds. Only the retry triggers
			// the cutoff, regardless of the speed of the compiler or scheduler.
			res := RunCharged(expireOnRetry(t, marker), root, changed, Plan(root, changed), 80*time.Second)
			require.DirExists(t, marker, "HEAD did not reach its second attempt")
			if value == "4" {
				require.Nil(t, res.Failure, res.Note())
				require.Equal(t, []string{"basegate.TestK"}, res.Recalled)
				require.Contains(t, res.RecallWhy, "on HEAD")
				return
			}
			require.NotNil(t, res.Failure, "excused against this stop's HEAD run; note: %s", res.Note())
			assert.Empty(t, res.Recalled)
			assert.Contains(t, res.Unavailable, "on HEAD", "HEAD was not asked, so this did not test its run")
		})
	}
}
