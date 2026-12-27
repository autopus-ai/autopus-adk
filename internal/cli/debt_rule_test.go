package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
)

func TestDebtCopiedRule(t *testing.T) {
	isolateStop(t)
	t.Setenv("AUTOPUS_DEBT_STOP", "on")
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q")
	writeFile(t, dir, "eligibility.go", "package shop\nfunc eligible(n int) bool { return n >= 5 && n < 20 }\n")
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-qm", "owner")
	out, err := runCobra(t, dir, newDebtBaselineCmd())
	require.NoError(t, err, out)
	const copyPath = "web.go"
	writeFile(t, dir, copyPath, "package shop\nfunc webAllows(qty int) bool {\n return qty>=5 && qty<20\n}\n")
	gitRun(t, dir, "add", copyPath)
	out, err = runDebtCheckArgs(t, dir, "--base", "HEAD", "--keys")
	require.Error(t, err, out)
	assert.Contains(t, out, "duplicate-rule")
	assert.Contains(t, out, "eligibility.go:2")
	checkStop := func(id string) *stopHookOutput {
		block, _ := debtGate(t.Context(), stopHookInput{SessionID: id}, dir, []string{copyPath})
		return block
	}
	block := checkStop("rule-new")
	require.NotNil(t, block)
	assert.Contains(t, block.Reason, "web.go:2")
	assert.Contains(t, block.Reason, "duplicate-rule")

	_, rows, ok := strings.Cut(out, debt.FalsePositivesHeader+"\n")
	require.True(t, ok)
	row, _, _ := strings.Cut(rows, "\n")
	writeFile(t, dir, debt.FalsePositivesPath, row+"independent vendor eligibility policy\n")
	out, err = runDebtCheckArgs(t, dir, "--base", "HEAD")
	require.NoError(t, err, out)
	assert.Nil(t, checkStop("rule-declared"))

	writeFile(t, dir, "batch.go", "package shop\nfunc batch(n int) bool { return n>=5 && n<20 }\n")
	out, err = runDebtCheckArgs(t, dir, "--base", "HEAD")
	require.Error(t, err, out)
	assert.Contains(t, out, "duplicate-rule")
}

func TestDebtCheckTestsOnly(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	writeFile(t, dir, "chat/send.go", secondPath)
	const header = "package shop\nimport \"testing\"\nfunc price() int { return 9 }\nfunc TestPrice(t *testing.T) { "
	check := func(body string) (string, error) {
		writeFile(t, dir, "shop_test.go", header+body+" }\n")
		gitRun(t, dir, "add", ".")
		return runDebtCheckArgs(t, dir, "--base", "HEAD", "--tests-only")
	}
	out, err := check("price()")
	require.Error(t, err)
	require.Contains(t, out, "vacuous-test")
	assert.Contains(t, out, "TestPrice")
	out, err = check(`t.Skip("later")`)
	require.Error(t, err)
	assert.Contains(t, out, "skipped-test")
	out, err = check(`if price() != 9 { t.Fatal("wrong price") }`)
	require.NoError(t, err, out)
	out, err = runDebtCheckArgs(t, dir, "--base", "HEAD")
	require.Error(t, err)
	assert.Contains(t, out, "chat/send.go")
}
