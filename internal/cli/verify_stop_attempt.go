package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// Keep the latest attempt separate from the reusable build. A killed process
// leaves the start record, but the OS releases its lock. A reader can tell a
// slow scan from a crash without relying on elapsed time or a recycled PID.
type stopAttempt struct {
	At         time.Time `json:"started"`
	Problem    string    `json:"problem,omitempty"`
	debtBudget time.Duration
	reusedGo   bool
}

func (a *stopAttempt) save(key string) error {
	body, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return saveStopState(key, "attempt", string(body))
}

func (a *stopAttempt) finish(key string) error {
	if a.Problem != "" {
		return a.save(key)
	}
	return privatedir.Remove(stopStateDir, stopStateName(key, "attempt"))
}

// readLastRun serves both human reports and review eligibility. The build
// cache alone must never confer a pass on an unfinished verification.
func readLastRun(root string) (lastRun, bool) {
	key := followupTreeKey(root)
	raw := readStopState(key, "attempt")
	if raw == "" {
		return readLastBuild(root)
	}
	lock, err := filelock.Acquire(context.Background(), stopStateFile(key, "attempt.lock"), 0)
	if err == nil {
		defer func() { _ = lock.Unlock() }()
		// The process could have finished between the first read and this lock.
		raw = readStopState(key, "attempt")
		if raw == "" {
			return readLastBuild(root)
		}
	}
	var a stopAttempt
	if json.Unmarshal([]byte(raw), &a) != nil || a.At.IsZero() {
		return lastRun{Kind: lastUnverified, Result: "Stop attempt record unreadable"}, true
	}
	switch {
	case errors.Is(err, filelock.ErrTimeout):
		a.Problem = "Verification in progress."
	case err != nil:
		a.Problem = "Cannot determine whether verification is still running."
	case a.Problem == "":
		a.Problem = "The last verification ended abnormally before recording a result."
	}
	return lastRun{Kind: lastUnverified, At: a.At, Result: a.Problem}, true
}

func beginStopAttempt(ctx context.Context, key string, a *stopAttempt) (*filelock.Lock, error) {
	if err := privatedir.Ensure(stopStateDir); err != nil {
		return nil, err
	}
	lock, err := filelock.Acquire(ctx, stopStateFile(key, "attempt.lock"), 0)
	if err != nil {
		return nil, err
	}
	if err := a.save(key); err != nil {
		_ = lock.Unlock()
		return nil, err
	}
	return lock, nil
}

func attemptWarning(err error) string {
	if errors.Is(err, filelock.ErrTimeout) {
		return "auto verify stop: verification already in progress for this repository; this request was not verified"
	}
	return fmt.Sprintf("auto verify stop: verification state unavailable: %v", err)
}
