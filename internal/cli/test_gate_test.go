package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

const testGateWorkflow = "on: pull_request\njobs:\n  unit:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n"

// testGateRepo is a real git repository with one go package of 20 tests, an
// autopus.yaml ending in extra, and, when ci is set, a pull request job that
// runs every test.
func testGateRepo(t *testing.T, extra string, ci bool) string {
	t.Helper()
	t.Setenv(envTestGate, "")
	t.Setenv("AUTOPUS_VERIFY_STOP", "")
	dir := writeDiskProject(t, extra)
	put := func(name, text string) {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	var tests strings.Builder
	tests.WriteString("package big\n\nimport \"testing\"\n")
	for i := range 20 {
		tests.WriteString("\nfunc TestCase" + string(rune('A'+i)) + "(t *testing.T) {}\n")
	}
	put("go.mod", "module example.com/app\n\ngo 1.24\n")
	put("big/big_test.go", tests.String())
	if ci {
		put(".github/workflows/ci.yml", testGateWorkflow)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "base"}} {
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	return dir
}

func bashGate(t *testing.T, dir, command string) string {
	t.Helper()
	return gateReason(t, runDiskGate(t, gatePayload(t, dir, "Bash", command, nil)))
}

func TestTestGate_RefusesWhatCIRunsAndTheSuggestionPasses(t *testing.T) {
	dir := testGateRepo(t, "", true)
	reason := bashGate(t, dir, "go test ./...")
	assert.Contains(t, reason, "ci.yml, job unit")
	assert.Contains(t, reason, "AUTOPUS_TEST_REASON=")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "big", "new_test.go"),
		[]byte("package big\n\nimport \"testing\"\n\nfunc TestAdded(t *testing.T) {}\n"), 0o644))
	reason = bashGate(t, dir, "cd big && go test")
	m := regexp.MustCompile("`(cd [^`]*go test -run [^`]*)`").FindStringSubmatch(reason)
	require.NotNil(t, m, reason)
	assert.Empty(t, bashGate(t, dir, m[1]))
	cmd := exec.Command("sh", "-c", m[1]+" -v")
	cmd.Dir = filepath.Join(dir, "big")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Contains(t, string(out), "--- PASS: TestAdded", "the suggested command runs the changed test")
}

func TestTestGate_ReasonAndSwitches(t *testing.T) {
	dir := testGateRepo(t, "", true)
	loop := "for m in mutant1 mutant2; do cp $m.go big/big.go; go test -run TestCaseA ./big; done"
	require.NotEmpty(t, bashGate(t, dir, "go test ./..."))
	assert.Contains(t, bashGate(t, dir, loop), "auto verify mutate")
	assert.Empty(t, bashGate(t, dir, "AUTOPUS_TEST_REASON='CI failure' go test ./..."))

	git, err := harnessfb.GitDir(dir)
	require.NoError(t, err)
	counts := fieldmetrics.Summarize(fieldmetrics.Load(git), time.Time{}, 0, 0).TestGate
	assert.Equal(t, fieldmetrics.TestGateCounts{Refused: 2, WithReason: 1}, counts)

	t.Setenv(envTestGate, "off")
	assert.Empty(t, bashGate(t, dir, "go test ./..."))
	assert.Empty(t, bashGate(t, dir, loop))
	t.Setenv(envTestGate, "")
	off := testGateRepo(t, "hooks:\n  test_gate: false\n", true)
	assert.Empty(t, bashGate(t, off, "go test ./..."))
	assert.Empty(t, bashGate(t, off, loop))
	t.Setenv(envTestGate, "on")
	assert.NotEmpty(t, bashGate(t, off, "go test ./..."), "the variable wins")
}

func TestTestGate_StopHookCoversOnlyTheChangedPackage(t *testing.T) {
	dir := testGateRepo(t, "", false)
	assert.Empty(t, bashGate(t, dir, "go test ./big"), "nothing changed, so the Stop hook runs nothing")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "big", "big.go"), []byte("package big\n"), 0o644))
	assert.Contains(t, bashGate(t, dir, "go test ./big"), "Stop hook")
	assert.Empty(t, bashGate(t, dir, "go test ./..."))
	t.Setenv("AUTOPUS_VERIFY_STOP", "off")
	assert.Empty(t, bashGate(t, dir, "go test ./big"))
}

func TestTestGate_OnlyTestsLeavesTheOtherChecksOut(t *testing.T) {
	dir := testGateRepo(t, "", true)
	run := func(command string) string {
		root := NewRootCmd()
		var stdout, stderr bytes.Buffer
		root.SetOut(&stdout)
		root.SetErr(&stderr)
		root.SetIn(strings.NewReader(gatePayload(t, dir, "Bash", command, nil)))
		root.SetArgs([]string{"disk", "gate", "--only", "tests"})
		code, _ := runRootCommand(t.Context(), root, &stderr)
		require.Equal(t, 0, code, stderr.String())
		return stdout.String()
	}
	require.NotEmpty(t, bashGate(t, dir, "pkill node"))
	assert.Empty(t, run("pkill node"))
	assert.Contains(t, run("go test ./..."), "ci.yml")
}

func TestVerifyPolicy_ShowsCoverageAndState(t *testing.T) {
	policy := func(dir string) string {
		t.Chdir(dir)
		root := NewRootCmd()
		var stdout bytes.Buffer
		root.SetOut(&stdout)
		root.SetArgs([]string{"verify", "policy"})
		require.NoError(t, root.Execute())
		return stdout.String()
	}
	out := policy(testGateRepo(t, "", true))
	assert.Contains(t, out, "test gate: on")
	assert.Contains(t, out, "job unit): `go test ./...`")
	assert.Contains(t, out, "AUTOPUS_TEST_REASON")
	out = policy(testGateRepo(t, "hooks:\n  test_gate: false\n", false))
	assert.Contains(t, out, "test gate: off (hooks.test_gate)")
	assert.Contains(t, out, "no CI job covers")
}

func TestTestGate_StopHookDoesNotCoverAnotherRepository(t *testing.T) {
	session, other := testGateRepo(t, "", false), testGateRepo(t, "", false)
	require.NoError(t, os.WriteFile(filepath.Join(other, "big", "big.go"), []byte("package big\n"), 0o644))
	require.NotEmpty(t, bashGate(t, other, "go test ./big"))
	assert.Empty(t, bashGate(t, session, "cd "+other+" && go test ./big"), "the hook verifies the session's directory only")
}

func TestTestGate_SuggestionKeepsTheBuildTags(t *testing.T) {
	dir := testGateRepo(t, "", true)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".github", "workflows", "ci.yml"),
		[]byte(strings.Replace(testGateWorkflow, "go test", "go test -tags integration", 1)), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "big", "db_test.go"),
		[]byte("//go:build integration\n\npackage big\n\nimport \"testing\"\n\nfunc TestDB(t *testing.T) {}\n"), 0o644))
	reason := bashGate(t, dir, "go test -tags integration ./...")
	m := regexp.MustCompile("`(go test [^`]*-run [^`]*)`").FindStringSubmatch(reason)
	require.NotNil(t, m, reason)
	cmd := exec.Command("sh", "-c", m[1]+" -v")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Contains(t, string(out), "--- PASS: TestDB")
}
