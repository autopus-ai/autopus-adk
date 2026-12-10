package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
)

func runCobra(t *testing.T, dir string, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()
	t.Chdir(dir)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	cmd.SetContext(context.Background())
	err := cmd.Execute()
	return out.String(), err
}

// churnedRepo commits a test file four times, changing only the expected
// count, so its assertion line is a churned pin.
func churnedRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) {
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com",
			"-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	git("init", "-q")
	for n := 16; n <= 19; n++ {
		writeFile(t, dir, "a/a_test.go", fmt.Sprintf("package a\n\nfunc TestA(t *testing.T) {\n\tassert.Len(t, agents, %d)\n}\n", n))
		git("add", "-A")
		git("commit", "-q", "-m", "c")
	}
	return dir
}

// The report lists the pin, --json and --keys carry it, --no-churn drops
// it, and neither the baseline nor `check` counts it as debt.
func TestDebt_ChurnedPinsReportOnly(t *testing.T) {
	isolateStop(t)
	dir := churnedRepo(t)
	out, err := runCobra(t, dir, newDebtCmd(), "--no-orphans")
	require.NoError(t, err, out)
	assert.Contains(t, out, "churned test pins, report only: 1 lines in 1 files")
	assert.Contains(t, out, "a/a_test.go:4 edited 3 times in 90 days, only the literal changed (last: 18 → 19)")
	assert.Contains(t, out, "source of truth")

	out, err = runCobra(t, dir, newDebtCmd(), "--no-orphans", "--no-churn")
	require.NoError(t, err, out)
	assert.NotContains(t, out, "churned")

	out, err = runCobra(t, dir, newDebtCmd(), "--no-orphans", "--churn-min", "4")
	require.NoError(t, err, out)
	assert.NotContains(t, out, "churned", "three edits are under a threshold of four")

	out, err = runCobra(t, dir, newDebtCmd(), "--no-orphans", "--json")
	require.NoError(t, err, out)
	var items []debt.Item
	require.NoError(t, json.Unmarshal([]byte(out), &items), out)
	var pins []debt.Item
	for _, it := range items {
		if it.Kind == debt.KindChurnedPin {
			pins = append(pins, it)
		}
	}
	require.Len(t, pins, 1, out)

	out, err = runCobra(t, dir, newDebtCmd(), "--no-orphans", "--keys")
	require.NoError(t, err, out)
	assert.Contains(t, out, debt.EscapeKey(debt.DeclKey(pins[0]))+"\ta/a_test.go:4\t")
	assert.NotContains(t, debt.DeclKey(pins[0]), "a_test.go", "the declaration key holds no file")

	out, err = runCobra(t, dir, newDebtBaselineCmd())
	require.NoError(t, err, out)
	out, err = runCobra(t, dir, newDebtCmd(), "--no-orphans")
	require.NoError(t, err, out)
	assert.Contains(t, out, "new since it: 0")
	assert.Contains(t, out, "churned test pins", "positive control: the pin is still measured")
	assert.True(t, strings.HasPrefix(out, "technical-debt items: 0 "), out)
	out, err = runDebtCheckArgs(t, dir)
	require.NoError(t, err, out)
	assert.NotContains(t, out, "churned")
}

func TestDebt_ChurnFlagsMustBePositive(t *testing.T) {
	isolateStop(t)
	dir := churnedRepo(t)
	for _, args := range [][]string{{"--churn-min", "0"}, {"--churn-days", "0"}, {"--churn-days", "-5"}} {
		out, err := runCobra(t, dir, newDebtCmd(), append([]string{"--no-orphans"}, args...)...)
		require.Error(t, err, args)
		assert.Contains(t, err.Error(), "must be at least 1", out)
	}
	out, err := runCobra(t, dir, newDebtCmd(), "--no-orphans", "--churn-min", "1", "--churn-days", "36500")
	require.NoError(t, err, "positive control: the smallest valid values")
	assert.Contains(t, out, "a/a_test.go:4 edited 3 times in 36500 days")
}
