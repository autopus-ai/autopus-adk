package cli

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDebtFixPaths(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	base := reviewGitT(t, dir, "rev-parse", "HEAD")
	reviewGitT(t, dir, "commit", "--allow-empty", "-m", "fix(run): restore identity")
	out, err := runDebtCheckArgs(t, dir, "--base", base)
	require.NoError(t, err)
	require.Contains(t, out, "missing Fix-Path")
	reviewGitT(t, dir, "commit", "--amend", "--allow-empty", "-m", "fix(run): restore identity", "-m", "Fix-Path: enqueue fixed\nFix-Path: wake verified")
	out, err = runDebtCheckArgs(t, dir, "--base", base)
	require.NoError(t, err)
	require.NotContains(t, out, "missing Fix-Path")
}

func TestDebtRegressionCoverage(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	writeFile(t, dir, "go.mod", "module example.org/run\n\ngo 1.23\n")
	writeFile(t, dir, "run.go", "package stopgate\nfunc Enqueue() int { return restore() }\nfunc restore() int { return 1 }\n")
	writeFile(t, dir, "run_test.go", `package stopgate
import "testing"

func TestHelper(t *testing.T){ if restore()!=1 {t.Fatal()} }
func TestPath(t *testing.T){ if Enqueue()!=1 {t.Fatal()} }
`)
	for _, tc := range []struct{ name, want string }{{"TestHelper", "vacuous for the reported path"}, {"TestPath", "covered entrypoint"}} {
		cmd := exec.Command("go", "test", "-run", tc.name, "-coverprofile=run.out", ".")
		cmd.Dir = dir
		data, err := cmd.CombinedOutput()
		require.NoError(t, err, string(data))
		out, err := runDebtCheckArgs(t, dir, "--coverprofile", "run.out", "--entrypoint", "example.org/run/run.go:2")
		require.NoError(t, err, out)
		require.Contains(t, out, tc.want)
		cover := exec.Command("go", "tool", "cover", "-func=run.out")
		cover.Dir = dir
		report, err := cover.Output()
		require.NoError(t, err)
		fields := strings.Fields(string(report))
		require.NotEmpty(t, fields)
		require.Contains(t, out, "profile coverage: "+fields[len(fields)-1])
	}
	writeFile(t, dir, "run.go", "package stopgate\nfunc Enqueue() int { return restore() }; func restore() int { return 1 }\n")
	cmd := exec.Command("go", "test", "-run", "TestHelper", "-coverprofile=run.out", ".")
	cmd.Dir = dir
	data, err := cmd.CombinedOutput()
	require.NoError(t, err, string(data))
	out, err := runDebtCheckArgs(t, dir, "--coverprofile", "run.out", "--entrypoint", "example.org/run/run.go:2")
	require.ErrorContains(t, err, "ambiguous", out)
}

func TestDebtReviewerReproduction(t *testing.T) {
	isolateStop(t)
	dir := capabilityRepo(t)
	writeFile(t, dir, "go.mod", "module example.org/run\n\ngo 1.23\n")
	writeFile(t, dir, "bug_test.go", `package stopgate
import "testing"

func TestReported(t *testing.T){ if broken()!=true { t.Fatal("bug no longer present") } }
`)
	for _, value := range []string{"true", "false"} {
		writeFile(t, dir, "bug.go", "package stopgate\nfunc broken() bool { return "+value+" }\n")
		cmd := exec.Command("go", "test", "-json", "-run", "^TestReported$", ".")
		cmd.Dir = dir
		data, err := cmd.Output()
		if value == "true" {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
		}
		writeFile(t, dir, value+".json", string(data))
	}
	args := []string{"--repro-before", "true.json", "--repro-after", "true.json"}
	out, err := runDebtCheckArgs(t, dir, args...)
	require.ErrorContains(t, err, "did not flip", out)
	args[3] = "false.json"
	out, err = runDebtCheckArgs(t, dir, args...)
	require.NoError(t, err, out)
	require.Contains(t, out, "TestReported")
}
