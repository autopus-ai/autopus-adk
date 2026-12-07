package debt

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func kindItems(items []Item, kind Kind) []Item {
	var out []Item
	for _, it := range items {
		if it.Kind == kind {
			out = append(out, it)
		}
	}
	return out
}

func tableItemFor(items []Item, table string) bool {
	for _, it := range items {
		if it.Kind == KindTable && it.Text == "table "+table {
			return true
		}
	}
	return false
}

func TestParseConcepts_NotEntries(t *testing.T) {
	c, err := ParseConcepts([]byte(`roles:
  - name: approval-queue
    not:
      - table: ai_models
        reason: a model catalog, not a queue of decisions
      - path: jobs/
        reason: generated client
`))
	require.NoError(t, err, "a role may carry only exclusions")
	require.Len(t, c.Roles[0].Not, 2)
	assert.Equal(t, "table:ai_models", c.Roles[0].Not[0].Target())
	assert.Equal(t, 4, c.Roles[0].Not[0].Line)
	_, confirmed := c.Confirmed("approval-queue")
	assert.False(t, confirmed, "exclusions alone do not confirm an owner")
	for _, bad := range []string{
		"roles:\n  - name: approval-queue\n    not:\n      - table: ai_models\n",
		"roles:\n  - name: approval-queue\n    not:\n      - table: ai_models\n        reason: \"  \"\n",
		"roles:\n  - name: approval-queue\n    not:\n      - table: a\n        path: b\n        reason: both\n",
		"roles:\n  - name: approval-queue\n    not:\n      - reason: neither\n",
		"roles:\n  - name: approval-queue\n    not: ai_models\n",
	} {
		_, err := ParseConcepts([]byte(bad))
		assert.ErrorIs(t, err, ErrConcepts, bad)
	}
}

// The positive control is the same repository without the entry: both
// approval tables are reported. With it, the excluded table is no longer a
// capability item, keeps the table item it had, and the role has one member
// left.
func TestScan_NotEntryExcludesAMember(t *testing.T) {
	root := capRepo(t)
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	require.Len(t, byRole(items)[RoleApproval], 2)
	wasTable := tableItemFor(items, "expense_claims")

	write(t, root, ConceptsPath, `roles:
  - name: approval-queue
    not:
      - table: expense_claims
        reason: an expense ledger, not a queue of decisions
  - name: scheduler
    not:
      - path: reminders
        reason: a vendored example, not run
`)
	items, err = Scan(context.Background(), root, 0)
	require.NoError(t, err)
	got := byRole(items)
	assert.Empty(t, got[RoleApproval], "one approval table left is not debt")
	assert.Equal(t, []string{"db/migrations/001_init.sql", "jobs/cron.go"}, got[RoleScheduler])
	assert.Equal(t, wasTable, tableItemFor(items, "expense_claims"), "excluding a member does not change its table item")
	assert.Empty(t, kindItems(items, KindDeclaration))

	reports, _, err := Roles(context.Background(), root)
	require.NoError(t, err)
	for _, r := range reports {
		if r.Role == RoleApproval {
			require.Len(t, r.Excluded, 1)
			assert.True(t, r.Excluded[0].Matched)
			assert.Len(t, r.Impls, 1)
		}
	}
}

// An entry that matches nothing is reported where it is, so a stale
// exclusion cannot quietly hide the next member of that name.
func TestScan_StaleNotEntryIsReported(t *testing.T) {
	root := capRepo(t)
	write(t, root, ConceptsPath, `roles:
  - name: approval-queue
    not:
      - table: expense_claims
        reason: an expense ledger
      - table: gone_table
        reason: dropped long ago
`)
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	decl := kindItems(items, KindDeclaration)
	require.Len(t, decl, 1)
	assert.Equal(t, ConceptsPath, decl[0].File)
	assert.Equal(t, 6, decl[0].Line)
	assert.Contains(t, decl[0].Text, "table:gone_table")
}

// Review regressions.

// B1: an excluded member keeps its role-unit record, so the baseline still
// knows it and removing the entry later brings it back as known.
func TestScan_ExcludedMemberKeepsItsRoleUnit(t *testing.T) {
	root := capRepo(t)
	write(t, root, ConceptsPath, "roles:\n  - name: approval-queue\n    not:\n      - table: expense_claims\n        reason: a ledger\n")
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	found := false
	for _, it := range kindItems(items, KindRoleUnit) {
		if it.Key == roleUnitKey(RoleApproval, "table:expense_claims") {
			found = true
		}
	}
	assert.True(t, found)
}

// B2: a renamed table is excluded by its current name too, compared the way
// SQL names are read.
func TestScan_NotEntryMatchesARenamedTable(t *testing.T) {
	root := capRepo(t)
	write(t, root, "db/migrations/002_rename.sql", "ALTER TABLE expense_claims RENAME TO expense_ledger;\n")
	for _, name := range []string{"expense_ledger", "public.Expense_Ledger", "expense_claims"} {
		write(t, root, ConceptsPath, "roles:\n  - name: approval-queue\n    not:\n      - table: "+name+"\n        reason: a ledger\n")
		items, err := Scan(context.Background(), root, 0)
		require.NoError(t, err)
		assert.Empty(t, byRole(items)[RoleApproval], name)
		assert.Empty(t, kindItems(items, KindDeclaration), name)
	}
}

// B3, B4: a draft keeps one entry per role and never drops a person's
// exclusions, and a registry with exclusions counts as a person's.
func TestDraft_KeepsNotEntries(t *testing.T) {
	reg, err := ParseConcepts([]byte("roles:\n  - name: approval-queue\n    not:\n      - table: ai_models\n        reason: catalog\n" +
		"  - name: scheduler\n    draft: true\n    owner: jobs\n    not:\n      - path: vendor\n        reason: vendored\n"))
	require.NoError(t, err)
	reports := []RoleReport{{Role: RoleApproval, Impls: []RoleImpl{{Unit: "table:a"}, {Unit: "table:b"}}}}
	d := Draft(reports, reg)
	names := map[string]int{}
	for _, r := range d.Roles {
		names[r.Name]++
		assert.Len(t, r.Not, 1, r.Name)
	}
	assert.Equal(t, map[string]int{RoleApproval: 1, RoleScheduler: 1}, names)
	assert.True(t, personal(nil, Concepts{Roles: []Concept{{Name: "x", Draft: true, Not: []NotMember{{Table: "t", Reason: "r"}}}}}))
	assert.False(t, personal(nil, Concepts{Roles: []Concept{{Name: "x", Draft: true}}}), "the control: a bare draft is not a person's")
}

func TestParseConcepts_NullNotIsEmpty(t *testing.T) {
	for _, v := range []string{"", " null", " ~"} {
		c, err := ParseConcepts([]byte("roles:\n  - name: scheduler\n    owner: jobs\n    not:" + v + "\n"))
		require.NoError(t, err, v)
		assert.Empty(t, c.Roles[0].Not)
	}
}
