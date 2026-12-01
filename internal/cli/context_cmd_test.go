package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/projctx"
)

// contextRepo is a synthetic git repository whose CI gates on a linter and
// -race that the local verification does not run; t.Chdir enters it.
func contextRepo(t *testing.T, withCI bool) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":    "module example.com/c\n\ngo 1.22\n",
		"a/a.go":    "package a\n",
		"README.md": "# C\n\nWe value clean code.\n",
	}
	if withCI {
		files[".github/workflows/ci.yml"] = "on: [push]\njobs:\n  t:\n    runs-on: ubuntu-latest\n    steps:\n" +
			"      - run: go test -race ./...\n      - uses: golangci/golangci-lint-action@v6\n"
	}
	for rel, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(text), 0o644))
	}
	out, err := exec.Command("git", "init", "-q", dir).CombinedOutput()
	require.NoError(t, err, string(out))
	t.Chdir(dir)
	return dir
}

// AC-1, AC-2, AC-7, AC-8, AC-11 through the commands: scan proposes with
// evidence and writes nothing under .autopus/context; approve and reject
// decide; list shows the result; the rule file carries the index.
func TestAutoContextCmd_ScanApproveReject(t *testing.T) {
	dir := contextRepo(t, true)
	out, err := runAuto(t, "context", "scan")
	require.NoError(t, err)
	assert.Contains(t, out, "- ci-go-test-race [repo, scan]")
	assert.Contains(t, out, "증거: .github/workflows/ci.yml:6")
	assert.Contains(t, out, "- ci-lint-golangci-lint [repo, scan]")
	assert.NotContains(t, out, "clean code")
	assert.NoDirExists(t, filepath.Join(dir, projctx.FactsDir))

	_, err = runAuto(t, "context", "approve", "ci-go-test-race")
	require.NoError(t, err)
	out, err = runAuto(t, "context", "reject", "ci-lint-golangci-lint")
	require.NoError(t, err)
	assert.Contains(t, out, "거절했습니다")
	entries, err := os.ReadDir(filepath.Join(dir, projctx.FactsDir))
	require.NoError(t, err)
	assert.Len(t, entries, 2, "one fact file and the index")
	rule, err := os.ReadFile(projctx.RulePath(dir))
	require.NoError(t, err)
	assert.Contains(t, string(rule), "[ci-go-test-race](.autopus/context/ci-go-test-race.md)")
	assert.NotContains(t, string(rule), "ci-lint-golangci-lint")

	out, err = runAuto(t, "context", "list", "--json")
	require.NoError(t, err)
	var listed struct{ Approved, Pending []projctx.Fact }
	require.NoError(t, json.Unmarshal([]byte(out), &listed))
	assert.Len(t, listed.Approved, 1)
	assert.Empty(t, listed.Pending)

	out, err = runAuto(t, "context", "scan")
	require.NoError(t, err)
	assert.Contains(t, out, "전에 거절한 제안 1개 제외 (ci-lint-golangci-lint)")
}

// AC-3: no CI configuration is said, proposes nothing about CI, exits 0.
func TestAutoContextCmd_ScanWithoutCI(t *testing.T) {
	contextRepo(t, false)
	out, err := runAuto(t, "context", "scan")
	require.NoError(t, err)
	assert.Contains(t, out, "CI 설정(.github/workflows)을 찾지 못해")
	assert.Contains(t, out, "사실 제안 0개")
}

// AC-4, AC-10: probe prints what it runs; a fact from the shell is marked
// machine-only and approving it writes nothing under .autopus/context.
func TestAutoContextCmd_ProbeMachineFact(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH")
	}
	dir := contextRepo(t, false)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("/.claude/\n"), 0o644))
	t.Setenv("GOFLAGS", "-count=1")
	out, err := runAuto(t, "context", "probe", "--timeout", "5m")
	require.NoError(t, err)
	assert.Contains(t, out, "실행: go build ./...")
	assert.Contains(t, out, "- probe-env-goflags [머신 전용, probe]")
	out, err = runAuto(t, "context", "approve", "probe-env-goflags")
	require.NoError(t, err)
	assert.Contains(t, out, "머신 전용 사실이라")
	assert.NoDirExists(t, filepath.Join(dir, projctx.FactsDir))
	rule, err := os.ReadFile(projctx.RulePath(dir))
	require.NoError(t, err)
	assert.Contains(t, string(rule), "This machine only")

	res, ok := contextFreshness(dir)
	require.True(t, ok)
	assert.True(t, strings.Contains(res.detail, "1 machine-only"))
}

// AC-9 through the command: a scan proposal is not admitted by its own
// check; doctor reports it waiting; --allow-cmd gates cmd: checks.
func TestAutoContextCmd_CheckDoesNotAdmitScan(t *testing.T) {
	contextRepo(t, true)
	_, err := runAuto(t, "context", "scan")
	require.NoError(t, err)
	res, ok := contextFreshness(".")
	require.True(t, ok)
	assert.Equal(t, "warn", res.status, "doctor reports the pending proposals")
	out, err := runAuto(t, "context", "check")
	require.NoError(t, err)
	assert.Contains(t, out, "ci-go-test-race [pending] 대기 (검사로는 들어가지 않음)")
	out, err = runAuto(t, "context", "list", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `"approved": []`, "empty lists are arrays, not null")
}

// C1: a person's .claude/rules/project-context.md survives list and the
// Stop hook's rule sync, in a project that ignores /.claude/.
func TestAutoContextCmd_KeepsAHandWrittenRule(t *testing.T) {
	dir := contextRepo(t, true)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("/.claude/\n"), 0o644))
	hand := "---\nname: project-context\ndescription: my own\n---\n\nkeep\n"
	require.NoError(t, os.MkdirAll(filepath.Dir(projctx.RulePath(dir)), 0o755))
	require.NoError(t, os.WriteFile(projctx.RulePath(dir), []byte(hand), 0o644))
	_, err := runAuto(t, "context", "list")
	require.NoError(t, err)
	syncContextRule(t.Context(), dir)
	data, err := os.ReadFile(projctx.RulePath(dir))
	require.NoError(t, err)
	assert.Equal(t, hand, string(data))
}
