package debt

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const capSchema = `CREATE TABLE leave_requests (
  id uuid PRIMARY KEY,
  status text NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
  decided_by uuid,
  decided_at timestamptz
);
CREATE TABLE expense_claims (
  id uuid PRIMARY KEY,
  state text DEFAULT 'pending' CHECK (state IN ('pending', 'approved', 'denied')),
  approver_id uuid
);
CREATE TABLE digest_plans (
  id uuid PRIMARY KEY,
  cron_expression text NOT NULL,
  next_run_at timestamptz
);
CREATE TABLE notes (id uuid, title text, body text, author_id uuid, pinned boolean);
CREATE TABLE team_notes (id uuid, title text, body text, author_id uuid, pinned boolean, team text);
CREATE TABLE widgets (id uuid, label text);
`

// capRepo is a project with each built-in role built in two or more places
// under different names and shapes.
func capRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "db/migrations/001_init.sql", capSchema)
	write(t, root, "jobs/cron.go", "package jobs\n\nimport \"github.com/robfig/cron/v3\"\n\nfunc Start() { c := cron.New(); c.Start() }\n")
	write(t, root, "reminders/loop.go", "package reminders\n\nimport (\n\t\"github.com/go-co-op/gocron\"\n)\n\nfunc Run() { gocron.NewScheduler(nil) }\n")
	write(t, root, "mail/send.go", "package mail\n\nimport \"net/smtp\"\n\ntype Mailer struct{}\n\nfunc (Mailer) Send() error { return smtp.SendMail(\"\", nil, \"\", nil, nil) }\n")
	write(t, root, "chat/hook.go", "package chat\n\nimport \"net/http\"\n\ntype Poster struct{ WebhookURL string }\n\n"+
		"func (p Poster) Post() { req, _ := http.NewRequest(http.MethodPost, p.WebhookURL, nil); _ = req }\n")
	return root
}

func byRole(items []Item) map[string][]string {
	out := map[string][]string{}
	for _, it := range items {
		if it.Kind == KindCapability {
			out[it.Members[0]] = append(out[it.Members[0]], it.File)
		}
	}
	for _, v := range out {
		sort.Strings(v)
	}
	return out
}

// AC-1, AC-2: implementations of one role with different names and shapes
// are one group, each with its place.
func TestCapability_GroupsEachRole(t *testing.T) {
	root := capRepo(t)
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	got := byRole(items)
	assert.Equal(t, []string{"db/migrations/001_init.sql", "jobs/cron.go", "reminders/loop.go"}, got[RoleScheduler])
	assert.Len(t, got[RoleApproval], 2)
	assert.Equal(t, []string{"chat/hook.go", "mail/send.go"}, got[RoleNotification])
	assert.Len(t, got[RoleSimilarTable+"/note"], 2)
	for _, it := range items {
		if it.Kind == KindCapability {
			assert.NotEmpty(t, it.Also, "names the other implementations")
		}
	}
}

// AC-3: a role built once is not debt.
func TestCapability_OneImplementationIsNotDebt(t *testing.T) {
	root := capRepo(t)
	require.NoError(t, os.Remove(filepath.Join(root, "chat/hook.go")))
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	assert.Empty(t, byRole(items)[RoleNotification])
}

