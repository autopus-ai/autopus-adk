package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/absent"
)

func runVerifyAbsentCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := NewRootCmd()
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(append([]string{"verify", "absent"}, args...))
	err := root.Execute()
	return out.String(), err
}

// Each verdict reaches the process as its own exit status, so a script
// cannot read a usage error or a broken detector as "absent" or "present".
func TestVerifyAbsentCmd_ExitCodePerVerdict(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("detectors run in /bin/sh; skipped is not verification")
	}
	dir := t.TempDir()
	has, none := filepath.Join(dir, "has.txt"), filepath.Join(dir, "none.txt")
	require.NoError(t, os.WriteFile(has, []byte("NEEDLE\n"), 0o600))
	require.NoError(t, os.WriteFile(none, []byte("hay\n"), 0o600))

	out, err := runVerifyAbsentCLI(t, "--detector", "grep -n NEEDLE {}", "--control", has, "--target", none)
	require.NoError(t, err, out)
	assert.Contains(t, out, "verdict: absent")

	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"present", []string{"--detector", "grep -n NEEDLE {}", "--control", has, "--target", has}, absent.ExitPresent, "verdict: present"},
		{"usage", []string{"--detector", "grep -n NEEDLE {}", "--target", none}, absent.ExitUsage, "at least one --control"},
		{"unknown flag", []string{"--detecter", "grep -n NEEDLE {}", "--control", has, "--target", none}, absent.ExitUsage, "unknown flag"},
		{"bad duration", []string{"--timeout", "5x", "--detector", "grep -n NEEDLE {}", "--control", has, "--target", none}, absent.ExitUsage, "timeout"},
		{"positional", []string{"--detector", "grep -n NEEDLE {}", "--control", has, "--target", none, "extra"}, absent.ExitUsage, "unexpected argument"},
		{"control failed", []string{"--detector", "grep -n NEEDEL {}", "--control", has, "--target", none}, absent.ExitControlFailed, "control-failed"},
		{"detector error", []string{"--detector", "grep -n NEEDLE {}", "--control", has, "--target", none + ".missing"}, absent.ExitDetectorError, "detector-error"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := runVerifyAbsentCLI(t, c.args...)
			require.Error(t, err, out)
			assert.Equal(t, c.code, exitCodeForError(err))
			assert.Contains(t, out+err.Error(), c.want)
		})
	}

	out, err = runVerifyAbsentCLI(t, "--json", "--hit", "count", "--detector", "grep -c NEEDLE {}", "--control", has, "--target", none)
	require.NoError(t, err, out)
	var rep absent.Report
	require.NoError(t, json.Unmarshal([]byte(out), &rep), out)
	assert.Equal(t, absent.VerdictAbsent, rep.Verdict)
	assert.Equal(t, absent.RuleCount, rep.Rule)
}
