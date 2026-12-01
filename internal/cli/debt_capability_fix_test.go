package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
)

func gitT(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

const approvalMigration = "CREATE TABLE refund_requests (\n  id uuid,\n  status text CHECK (status IN ('pending','approved','rejected')),\n  reviewed_by uuid\n);\n"

// olderBaselineRepo is a committed project whose baseline predates roles
// and tables, with a mail sender and one approval table.
func olderBaselineRepo(t *testing.T) string {
	t.Helper()
	dir := newStopRepo(t, "")
	writeFile(t, dir, "mail/send.go", "package mail\n\nimport \"net/smtp\"\n\nfunc Send() error { return smtp.SendMail(\"\", nil, \"\", nil, nil) }\n")
	writeFile(t, dir, "db/001.sql", "CREATE TABLE leave_requests (\n  id uuid,\n  status text CHECK (status IN ('pending','approved')),\n  decided_by uuid\n);\n")
	writeFile(t, dir, debt.BaselinePath, "{\"version\": 2, \"items\": []}\n")
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-qm", "older baseline")
	writeFile(t, dir, "chat/hook.go", "package chat\n\nimport \"net/smtp\"\n\nfunc Send() error { return smtp.SendMail(\"\", nil, \"\", nil, nil) }\n")
	writeFile(t, dir, "db/002.sql", approvalMigration)
	return dir
}

// C1: over an older baseline, CI judges roles and tables by the lines
// added since the base, as the Stop hook does; the baseline is not
// rewritten over them without a declaration or --force.
func TestDebtCheck_OlderBaselineJudgesTheChange(t *testing.T) {
	dir := olderBaselineRepo(t)
	gitT(t, dir, "branch", "-M", "main")
	out, err := runDebtCheck(t, dir)
	require.Error(t, err, out)
	assert.Contains(t, out, "chat/hook.go")
	assert.Contains(t, out, "new-table table refund_requests")
	assert.NotContains(t, out, "mail/send.go:3 capability", "the untouched sender is not new")

	cmd := newDebtBaselineCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetContext(context.Background())
	require.ErrorIs(t, cmd.Execute(), debt.ErrNewDebt)

	gitT(t, dir, "branch", "-M", "feature") // no default branch to compare with
	out, err = runDebtCheck(t, dir)
	require.NoError(t, err)
	assert.Contains(t, out, "not checked (exit 0); pass --base <ref>")
}

// C4: a broken registry blocks the stop instead of switching the ratchet off.
func TestDebtGate_BrokenRegistryBlocks(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	session := "broken-registry"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "debt")) })
	writeFile(t, dir, debt.ConceptsPath, "roles:\n  - name: notification-path\n    owner: mail\n    match:\n      calls: ['(']\n")
	block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"add.go"})
	require.NotNil(t, block)
	assert.Contains(t, block.Reason, debt.ConceptsPath)
	assert.NotContains(t, block.Reason, "--force")
}

// LOW: the JSON report lists no known table as a new-table item.
func TestDebtJSON_KnownTablesAreNotListed(t *testing.T) {
	dir := capabilityRepo(t)
	writeFile(t, dir, "db/001.sql", "CREATE TABLE gadgets (id uuid);\n")
	items, err := debt.Scan(context.Background(), dir, 0)
	require.NoError(t, err)
	_, _, err = debt.WriteBaseline(dir, items, true)
	require.NoError(t, err)
	t.Chdir(dir)
	cmd := newDebtCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--json", "--no-orphans"})
	cmd.SetContext(context.Background())
	require.NoError(t, cmd.Execute())
	var got []debt.Item
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	for _, it := range got {
		assert.NotEqual(t, debt.KindTable, it.Kind)
		assert.NotEqual(t, debt.KindRoleUnit, it.Kind)
	}
}
