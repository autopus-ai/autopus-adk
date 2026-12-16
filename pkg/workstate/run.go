package workstate

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

type RunOptions struct {
	Agents  []string
	Timeout time.Duration
	Runner  agentexec.AgentRunner
	Owner   string
}

func (o RunOptions) Validate() error {
	if len(o.Agents) == 0 || o.Timeout <= 0 {
		return errors.New("an explicit --agent and positive timeout are required")
	}
	seen := map[string]bool{}
	for _, agent := range o.Agents {
		agent = canonicalAgent(agent)
		if (agent != "codex" && agent != "claude" && agent != "agy") || seen[agent] {
			return fmt.Errorf("expected distinct read-only agents claude, codex or agy, got %q", agent)
		}
		seen[agent] = true
	}
	return nil
}

func verifyChanged(root string, t Task) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return verifygate.TreeHash(ctx, root, "session") != t.Tree
}

func begin(ctx context.Context, root, id string, opts RunOptions) (Task, *filelock.Lock, error) {
	var lock *filelock.Lock
	var item Task
	err := update(ctx, root, func(l *ledger) error {
		t, ok := l.Tasks[id]
		if !ok {
			return fmt.Errorf("no checkpoint for %q", id)
		}
		item = t
		if t.Status == "running" || t.Status == "completed" || t.Status == "released" || !ready(l.Tasks, t) {
			return fmt.Errorf("task %q is blocked or %s", id, t.Status)
		}
		if t.Owner != opts.Owner {
			return errors.New("owner mismatch; use work run with the matching --owner for claimed work")
		}
		if len(t.Pending) > 0 || len(t.Background) > 0 {
			return errors.New("pending approvals or background work; run blocked")
		}
		if len(t.Requests) == 0 {
			return errors.New("provide a request before running a checkpoint")
		}
		if _, err := ownedPaths(root, t.Paths); err != nil {
			return err
		}
		if verifyChanged(root, t) {
			return errors.New("working tree changed; inspect before starting")
		}
		var err error
		lock, err = runLock(ctx, root, id)
		if err != nil {
			return err
		}
		t.Status = "running"
		t.Revision++
		t.Updated = time.Now().UTC()
		t.Result = ""
		t.Attempts = nil
		t.Retries, t.Duration, t.CostUSD, t.Tokens = 0, 0, nil, nil
		l.Tasks[id] = t
		item = t
		return nil
	})
	if err != nil && lock != nil {
		_ = lock.Unlock()
	}
	return item, lock, err
}

// Write each outcome before dispatching a fallback. A dead worker leaves a
// running snapshot with an unlocked lease and is recovered as interrupted.
func persist(root string, t Task) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return update(ctx, root, func(l *ledger) error {
		old := l.Tasks[t.ID]
		if old.Status != "running" || old.Revision != t.Revision-1 {
			return errors.New("run checkpoint replaced")
		}
		l.Tasks[t.ID] = t
		return nil
	})
}

func Run(ctx context.Context, root, id string, opts RunOptions) (Task, error) {
	if err := opts.Validate(); err != nil {
		return Task{}, err
	}
	t, lock, err := begin(ctx, root, id, opts)
	if err != nil {
		return t, err
	}
	defer func() { _ = lock.Unlock() }()
	runID := uuid.NewString()
	for i, agent := range opts.Agents {
		if ctx.Err() != nil {
			return t, ctx.Err()
		}
		if i > 0 && verifyChanged(root, t) {
			return t, errors.New("working tree changed before fallback")
		}
		attempt, answer, retry, runErr := invoke(ctx, root, t, opts, canonicalAgent(agent), runID)
		t.record(attempt)
		t.Updated = time.Now().UTC()
		t.Revision++
		t.Result = answer
		again := retry && i+1 < len(opts.Agents)
		if runErr == nil {
			t.Status = "completed"
		} else if !again {
			t.Status = "failed"
		}
		if err := persist(root, t); err != nil {
			return t, errors.Join(runErr, err)
		}
		if !again {
			return t, runErr
		}
	}
	return t, errors.New("empty agent allowlist")
}

// A partial sum would misrepresent the cost of the entire run.
func (t *Task) record(a Attempt) {
	t.Retries = len(t.Attempts)
	t.Duration += a.Duration
	if t.Retries == 0 {
		t.CostUSD, t.Tokens = a.CostUSD, a.Tokens
	} else {
		t.CostUSD = sumKnown(t.CostUSD, a.CostUSD)
		t.Tokens = sumKnown(t.Tokens, a.Tokens)
	}
	t.Attempts = append(t.Attempts, a)
}

func sumKnown[T int64 | float64](a, b *T) *T {
	if a == nil || b == nil {
		return nil
	}
	total := *a + *b
	return &total
}
