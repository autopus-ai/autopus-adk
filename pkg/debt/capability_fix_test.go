package debt

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func scanT(t *testing.T, root string, base *Baseline) []Item {
	t.Helper()
	items, err := ScanWith(context.Background(), root, Options{Baseline: base})
	require.NoError(t, err)
	return items
}

func texts(items []Item, k Kind) []string {
	var out []string
	for _, it := range items {
		if it.Kind == k {
			out = append(out, it.Text)
		}
	}
	return out
}

func baselineOf(t *testing.T, root string) Baseline {
	t.Helper()
	_, _, err := WriteBaseline(root, scanT(t, root, nil), false)
	require.NoError(t, err)
	b, err := LoadBaseline(root)
	require.NoError(t, err)
	return b
}

// C2: a single-file migration's down section does not drop its tables.
func TestCapability_SingleFileMigrationDownIsNotTheSchema(t *testing.T) {
	for _, m := range [][2]string{{"-- +goose Up", "-- +goose Down"}, {"-- migrate:up", "-- migrate:down"}, {"-- +migrate Up", "-- +migrate Down"}} {
		root := capRepo(t)
		write(t, root, "db/migrations/002_refunds.sql", m[0]+"\nCREATE TABLE refund_requests (\n  id uuid,\n"+
			"  status text CHECK (status IN ('pending','approved','rejected')),\n  reviewed_by uuid\n);\n"+m[1]+"\nDROP TABLE refund_requests;\n")
		items := scanT(t, root, nil)
		assert.Len(t, byRole(items)[RoleApproval], 3, m[0])
		assert.Contains(t, texts(items, KindTable), "table refund_requests", m[0])
	}
}

// C9: a temporary table is not the schema.
func TestCapability_TemporaryTableIsNotATable(t *testing.T) {
	root := capRepo(t)
	write(t, root, "db/migrations/002_tmp.sql", "CREATE TEMP TABLE scratch_rows (id uuid);\nCREATE GLOBAL TEMPORARY TABLE more_rows (id uuid);\n")
	for _, txt := range texts(scanT(t, root, nil), KindTable) {
		assert.NotContains(t, txt, "rows")
	}
}

// C3: a declaration counts only in a comment and only when it holds.
func TestCapability_DeclarationsAreChecked(t *testing.T) {
	sender := "import \"net/http\"\n\ntype Poster struct{ WebhookURL string }\n\nfunc (p Poster) Post() { req, _ := http.NewRequest(http.MethodPost, p.WebhookURL, nil); _ = req }\n"
	for _, tc := range []struct{ decl, want string }{
		{`var s = "autopus:capability alerts new"` + "\n", ""}, // a string: no declaration at all
		{"// autopus:capability notification-path new\n", `"notification-path" is an existing role`},
		{"// autopus:capability scheduler new\n", `"scheduler" is an existing role`},
		{"// autopus:capability notification-path replaces=sms/gone.go\n", "names no notification-path implementation (implementations: mail/send.go)"},
		{"// autopus:capability notification-path replaces=*/\n", "names nothing"},
		{"// autopus:capability notifications replaces=mail/send.go\n", `not "notifications" (roles:`},
		{"// autopus:capability notification-path extends=mail\n", "has no confirmed owner"},
	} {
		root := capRepo(t)
		write(t, root, "chat/hook.go", "package chat\n\n"+tc.decl+sender)
		items := scanT(t, root, nil)
		bad := texts(items, KindDeclaration)
		if tc.want == "" {
			assert.Empty(t, bad, tc.decl)
		} else {
			require.Len(t, bad, 1, tc.decl)
			assert.Contains(t, bad[0], tc.want, tc.decl)
		}
		assert.Contains(t, byRole(items)[RoleNotification], "chat/hook.go", "%s: still undeclared", tc.decl)
	}
	root := capRepo(t)
	write(t, root, ConceptsPath, "roles:\n  - name: notification-path\n    owner: mail\n")
	write(t, root, "chat/hook.go", "package chat\n\n// autopus:capability notification-path extends=chat\n"+sender)
	bad := texts(scanT(t, root, nil), KindDeclaration)
	require.Len(t, bad, 1)
	assert.Contains(t, bad[0], "the owner of notification-path is mail, not chat")
}