// AC-6, AC-7: a role has exactly one owner.
func TestConcepts_ExactlyOneOwner(t *testing.T) {
	c, err := ParseConcepts([]byte("roles:\n  - name: scheduler\n    owner: jobs\n"))
	require.NoError(t, err)
	got, ok := c.Confirmed("scheduler")
	require.True(t, ok)
	assert.Equal(t, "jobs", got.Owner)
	for _, bad := range []string{
		"roles:\n  - name: scheduler\n    owner: [jobs, reminders]\n",
		"roles:\n  - name: scheduler\n    owner: jobs\n  - name: scheduler\n    owner: reminders\n",
		"roles:\n  - name: scheduler\n",
	} {
		_, err := ParseConcepts([]byte(bad))
		require.ErrorIs(t, err, ErrConcepts, bad)
		assert.Contains(t, err.Error(), `"scheduler"`)
	}
	_, err = ParseConcepts([]byte("roles:\n  - name: scheduler\n    draft: true\n"))
	assert.NoError(t, err, "a draft may wait for its owner")

	// C4: a broken registry blocks as an item and switches no other check off.
	root := capRepo(t)
	write(t, root, ConceptsPath, "roles:\n  - name: scheduler\n    owner: [jobs, reminders]\n")
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	var regItem *Item
	for i := range items {
		if items[i].Kind == KindDeclaration && items[i].File == ConceptsPath {
			regItem = &items[i]
		}
	}
	require.NotNil(t, regItem)
	assert.Contains(t, regItem.Text, `"scheduler"`)
	assert.NotEmpty(t, byRole(items)[RoleScheduler], "the other measures still run")
	block, _ := Blocking([]Item{*regItem})
	assert.Len(t, block, 1)
	_, _, err = Roles(context.Background(), root)
	assert.ErrorIs(t, err, ErrConcepts)
}

// AC-10, AC-11: the owner's own code is not debt, and a declared
// implementation is accounted for; a role declared new is listed but kept
// out of the session rule until a person confirms it.
func TestCapability_OwnerAndDeclarations(t *testing.T) {
	root := capRepo(t)
	write(t, root, ConceptsPath, "roles:\n  - name: scheduler\n    owner: jobs\n")
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	assert.Equal(t, []string{"db/migrations/001_init.sql", "reminders/loop.go"}, byRole(items)[RoleScheduler])

	write(t, root, "reminders/loop.go", "package reminders\n\n// autopus:capability scheduler extends=jobs\nimport \"github.com/go-co-op/gocron\"\n\nfunc Run() { gocron.NewScheduler(nil) }\n")
	write(t, root, "db/migrations/001_init.sql", strings.Replace(capSchema, "CREATE TABLE digest_plans", "-- autopus:capability scheduler replaces=reminders\nCREATE TABLE digest_plans", 1))
	items, err = Scan(context.Background(), root, 0)
	require.NoError(t, err)
	assert.Empty(t, byRole(items)[RoleScheduler])
	assert.Empty(t, kinds(items)[KindDeclaration])

	root = capRepo(t)
	write(t, root, "db/migrations/001_init.sql", strings.Replace(capSchema, "CREATE TABLE digest_plans", "-- autopus:capability digests new\nCREATE TABLE digest_plans", 1))
	reports, _, err := Roles(context.Background(), root)
	require.NoError(t, err)
	var digests *RoleReport
	for i := range reports {
		if reports[i].Role == "digests" {
			digests = &reports[i]
		}
	}
	require.NotNil(t, digests, "the declared role is listed")
	assert.Equal(t, "db/migrations/001_init.sql", digests.Owner)
	assert.True(t, digests.Declared)
	assert.Empty(t, RuleText(reports), "a declared role is not an owner until confirmed")
}

