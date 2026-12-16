package workstate

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

type Conflict struct {
	ID       string `json:"id"`
	Owner    string `json:"owner"`
	Path     string `json:"path"`
	HeldBy   string `json:"held_by"`
	Holder   string `json:"holder"`
	HeldPath string `json:"held_path"`
}

func (c Conflict) Error() string {
	return fmt.Sprintf("conflict: %s (%s) %q overlaps %s (%s) %q", c.ID, c.Owner, c.Path, c.HeldBy, c.Holder, c.HeldPath)
}

func active(t Task) bool { return t.Owner != "" && t.Status != "released" && t.Status != "completed" }

func ready(tasks map[string]Task, t Task) bool {
	for _, dep := range t.After {
		if tasks[dep].Status != "completed" {
			return false
		}
	}
	return true
}

func overlap(a, b string) bool {
	a, b = strings.ToLower(a)+"/", strings.ToLower(b)+"/"
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}

func ownedPaths(root string, paths []string) ([]string, error) {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		p = filepath.ToSlash(p)
		if !filepath.IsLocal(p) || p == "." || strings.Contains(p, "\\") || filepath.ToSlash(filepath.Clean(p)) != p || strings.HasPrefix(p, ".git/") || p == ".git" || overlap(p, stateDir) {
			return nil, fmt.Errorf("unsafe work path %q", p)
		}
		if _, err := adapter.SafeWorkspacePath(root, p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func overlaps(tasks map[string]Task, probe Task) []Conflict {
	var result []Conflict
	for _, t := range tasks {
		if !active(t) || t.ID == probe.ID {
			continue
		}
		for _, p := range probe.Paths {
			for _, q := range t.Paths {
				if overlap(p, q) {
					result = append(result, Conflict{probe.ID, probe.Owner, p, t.ID, t.Owner, q})
				}
			}
		}
	}
	return result
}

// Conflicts includes rejected reservations until the holding claim is
// released. Rejected paths are never treated as owned.
func Conflicts(ctx context.Context, root string, paths []string) ([]Conflict, error) {
	l, err := load(ctx, root)
	if err != nil {
		return nil, err
	}
	clean, err := ownedPaths(root, paths)
	if err != nil {
		return nil, err
	}
	out := overlaps(l.Tasks, Task{ID: "", Owner: "probe", Paths: clean})
	if len(clean) == 0 {
		for _, conflict := range l.Rejected {
			if active(l.Tasks[conflict.HeldBy]) {
				out = append(out, conflict)
			}
		}
	}
	slices.SortFunc(out, func(a, b Conflict) int { return strings.Compare(a.Error(), b.Error()) })
	return out, nil
}

func Claim(ctx context.Context, root, id, owner string, paths, after []string, request string) (Task, error) {
	if !identifier.MatchString(id) || !identifier.MatchString(owner) || len(paths) == 0 {
		return Task{}, errors.New("claim requires an id, --owner and --path")
	}
	paths, err := ownedPaths(root, paths)
	if err != nil {
		return Task{}, err
	}
	t := Task{ID: id, Owner: owner, Paths: paths, After: after, Status: "claimed"}
	if r := clean(request); r != "" {
		t.Requests = []string{r}
	}
	var denied error
	err = update(ctx, root, func(l *ledger) error {
		if old, ok := l.Tasks[id]; ok && old.Status != "released" {
			return fmt.Errorf("checkpoint %s already exists", id)
		}
		for _, dep := range after {
			if dep == id || l.Tasks[dep].Owner == "" || l.Tasks[dep].Status == "released" {
				return fmt.Errorf("invalid dependency %s", dep)
			}
		}
		if hits := overlaps(l.Tasks, t); len(hits) > 0 {
			for _, hit := range hits {
				l.Rejected[id+":"+hit.HeldBy] = hit
			}
			denied = hits[0]
			return nil
		}
		if err := snapshot(ctx, root, &t); err != nil {
			return err
		}
		l.Tasks[id] = t
		if cyclic(l.Tasks, t) {
			return errors.New("cyclic dependency")
		}
		for k, c := range l.Rejected {
			if c.ID == id {
				delete(l.Rejected, k)
			}
		}
		return nil
	})
	if len(t.After) > 0 && err == nil && denied == nil {
		return Get(ctx, root, id)
	}
	return t, errors.Join(err, denied)
}

func Release(ctx context.Context, root, id, owner string, complete bool) (Task, error) {
	var t Task
	err := update(ctx, root, func(l *ledger) error {
		t = l.Tasks[id]
		if !active(t) || t.Owner != owner || t.Status == "running" {
			return errors.New("work claim is unavailable or owned by another agent")
		}
		t.Status = "released"
		if complete {
			if !ready(l.Tasks, t) || len(t.Pending) > 0 {
				return errors.New("task still blocked")
			}
			t.Status = "completed"
		}
		t.Updated = time.Now().UTC()
		l.Tasks[id] = t
		for k, c := range l.Rejected {
			if c.HeldBy == id {
				delete(l.Rejected, k)
			}
		}
		return nil
	})
	return t, err
}

// Re-claiming a released task can close a cycle. An unrelated blocked
// component must not prevent a new independent task from starting.
func cyclic(tasks map[string]Task, t Task) bool {
	pending := slices.Clone(t.After)
	seen := map[string]bool{}
	for len(pending) > 0 {
		dep := pending[0]
		pending = pending[1:]
		if dep == t.ID {
			return true
		}
		if !seen[dep] && active(tasks[dep]) {
			seen[dep] = true
			pending = append(pending, tasks[dep].After...)
		}
	}
	return false
}

// Graph returns topological batches. An omitted predecessor is not an
// authorization to run it implicitly.
func Graph(items []Task, ids []string) ([][]string, error) {
	todo := map[string]Task{}
	done := map[string]bool{}
	for _, t := range items {
		if t.Status == "completed" {
			done[t.ID] = true
		}
		if active(t) && (len(ids) == 0 || slices.Contains(ids, t.ID)) {
			todo[t.ID] = t
		}
	}
	for _, id := range ids {
		if _, ok := todo[id]; !ok {
			return nil, fmt.Errorf("inactive or absent task %q", id)
		}
	}
	var batches [][]string
	for len(todo) > 0 {
		var batch []string
		for id, t := range todo {
			if !slices.ContainsFunc(t.After, func(dep string) bool { return !done[dep] }) {
				batch = append(batch, id)
			}
		}
		if len(batch) == 0 {
			return batches, errors.New("blocked task: missing, incomplete or cyclic dependencies")
		}
		slices.Sort(batch)
		for _, id := range batch {
			done[id] = true
			delete(todo, id)
		}
		batches = append(batches, batch)
	}
	return batches, nil
}
