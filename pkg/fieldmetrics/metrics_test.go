package fieldmetrics

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var t0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

// AC-10: no events is zeros and rates that are not available, not errors.
func TestSummarize_NoEvents(t *testing.T) {
	s := Summarize(Load(t.TempDir()), time.Time{}, 0, 0)
	assert.Zero(t, s.Context.Approved+s.Context.Rejected+s.DebtBlocks.Total)
	assert.Equal(t, "n/a", s.Context.ApprovalRate.String())
	assert.Equal(t, "n/a", s.DebtBlocks.FalseRate.String())
	data, err := json.Marshal(s)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"approval_rate":null`)
}

// AC-6, AC-7, AC-8, AC-9: events of two sessions add up; a block lifted by
// a declaration is a false positive; rates are of the decided suggestions.
func TestSummarize_AddsUpAcrossSessions(t *testing.T) {
	git := t.TempDir()
	require.NoError(t, Record(git, Event{At: t0, Kind: ContextApproved, Subject: "a"}, Event{At: t0, Kind: DebtBlock, Subject: "x"}))
	require.NoError(t, Record(git,
		Event{At: t0.Add(time.Hour), Kind: ContextRejected, Subject: "b"},
		Event{At: t0.Add(time.Hour), Kind: ContextApproved, Subject: "c"},
		Event{At: t0.Add(time.Hour), Kind: DebtBlockLifted, Subject: "x"},
		Event{At: t0.Add(time.Hour), Kind: DebtBlock, Subject: "y"},
		Event{At: t0.Add(time.Hour), Kind: DebtApproved, Subject: "queue"}))
	s := Summarize(Load(git), time.Time{}, 3, 1)
	assert.Equal(t, 2, s.Context.Approved)
	assert.Equal(t, 1, s.Context.Rejected)
	assert.Equal(t, 3, s.Context.Pending)
	assert.Equal(t, "66.7%", s.Context.ApprovalRate.String())
	assert.Equal(t, "33.3%", s.Context.RejectRate.String())
	assert.Equal(t, 2, s.DebtBlocks.Total)
	assert.Equal(t, 1, s.DebtBlocks.FalsePositives)
	assert.Equal(t, "50.0%", s.DebtBlocks.FalseRate.String())
	assert.Equal(t, 1, s.Debt.Approved)

	recent := Summarize(Load(git), t0.Add(30*time.Minute), 0, 0)
	assert.Equal(t, 1, recent.Context.Approved, "a period counts only its events")
}

// The capability-debt suggestions: a draft role confirmed is approved, one
// deleted is rejected, one still a draft waits.
func TestObserveConcepts(t *testing.T) {
	root, git := t.TempDir(), t.TempDir()
	reg := func(text string) {
		p := filepath.Join(root, ".autopus", "concepts.yaml")
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(text), 0o644))
	}
	reg("roles:\n  - name: approval-queue\n    owner: pkg/queue\n    draft: true\n  - name: scheduler\n    owner: pkg/cron\n    draft: true\n" +
		"  - name: mailer\n    owner: pkg/mail\n    draft: true\n")
	pending, err := ObserveConcepts(root, "wt", git, t0)
	require.NoError(t, err)
	assert.Equal(t, 3, pending)
	assert.Empty(t, Load(git), "a first look decides nothing")

	reg("roles:\n  - name: approval-queue\n    owner: pkg/queue\n  - name: mailer\n    owner: pkg/mail\n    draft: true\n")
	pending, err = ObserveConcepts(root, "wt", git, t0.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, 1, pending)
	s := Summarize(Load(git), time.Time{}, 0, pending)
	assert.Equal(t, 1, s.Debt.Approved, "approval-queue was confirmed")
	assert.Equal(t, 1, s.Debt.Rejected, "scheduler was deleted")

	reg("roles: [")
	_, err = ObserveConcepts(root, "wt", git, t0.Add(2*time.Hour))
	require.Error(t, err)
	assert.Len(t, Load(git), 2, "a registry that does not parse decides nothing")
}

// F2: two work trees with different registries, observed in turn, decide
// nothing; the same decision seen from both counts once; counting the
// pending suggestions records nothing.
func TestObserveConcepts_PerWorktree(t *testing.T) {
	git := t.TempDir()
	tree := func(text string) string {
		root := t.TempDir()
		p := filepath.Join(root, ".autopus", "concepts.yaml")
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(text), 0o644))
		return root
	}
	a := tree("roles:\n  - name: queue\n    owner: pkg/q\n    draft: true\n")
	b := tree("roles:\n  - name: cron\n    owner: pkg/c\n    draft: true\n")
	for i := 0; i < 3; i++ {
		_, err := ObserveConcepts(a, "a", git, t0)
		require.NoError(t, err)
		_, err = ObserveConcepts(b, "b", git, t0)
		require.NoError(t, err)
	}
	assert.Empty(t, Load(git), "alternating work trees decide nothing")
	assert.Equal(t, 1, PendingConcepts(a))
	assert.Empty(t, Load(git), "reading the pending count records nothing")

	confirmed := "roles:\n  - name: queue\n    owner: pkg/q\n"
	require.NoError(t, os.WriteFile(filepath.Join(a, ".autopus", "concepts.yaml"), []byte(confirmed), 0o644))
	_, err := ObserveConcepts(a, "a", git, t0)
	require.NoError(t, err)
	c := tree("roles:\n  - name: queue\n    owner: pkg/q\n    draft: true\n")
	_, _ = ObserveConcepts(c, "c", git, t0)
	require.NoError(t, os.WriteFile(filepath.Join(c, ".autopus", "concepts.yaml"), []byte(confirmed), 0o644))
	_, _ = ObserveConcepts(c, "c", git, t0)
	s := Summarize(Load(git), time.Time{}, 0, 0)
	assert.Equal(t, 1, s.Debt.Approved, "one role confirmed, seen from two work trees")
	assert.Zero(t, s.Debt.Rejected)
}

// F7: concurrent writers lose nothing, and trimming under them leaves only
// whole lines.
func TestRecord_Concurrent(t *testing.T) {
	git := t.TempDir()
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.NoError(t, Record(git, Event{At: t0, Kind: DebtBlock, Subject: "x"}))
		}()
	}
	wg.Wait()
	assert.Len(t, Load(git), 200)

	saved := maxLogBytes
	maxLogBytes = 2 << 10
	t.Cleanup(func() { maxLogBytes = saved })
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.NoError(t, Record(git, Event{At: t0, Kind: DebtBlockLifted, Subject: "y"}))
		}()
	}
	wg.Wait()
	data, err := os.ReadFile(filepath.Join(git, filepath.FromSlash(LogRel)))
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	assert.Len(t, Load(git), len(lines), "every line parses")
	assert.LessOrEqual(t, int64(len(data)), 2*maxLogBytes)
	assert.Equal(t, DebtBlockLifted, Load(git)[len(lines)-1].Kind, "the newest are kept")
}
