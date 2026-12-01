package debt

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Q4, AC-16: the draft proposes the largest implementation as owner and
// enforces nothing; the session rule shows only confirmed owners.
func TestConcepts_DraftAndRule(t *testing.T) {
	root := capRepo(t)
	write(t, root, ".gitignore", "/.claude/\n")
	reports, reg, err := Roles(context.Background(), root)
	require.NoError(t, err)
	draft := Draft(reports, reg)
	require.NoError(t, WriteConcepts(root, draft))
	back, err := LoadConcepts(root)
	require.NoError(t, err)
	var sched *Concept
	for i := range back.Roles {
		if back.Roles[i].Name == RoleScheduler {
			sched = &back.Roles[i]
		}
	}
	require.NotNil(t, sched)
	assert.True(t, sched.Draft)
	assert.Len(t, sched.Candidates, 2)
	reports, _, err = Roles(context.Background(), root)
	require.NoError(t, err)
	assert.Empty(t, RuleText(reports), "a draft is not shown as an owner")

	require.NoError(t, WriteConcepts(root, Concepts{Roles: []Concept{{Name: RoleScheduler, Owner: "jobs"}}}))
	reports, _, err = Roles(context.Background(), root)
	require.NoError(t, err)
	rule := RuleText(reports)
	assert.Contains(t, rule, "- scheduler: use `jobs`")
	assert.Contains(t, rule, "extend its owner")
	require.NoError(t, SyncRule(root, reports))
	data, err := readFileT(root, RuleFiles[0])
	require.NoError(t, err)
	assert.Contains(t, data, "- scheduler: use `jobs`")
}

// AC-17: the cleanup lists each role's implementations to fold into the
// owner, with their places.
func TestCleanup_ListsCandidatesByRole(t *testing.T) {
	root := capRepo(t)
	write(t, root, ConceptsPath, "roles:\n  - name: scheduler\n    owner: jobs\n")
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	brief := CleanupBrief(items, 5)
	assert.Contains(t, brief, "- scheduler (owner jobs): 2 candidate(s)")
	assert.Contains(t, brief, "reminders/loop.go:4 pkg:reminders")
	assert.Contains(t, brief, "db/migrations/001_init.sql:12 table:digest_plans")
	assert.NotContains(t, brief, "table widgets", "the table record is not debt")
	assert.NotContains(t, brief, "No technical-debt items")
}

// AC-4, AC-5: an uncalled function, a route no client requests and a
// table nothing uses are reported; what is used is not.
func TestOrphans_ReportsHalfWiredOnly(t *testing.T) {
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "server/routes.go", "package server\n\nfunc Routes(app *App) {\n\tapi := app.Group(\"/api/v1\")\n"+
		"\tapi.Get(\"/widgets\", listWidgets)\n\tapi.Post(\"/widgets/:id/archive\", archiveWidget)\n\tusedHelper()\n}\n\nfunc init() { Routes(nil) }\n")
	write(t, root, "server/util.go", "package server\n\nfunc usedHelper() {}\n\nfunc DeadHelper() {}\n\nfunc listWidgets() {}\n\nfunc archiveWidget() {}\n\ntype App struct{}\n")
	write(t, root, "server/store.go", "package server\n\nconst list = \"SELECT id FROM widgets\"\nconst add = \"INSERT INTO widgets (id) VALUES ($1)\"\nvar _ = list + add\n")
	write(t, root, "server/routes_test.go", "package server\n\nvar _ = \"/api/v1/widgets/1/archive\"\nfunc init() { DeadHelper() }\n")
	write(t, root, "db/migrations/001.sql", "CREATE TABLE widgets (id uuid);\nCREATE TABLE ghosts (id uuid);\n")
	write(t, root, "web/src/api.ts", "export async function loadWidgets() {\n  return fetch(`${base}/api/v1/widgets`)\n}\n\nexport function unusedHelper() {}\n")
	write(t, root, "web/src/page.ts", "import { loadWidgets } from './api'\n\nloadWidgets()\n")
	items, _, err := Orphans(context.Background(), root, nil)
	require.NoError(t, err)
	var got []string
	for _, it := range items {
		got = append(got, OrphanSort(it)+" "+strings.SplitN(strings.TrimPrefix(it.Text, OrphanSort(it)+" "), ": ", 2)[0])
	}
	assert.ElementsMatch(t, []string{"uncalled-code DeadHelper", "uncalled-code unusedHelper",
		"uncalled-route /api/v1/widgets/:id/archive", "unused-table ghosts"}, got)
	block, warn := Blocking(items)
	assert.Empty(t, block, "Q3: orphans never block")
	assert.Empty(t, warn)
}

func readFileT(root, rel string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	return string(data), err
}
