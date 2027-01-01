package verifyci

import (
	"testing"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/stretchr/testify/require"
)

func TestSetupCandidatesNeverChargeWholeTestTimes(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, harnessfb.WriteFile(dir, "go.mod", []byte("module example.org/store\n\ngo 1.25\n")))
	require.NoError(t, harnessfb.WriteFile(dir, "pkg/service_test.go", []byte(`package service
import "testing"
func setupDatabase(t *testing.T) int {return 1}
func TestOne(t *testing.T){t.Parallel();v:=setupDatabase(t);if v!=1{t.Fatal(v)}}
func TestTwo(t *testing.T){v:=setupDatabase(t); if v!=1{t.Fatal(v)}}
func TestOther(t *testing.T){setupDatabase(t);t.Error("not run")}
`)))
	const pkg = "example.org/store/pkg"
	report := TimingReport{Tests: []TestDuration{{pkg, "TestOne", "pass", 23}, {pkg, "TestTwo", "fail", 54}, {pkg, "TestOther", "skip", 2}, {pkg, "TestTwo/nested", "pass", 40}}}
	for _, alias := range []string{"example.org/store/./pkg", "example.org/store/pkg/../pkg", "example.org/other/pkg"} {
		report.Tests = append(report.Tests, TestDuration{alias, "TestOne", "pass", 5}, TestDuration{alias, "TestTwo", "pass", 7})
	}
	report.FindSetup(dir)
	require.Len(t, report.Candidates, 1)
	candidate := report.Candidates[0]
	require.Equal(t, "setupDatabase", candidate.Name)
	require.Equal(t, []string{"TestOne", "TestTwo"}, candidate.Tests)
	require.Equal(t, "unmeasured", candidate.Evidence)
}
