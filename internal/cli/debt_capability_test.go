package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
)

// capabilityRepo is a committed project with a confirmed notification
// owner and its baseline.
func capabilityRepo(t *testing.T) string {
	t.Helper()
	dir := newStopRepo(t, "")
	writeFile(t, dir, "mail/send.go", "package mail\n\nimport \"net/smtp\"\n\ntype Mailer struct{}\n\nfunc (Mailer) Send() error { return smtp.SendMail(\"\", nil, \"\", nil, nil) }\n")
	writeFile(t, dir, debt.ConceptsPath, "roles:\n  - name: notification-path\n    owner: mail\n")
	items, err := debt.Scan(context.Background(), dir, 0)
	require.NoError(t, err)
	_, _, err = debt.WriteBaseline(dir, items, false)
	require.NoError(t, err)
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "owner"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	return dir
}

const secondPath = "package chat\n\nimport \"net/http\"\n\ntype Poster struct{ WebhookURL string }\n\n" +
	"func (p Poster) Post() { req, _ := http.NewRequest(http.MethodPost, p.WebhookURL, nil); _ = req }\n"

func runDebtCheck(t *testing.T, dir string) (string, error) {
	t.Helper()
	t.Chdir(dir)
	cmd := newDebtCheckCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetContext(context.Background())
	err := cmd.Execute()
	return out.String(), err
}

// AC-8, Q1: a second notification path outside the owner stops the session
// with both places and the declaration to write, every stop until declared;
// AC-10: a declaration clears it.
func TestDebtGate_NewRoleImplementationBlocksUntilDeclared(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	session := "capability-gate"
	t.Cleanup(func() { resetStopState(session); _ = os.Remove(stopStateFile(session, "debt")) })
	writeFile(t, dir, "chat/hook.go", secondPath)
	for i := 0; i < 3; i++ {
		block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"chat/hook.go"})
		require.NotNil(t, block, "stop %d", i)
		assert.Contains(t, block.Reason, "chat/hook.go:7 capability notification-path")
		assert.Contains(t, block.Reason, "owner mail")
		assert.Contains(t, block.Reason, "autopus:capability <role> replaces=")
	}
	writeFile(t, dir, "chat/hook.go", "// autopus:capability notification-path extends=mail\n"+secondPath)
	block, _ := debtGate(context.Background(), stopHookInput{SessionID: session}, dir, []string{"chat/hook.go"})
	assert.Nil(t, block)
}

// AC-9, AC-10, AC-11, AC-12: CI fails on the undeclared implementation and
// on a new table, passes once both are declared, and a change inside the
// owner passes; C3: `new` for a role that has an owner does not hold.
func TestDebtCheck_CapabilityAndTablesExitCodes(t *testing.T) {
	dir := capabilityRepo(t)
	writeFile(t, dir, "chat/hook.go", secondPath)
	out, err := runDebtCheck(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "new: chat/hook.go:7 capability notification-path: chat/hook.go")
	assert.Contains(t, out, "extends=<owner>")
	assert.NotContains(t, out, "--force", "the way out of the baseline is not offered to the agent")

	writeFile(t, dir, "chat/hook.go", "// autopus:capability alerts new\n"+secondPath)
	out, err = runDebtCheck(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "notification-path already has an owner (mail)")

	writeFile(t, dir, "chat/hook.go", "// autopus:capability notification-path extends=mail\n"+secondPath)
	out, err = runDebtCheck(t, dir)
	require.NoError(t, err, out)

	writeFile(t, dir, "mail/send.go", "package mail\n\nimport \"net/smtp\"\n\ntype Mailer struct{}\n\n"+
		"func (Mailer) Send() error { return smtp.SendMail(\"host\", nil, \"\", nil, nil) }\n\nfunc (Mailer) Again() error { return smtp.SendMail(\"\", nil, \"\", nil, nil) }\n")
	out, err = runDebtCheck(t, dir)
	require.NoError(t, err, out)

	writeFile(t, dir, "db/001.sql", "CREATE TABLE gadgets (id uuid);\n")
	out, err = runDebtCheck(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "new: db/001.sql:1 new-table table gadgets")
	writeFile(t, dir, "db/001.sql", "-- autopus:capability gadgets new\nCREATE TABLE gadgets (id uuid);\n")
	out, err = runDebtCheck(t, dir)
	require.NoError(t, err, out)
}