// C5: a renamed table keeps its identity; nothing asks to edit the applied
// migration.
func TestCapability_RenamedTableKeepsItsIdentity(t *testing.T) {
	root := capRepo(t)
	base := baselineOf(t, root)
	write(t, root, "db/migrations/002_rename.sql", "ALTER TABLE expense_claims RENAME TO expense_reports;\nALTER TABLE widgets RENAME TO gizmos;\n")
	items := scanT(t, root, &base)
	assert.Empty(t, New(items, base))
	for _, it := range items {
		if it.Kind == KindTable && strings.Contains(it.Text, "gizmos") {
			assert.Equal(t, "db/migrations/002_rename.sql", it.File, "placed at the rename")
		}
	}
}

// C6: renaming a type in a send file, or adding a table to a group of one
// purpose, makes nothing new.
func TestCapability_IdentitiesSurviveRenames(t *testing.T) {
	root := capRepo(t)
	base := baselineOf(t, root)
	write(t, root, "mail/send.go", "package mail\n\nimport \"net/smtp\"\n\ntype Courier struct{}\n\nfunc (Courier) Send() error { return smtp.SendMail(\"\", nil, \"\", nil, nil) }\n")
	assert.Empty(t, New(scanT(t, root, &base), base))

	root = capRepo(t)
	write(t, root, "db/migrations/001_init.sql", strings.Replace(capSchema, "CREATE TABLE notes (id uuid, title text, body text, author_id uuid, pinned boolean);\n", "", 1)+
		"CREATE TABLE shared_team_notes (id uuid, title text, body text, author_id uuid, pinned boolean);\n")
	write(t, root, ConceptsPath, "roles:\n  - name: similar-table/team_note\n    owner: table:team_notes\n")
	base = baselineOf(t, root)
	write(t, root, "db/migrations/002_notes.sql", "-- autopus:capability similar-table extends=table:team_notes\nCREATE TABLE notes (id uuid, title text, body text, author_id uuid, pinned boolean);\n")
	items := scanT(t, root, &base)
	assert.Empty(t, New(items, base))
	assert.Len(t, byRole(items)["similar-table/team_note"], 1, "the confirmed name stays")
}

// C7: a draft never writes through a link or over a person's registry.
func TestConcepts_DraftIsWrittenSafely(t *testing.T) {
	root := capRepo(t)
	outside := filepath.Join(t.TempDir(), "elsewhere.yaml")
	require.NoError(t, os.WriteFile(outside, []byte("keep\n"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".autopus"), 0o755))
	require.NoError(t, os.Symlink(outside, filepath.Join(root, ConceptsPath)))
	_, err := WriteDraft(root, Concepts{Roles: []Concept{{Name: "x", Draft: true}}})
	require.Error(t, err)
	data, _ := os.ReadFile(outside)
	assert.Equal(t, "keep\n", string(data))

	root = capRepo(t)
	mine := "# ours: schedulers go through jobs\nroles:\n  - name: scheduler\n    owner: jobs\n"
	write(t, root, ConceptsPath, mine)
	dst, err := WriteDraft(root, Concepts{Roles: []Concept{{Name: "x", Draft: true}}})
	require.NoError(t, err)
	assert.Equal(t, DraftPath, dst)
	data, _ = os.ReadFile(filepath.Join(root, ConceptsPath))
	assert.Equal(t, mine, string(data))
}

