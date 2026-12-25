package verifygate

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

// The outcomes come from go itself, not from a log written by hand.
func TestSkippedTestsOfAChange(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) { writeFiles(t, dir, map[string]string{name: body}) }
	write("go.mod", "module example.org/app\n\ngo 1.23\n")
	write("old_test.go", "package app\n\nimport \"testing\"\n\nfunc TestOld(t *testing.T) { t.Skip(\"old\") }\n")
	gitRun(t, dir, "init", "-q")
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "base")
	write("new_test.go", `package app

import "testing"

func TestRuns(t *testing.T) { t.Run("a", func(t *testing.T) { t.Skip("one") }); t.Run("b", func(t *testing.T) {}) }

func TestNeedsSchema(t *testing.T) { if len(t.Name()) > 0 { t.Skip("needs schema 190") } }

func TestEveryCase(t *testing.T) { t.Run("a", func(t *testing.T) { t.Skip("no server") }) }

// autopus:allow skipped-test runs on Windows only
func TestAllowed(t *testing.T) { t.Skip("windows") }

// autopus:allow skipped-test
func TestAllowedWithoutReason(t *testing.T) { t.Skip("windows") }

func TestNotRun(t *testing.T) {}
`)
	cmd := exec.Command("go", "test", "-json", "-skip", "TestNotRun", ".")
	cmd.Dir = dir
	log, err := cmd.CombinedOutput()
	require.NoError(t, err, string(log))
	skipped, absent := Unproven(dir, ChangedTests(dir, AddedLines(t.Context(), dir)), GoTestOutcomes(log))
	got := map[string]string{}
	for _, s := range skipped {
		got[s.Key] = s.Reason
	}
	require.Len(t, got, 3, "%v", got)
	require.Contains(t, got["example.org/app.TestNeedsSchema"], "needs schema 190")
	require.Contains(t, got["example.org/app.TestEveryCase"], "no server")
	require.Contains(t, got, "example.org/app.TestAllowedWithoutReason")
	require.Len(t, absent, 1)
	require.Equal(t, "TestNotRun", absent[0].Name)

	run := RunCharged(t.Context(), dir, []string{"new_test.go"}, Plan(dir, []string{"new_test.go"}), 2*60*1e9)
	require.Nil(t, run.Failure)
	require.Len(t, run.SkippedTests, 3, "the gate's own run sees them too: %v", run.SkippedTests)
}

// With -count=2 a test that ran in either round was not skipped.
func TestOutcomeOfARepeatedTest(t *testing.T) {
	line := func(action string) string { return `{"Action":"` + action + `","Package":"p","Test":"TestA"}` + "\n" }
	require.False(t, GoTestOutcomes([]byte(line("pass") + line("skip")))["p.TestA"].Skipped)
	require.False(t, GoTestOutcomes([]byte(line("skip") + line("pass")))["p.TestA"].Skipped)
	require.True(t, GoTestOutcomes([]byte(line("skip") + line("skip")))["p.TestA"].Skipped)
	require.Equal(t, "fail", GoTestOutcomes([]byte(line("fail") + line("pass")))["p.TestA"].Action)
}
