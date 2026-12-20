package experiment

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompareTrials(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX driver")
	}
	root, cleanup := setupTestRepo(t)
	defer cleanup()
	git := func(args ...string) string {
		c := exec.Command("git", args...)
		c.Dir = root
		b, err := c.CombinedOutput()
		require.NoError(t, err, string(b))
		return string(b)
	}
	commit := func(text string) string {
		require.NoError(t, os.WriteFile(filepath.Join(root, "results"), []byte(text), 0644))
		git("add", "results")
		git("-c", "commit.gpgsign=false", "commit", "-qm", "fixture")
		return git("rev-parse", "HEAD")[:40]
	}
	output := func(a, b, n string) string {
		return `{"actual":"` + a + `"}
{"actual":"` + b + `"}
{"actual":"ok","metric":` + n + `,"unit":"bytes"}
`
	}
	base := commit(output("bad", "bad", "100"))
	trial := commit(output("ok", "bad", "10"))
	git("checkout", "-q", "--detach", base)
	final := commit(output("ok", "ok", "40"))
	driver := filepath.Join(t.TempDir(), "check")
	require.NoError(t, os.WriteFile(driver, []byte("#!/bin/sh\ncat >/dev/null\ntest ! -e marker || exit 3\ntouch marker\ncat results\n"), 0700))
	spec := Comparison{Root: root, Driver: driver, Base: base, Trials: []string{trial}, Final: final, Runs: 3, Unit: "bytes", Target: 50, Metric: "size", Cases: []TrialCase{
		{"reported", "original", "first", "ok"}, {"batch", "related", "second", "ok"}, {"size", "benchmark", "third", "ok"},
	}}
	report, err := CompareTrials(t.Context(), spec)
	require.NoError(t, err)
	require.True(t, report.Achieved)
	require.False(t, report.Results[1].Qualified)
	require.False(t, report.Results[1].MeetsGoal)
	require.True(t, report.Results[2].RootFixed)
	require.Equal(t, -60., *report.Results[2].Delta)
	require.Equal(t, "", git("status", "--porcelain"))
	spec.Target = 30
	report, err = CompareTrials(t.Context(), spec)
	require.NoError(t, err)
	require.False(t, report.Achieved)
	spec.Final = trial
	_, err = CompareTrials(t.Context(), spec)
	require.Error(t, err)
	spec.Final = ""
	spec.Cases[1].Input = "first"
	_, err = CompareTrials(t.Context(), spec)
	require.Error(t, err)
}

func TestCompareDriverEvidenceRejectsAmbiguity(t *testing.T) {
	var d trialDecision
	require.NoError(t, DecodeEvidence([]byte(`{"actual":"ok","metric":12,"unit":"ms"}`), &d))
	require.Equal(t, 12., *d.Metric)
	for _, bad := range []string{`{"actual":"wrong","Actual":"ok"}`, `{"metric":10,"metric":2}`, `{"actual":"ok"}{}`, `{"metric":3,"metirc":4}`} {
		require.Error(t, DecodeEvidence([]byte(bad), &d))
	}
}
