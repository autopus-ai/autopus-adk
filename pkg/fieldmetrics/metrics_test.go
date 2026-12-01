package fieldmetrics

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var t0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

// AC-10: no events is zeros and rates that are not available, not errors.
func TestSummarize_NoEvents(t *testing.T) {
	s := Summarize(Load(t.TempDir()), time.Time{}, 0, 0)
	assert.Zero(t, s.Context.Approved+s.Context.Rejected+s.DebtBlocks.Total+s.Retired)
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
		Event{At: t0.Add(time.Hour), Kind: ContextRetired, Subject: "c", Detail: "enforce"},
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
	assert.Equal(t, 1, s.Retired)
	assert.Equal(t, 1, s.RetiredByRung["enforce"])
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
	pending, err := ObserveConcepts(root, git, t0)
	require.NoError(t, err)
	assert.Equal(t, 3, pending)
	assert.Empty(t, Load(git), "a first look decides nothing")

	reg("roles:\n  - name: approval-queue\n    owner: pkg/queue\n  - name: mailer\n    owner: pkg/mail\n    draft: true\n")
	pending, err = ObserveConcepts(root, git, t0.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, 1, pending)
	s := Summarize(Load(git), time.Time{}, 0, pending)
	assert.Equal(t, 1, s.Debt.Approved, "approval-queue was confirmed")
	assert.Equal(t, 1, s.Debt.Rejected, "scheduler was deleted")

	reg("roles: [")
	_, err = ObserveConcepts(root, git, t0.Add(2*time.Hour))
	require.Error(t, err)
	assert.Len(t, Load(git), 2, "a registry that does not parse decides nothing")
}