// AC-12, AC-14, AC-15: known duplicates are the baseline; one more queue
// is new, and so is its table until declared; removing one shrinks the
// baseline so adding one again is new.
func TestCapability_RatchetAndNewTables(t *testing.T) {
	root := capRepo(t)
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	_, _, err = WriteBaseline(root, items, false)
	require.NoError(t, err)
	base, err := LoadBaseline(root)
	require.NoError(t, err)
	assert.Empty(t, New(items, base), "an unchanged tree adds nothing")

	queue := "CREATE TABLE refund_requests (\n  id uuid,\n  status text CHECK (status IN ('pending','approved','rejected')),\n  reviewed_by uuid\n);\n"
	write(t, root, "db/migrations/002_refunds.sql", queue)
	items, err = Scan(context.Background(), root, 0)
	require.NoError(t, err)
	fresh := New(items, base)
	require.Len(t, fresh, 2, "%v", fresh)
	assert.Equal(t, KindCapability, fresh[0].Kind)
	assert.Equal(t, KindTable, fresh[1].Kind)
	assert.Contains(t, fresh[0].String(), "db/migrations/002_refunds.sql:1 capability approval-queue: table:refund_requests")
	block, _ := Blocking(fresh)
	assert.Len(t, block, 2)

	write(t, root, "db/migrations/002_refunds.sql", "-- autopus:capability approval-queue replaces=expense_claims\n"+queue)
	items, err = Scan(context.Background(), root, 0)
	require.NoError(t, err)
	assert.Empty(t, New(items, base), "a declared queue and table pass")

	// Folding one queue into another shrinks the baseline; a new one is new again.
	require.NoError(t, os.Remove(filepath.Join(root, "db/migrations/002_refunds.sql")))
	write(t, root, "db/migrations/001_init.sql", strings.Replace(capSchema, "  approver_id uuid\n", "  owner_id uuid\n", 1))
	items, err = Scan(context.Background(), root, 0)
	require.NoError(t, err)
	_, removed, err := WriteBaseline(root, items, false)
	require.NoError(t, err)
	assert.Positive(t, removed)
	base, _ = LoadBaseline(root)
	write(t, root, "db/migrations/002_refunds.sql", strings.Replace(queue, "refund_requests", "expense_claims_v2", 1))
	items, err = Scan(context.Background(), root, 0)
	require.NoError(t, err)
	assert.NotEmpty(t, byRole(New(items, base))[RoleApproval])

	// An unrelated new table only needs to say what it is.
	write(t, root, "db/migrations/002_refunds.sql", "CREATE TABLE gadgets (id uuid);\n")
	items, _ = Scan(context.Background(), root, 0)
	fresh = New(items, base)
	require.Len(t, fresh, 1)
	assert.Equal(t, "table gadgets", fresh[0].Text)
	write(t, root, "db/migrations/002_refunds.sql", "-- autopus:capability gadgets new\nCREATE TABLE gadgets (id uuid);\n")
	items, _ = Scan(context.Background(), root, 0)
	assert.Empty(t, New(items, base))
}

// AC-13: a project's own role (agent statistics) is one registered list;
// a second one outside the owner is an item naming the owner.
func TestCapability_ProjectRoleFromRegistry(t *testing.T) {
	root := capRepo(t)
	write(t, root, ConceptsPath, "roles:\n  - name: agent-stats\n    owner: table:agent_stats\n    match:\n      tables: ['_stats$']\n")
	write(t, root, "db/migrations/002_stats.sql", "CREATE TABLE agent_stats (id uuid, runs int);\n")
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	assert.Empty(t, byRole(items)["agent-stats"])
	write(t, root, "db/migrations/003_stats.sql", "CREATE TABLE run_stats (id uuid, runs int);\n")
	items, err = Scan(context.Background(), root, 0)
	require.NoError(t, err)
	var got []Item
	for _, it := range items {
		if it.Kind == KindCapability && it.Members[0] == "agent-stats" {
			got = append(got, it)
		}
	}
	require.Len(t, got, 1)
	assert.Contains(t, got[0].String(), "table:run_stats")
	assert.Contains(t, got[0].String(), "owner table:agent_stats")
}

// A baseline written before roles and tables were measured does not make
// a project's existing ones new: CI stays green on the upgrade, and the
// next baseline records them without --force.
func TestCapability_OlderBaselineUpgradesQuietly(t *testing.T) {
	root := capRepo(t)
	write(t, root, BaselinePath, "{\"version\": 2, \"items\": []}\n")
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	base, err := LoadBaseline(root)
	require.NoError(t, err)
	assert.Empty(t, New(items, base))
	_, _, err = WriteBaseline(root, items, false)
	require.ErrorIs(t, err, ErrUnjudged, "C1: nothing says which roles the change added")
	_, _, err = WriteBaselineIn(root, items, false, func(Item) bool { return false })
	require.NoError(t, err)
	base, _ = LoadBaseline(root)
	assert.Equal(t, baselineVersion, base.Version)
	assert.NotEmpty(t, byRole(base.Items)[RoleScheduler], "the change added none of them: recorded without --force")
	assert.Empty(t, New(items, base))
}
