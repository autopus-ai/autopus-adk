// Package workstate stores resumable, non-executable checkpoints and advisory
// path claims. Execution authority comes only from the current invocation.
package workstate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/filelock"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/secretscan"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

const (
	stateDir  = ".autopus/runtime/workstate"
	statePath = stateDir + "/state.json"
	schema    = "autopus.workstate/v1"
)

var identifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,95}$`)

type Task struct {
	ID         string        `json:"id"`
	Updated    time.Time     `json:"updated"`
	Revision   int           `json:"revision"`
	Status     string        `json:"status"`
	Owner      string        `json:"owner,omitempty"`
	Paths      []string      `json:"paths,omitempty"`
	After      []string      `json:"after,omitempty"`
	Requests   []string      `json:"requests,omitempty"`
	Done       []string      `json:"done,omitempty"`
	Next       []string      `json:"next,omitempty"`
	Pending    []string      `json:"pending,omitempty"`
	Evidence   []string      `json:"evidence,omitempty"`
	Background []string      `json:"background,omitempty"`
	Head       string        `json:"head"`
	Tree       string        `json:"tree"`
	Changed    []string      `json:"changed,omitempty"`
	Stale      bool          `json:"stale"`
	Retries    int           `json:"retries"`
	Duration   time.Duration `json:"duration_ns"`
	Tokens     *int64        `json:"tokens"`
	CostUSD    *float64      `json:"cost_usd"`
	Attempts   []Attempt     `json:"attempts,omitempty"`
	Result     string        `json:"result,omitempty"`
}

type ledger struct {
	Schema   string              `json:"schema"`
	Tasks    map[string]Task     `json:"tasks"`
	Rejected map[string]Conflict `json:"rejected"`
}

// Root restricts state to the current Git checkout. Never share it between
// worktrees even when their .git directories resolve to the same repository.
func Root(ctx context.Context, dir string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", errors.New("workstate requires a Git working tree")
	}
	root := strings.TrimSuffix(string(out), "\n")
	if !filepath.IsAbs(root) {
		return "", errors.New("invalid Git root")
	}
	return root, nil
}

func load(ctx context.Context, root string) (ledger, error) {
	l := ledger{schema, map[string]Task{}, map[string]Conflict{}}
	path, err := adapter.SafeWorkspacePath(root, statePath)
	if err != nil {
		return l, err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	if err := checkUntracked(ctx, root); err != nil {
		return l, err
	}
	if !info.Mode().IsRegular() || info.Size() > 16<<20 || info.Mode().Perm()&0077 != 0 {
		return l, errors.New("unsafe workstate file")
	}
	b, err := harnessfb.ReadFile(root, statePath)
	if err != nil {
		return l, err
	}
	var stored ledger
	if err := json.Unmarshal(b, &stored); err != nil || stored.Schema != schema || stored.Tasks == nil || stored.Rejected == nil {
		return l, errors.New("unowned or corrupt workstate")
	}
	for id, t := range stored.Tasks {
		if id != t.ID || !identifier.MatchString(id) {
			return l, errors.New("invalid workstate identity")
		}
		if t.Status == "running" {
			busy, err := workerActive(root, id)
			if err != nil {
				return l, err
			}
			if busy {
				continue
			}
			t.Status = "interrupted"
			stored.Tasks[id] = t
		}
	}
	return stored, nil
}

func update(ctx context.Context, root string, change func(*ledger) error) error {
	path, err := adapter.SafeWorkspacePath(root, stateDir+"/state.lock")
	if err != nil {
		return err
	}
	if err := checkUntracked(ctx, root); err != nil {
		return err
	}
	lock, err := filelock.Acquire(ctx, path, 5*time.Second)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Unlock() }()
	l, err := load(ctx, root)
	if err != nil {
		return err
	}
	if err := change(&l); err != nil {
		return err
	}
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if len(data) > 16<<20 {
		return errors.New("workstate size limit exceeded")
	}
	return harnessfb.WritePrivateFile(root, statePath, data)
}

func snapshot(ctx context.Context, root string, t *Task) error {
	r, files, ok := verifygate.ChangedFiles(ctx, root)
	actual, err := filepath.EvalSymlinks(root)
	if !ok || err != nil || actual != r {
		return errors.New("cannot inspect Git tree")
	}
	head, _ := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--verify", "HEAD").Output()
	t.Head = strings.TrimSpace(string(head))
	t.Changed = files
	t.Tree = verifygate.TreeHash(ctx, root, "session")
	if strings.HasPrefix(t.Tree, "unlisted-") {
		return errors.New("cannot fingerprint Git tree")
	}
	t.Stale = false
	t.Updated = time.Now().UTC()
	t.Revision++
	return nil
}

func Inspect(ctx context.Context, root string) ([]Task, error) {
	l, err := load(ctx, root)
	if err != nil {
		return nil, err
	}
	tasks := make([]Task, 0, len(l.Tasks))
	if len(l.Tasks) == 0 {
		return tasks, nil
	}
	tree := verifygate.TreeHash(ctx, root, "session")
	for _, t := range l.Tasks {
		t.Stale = t.Tree != tree
		if t.Status == "claimed" && !ready(l.Tasks, t) {
			t.Status = "blocked"
		}
		tasks = append(tasks, t)
	}
	slices.SortFunc(tasks, func(a, b Task) int { return strings.Compare(a.ID, b.ID) })
	return tasks, nil
}

func Get(ctx context.Context, root, id string) (Task, error) {
	tasks, err := Inspect(ctx, root)
	if err != nil {
		return Task{}, err
	}
	for _, t := range tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return Task{}, fmt.Errorf("no checkpoint for %q", id)
}

type Notes struct {
	Request                                   string
	Done, Next, Pending, Evidence, Background []string
}

func clean(s string) string {
	value, _ := secretscan.Redact(strings.TrimSpace(s))
	return value
}
func cleaned(lines []string) []string {
	var out []string
	for _, s := range lines {
		if v := clean(s); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func Checkpoint(ctx context.Context, root, id string, n Notes) (Task, error) {
	if !identifier.MatchString(id) {
		return Task{}, errors.New("invalid checkpoint id")
	}
	var t Task
	err := update(ctx, root, func(l *ledger) error {
		t = l.Tasks[id]
		if t.Owner != "" || t.Status == "running" {
			return errors.New("checkpoint is owned by an active run or work claim")
		}
		t.ID, t.Status = id, "paused"
		if r := clean(n.Request); r != "" {
			t.Requests = append(t.Requests, r)
		}
		t.Done = append(t.Done, cleaned(n.Done)...)
		if n.Next != nil {
			t.Next = cleaned(n.Next)
		}
		if n.Pending != nil {
			t.Pending = cleaned(n.Pending)
		}
		if n.Background != nil {
			t.Background = cleaned(n.Background)
		}
		if n.Evidence != nil {
			t.Evidence = cleaned(n.Evidence)
		}
		old := t.Tree
		if err := snapshot(ctx, root, &t); err != nil {
			return err
		}
		if old != t.Tree {
			t.Result = ""
			if n.Evidence == nil {
				t.Evidence = nil
			}
		}
		l.Tasks[id] = t
		return nil
	})
	return t, err
}

func Resume(ctx context.Context, root, id string) (Task, error) {
	t, err := Get(ctx, root, id)
	if err != nil {
		return t, err
	}
	if t.Stale {
		return t, errors.New("working tree changed; inspect edits before checkpointing again")
	}
	if len(t.Pending) > 0 || len(t.Background) > 0 {
		return t, errors.New("pending approvals or background work; resume blocked")
	}
	if t.Status == "running" || t.Status == "blocked" || t.Status == "released" || t.Status == "completed" {
		return t, fmt.Errorf("cannot resume %s task", t.Status)
	}
	return t, nil
}
