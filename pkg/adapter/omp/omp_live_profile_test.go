package omp

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// ompLiveProfileSettle bounds how long a live smoke's profile directory may
// keep changing after the test body returns.
const ompLiveProfileSettle = 15 * time.Second

// ompLiveProfileDir is t.TempDir for the profile a live omp run writes into.
// omp starts its daemon broker detached (outside the process group the RPC
// helpers reap), and it can still write there for a moment after the RPC
// session ends; t.TempDir's single RemoveAll then fails the passing smoke
// with "directory not empty" (seen on the v0.57.0 and v0.58.0 release PRs).
// The cleanup retries for the budget and fails the test only when removal
// still fails at the deadline. A writer that is quiet at the moment of a
// successful removal and recreates the directory later goes unnoticed, as it
// did with t.TempDir.
func ompLiveProfileDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "omp-live-profile-")
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := removeSettledDir(dir, ompLiveProfileSettle, 200*time.Millisecond); err != nil {
			t.Errorf("omp live profile %s still changing after %s: %v", dir, ompLiveProfileSettle, err)
		}
	})
	return dir
}

// removeSettledDir removes dir, retrying while removal fails, and returns
// the last error once budget runs out. It returns on the first success.
func removeSettledDir(dir string, budget, step time.Duration) error {
	// autopus:allow unsafe-write test cleanup of a directory this test created with os.MkdirTemp
	return retryUntil(func() error { return os.RemoveAll(dir) }, budget, step)
}

func retryUntil(remove func() error, budget, step time.Duration) error {
	deadline := time.Now().Add(budget)
	for {
		err := remove()
		if err == nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(step)
	}
}

// A removal that fails while a writer is still busy succeeds once it stops,
// and one that keeps failing is reported. The second case is the positive
// control: a helper that ignored errors would pass the first one too.
func TestRetryUntil_WaitsOutALateWriterAndReportsALeak(t *testing.T) {
	busy := errors.New("unlinkat: directory not empty")
	calls := 0
	require.NoError(t, retryUntil(func() error {
		calls++
		if calls < 4 {
			return busy
		}
		return nil
	}, time.Second, time.Millisecond))
	require.Equal(t, 4, calls)

	require.ErrorIs(t, retryUntil(func() error { return busy }, 20*time.Millisecond, time.Millisecond), busy)
}

func TestRemoveSettledDir_RemovesTheDirectory(t *testing.T) {
	dir, err := os.MkdirTemp("", "omp-live-profile-test-")
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "d"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "d", "f"), []byte("x"), 0o600))
	require.NoError(t, removeSettledDir(dir, time.Second, time.Millisecond))
	_, err = os.Stat(dir)
	require.True(t, errors.Is(err, os.ErrNotExist), "the directory is gone")
}