// C8: a table something reads, writes, seeds or maps by type is used; a
// mention in a comment is not a use.
func TestOrphans_UsedTablesAreNotOrphans(t *testing.T) {
	root := capRepo(t)
	write(t, root, "db/migrations/002.sql", "CREATE TABLE currencies (code text);\nINSERT INTO currencies (code) VALUES ('EUR');\n"+
		"CREATE TABLE audit_trail (id uuid);\nCREATE TABLE approval_requests (id uuid);\nCREATE TABLE ghosts (id uuid);\n")
	write(t, root, "store/q.go", "package store\n\nconst read = \"SELECT code FROM currencies\"\nconst add = \"INSERT INTO audit_trail (id) VALUES ($1)\"\n"+
		"\n// ghosts used to be read here\ntype ApprovalRequest struct{ ID string }\n")
	items, _, err := Orphans(context.Background(), root, []string{"../missing-client"})
	require.NoError(t, err)
	var unused []string
	for _, it := range items {
		if OrphanSort(it) == OrphanTable {
			unused = append(unused, strings.SplitN(strings.TrimPrefix(it.Text, OrphanTable+" "), ":", 2)[0])
		}
	}
	assert.Contains(t, unused, "ghosts")
	for _, used := range []string{"currencies", "audit_trail", "approval_requests"} {
		assert.NotContains(t, unused, used)
	}
}

// LOW: a missing caller root warns instead of failing the report.
func TestOrphans_MissingCallerRootWarns(t *testing.T) {
	_, warnings, err := Orphans(context.Background(), capRepo(t), []string{"../not-here"})
	require.NoError(t, err)
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "not on this machine")
}

// LOW: a role growing from one implementation to two reports only the
// added one.
func TestCapability_SecondImplementationAloneIsNew(t *testing.T) {
	root := capRepo(t)
	require.NoError(t, os.Remove(filepath.Join(root, "chat/hook.go")))
	base := baselineOf(t, root)
	write(t, root, "chat/hook.go", "package chat\n\nimport \"net/smtp\"\n\nfunc Send() error { return smtp.SendMail(\"\", nil, \"\", nil, nil) }\n")
	fresh := New(scanT(t, root, &base), base)
	require.Len(t, fresh, 1)
	assert.Equal(t, "chat/hook.go", fresh[0].File)
}

// LOW: a job library's enqueue or worker side is not a scheduler, and a
// row checked again later (next_run_at, nothing to run) is not a schedule.
func TestCapability_SchedulerSignaturesNeedScheduling(t *testing.T) {
	root := capRepo(t)
	write(t, root, "queue/client.go", "package queue\n\nimport \"github.com/hibiken/asynq\"\n\nfunc Enqueue() { asynq.NewClient(nil) }\n")
	write(t, root, "db/migrations/002.sql", "CREATE TABLE objectives (id uuid, title text, next_run_at timestamptz);\n"+
		"CREATE TABLE sweeps (id uuid, job_name text, next_run_at timestamptz);\n")
	got := byRole(scanT(t, root, nil))[RoleScheduler]
	assert.NotContains(t, got, "queue/client.go")
	assert.Len(t, got, 4, "jobs, reminders, digest_plans, sweeps: %v", got)
	write(t, root, "queue/periodic.go", "package queue\n\nimport \"github.com/hibiken/asynq\"\n\nfunc Run() { asynq.NewScheduler(nil, nil) }\n")
	assert.Contains(t, byRole(scanT(t, root, nil))[RoleScheduler], "queue/periodic.go")
}

// A list of provider endpoints next to call names in strings (a detector's
// own tables, an allow list) is configuration, not a send.
func TestCapability_EndpointListIsNotASender(t *testing.T) {
	root := capRepo(t)
	write(t, root, "detect/lists.go", "package detect\n\nvar urls = []string{\"hooks.slack.com/\", \"api.sendgrid.com\"}\nvar calls = []string{\"http.NewRequest\", \"fetch(\"}\n")
	assert.NotContains(t, byRole(scanT(t, root, nil))[RoleNotification], "detect/lists.go")
}
