package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDoctorStrictAndWorkspace(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a", "b", "skip"} {
		dir := filepath.Join(root, name)
		require.NoError(t, exec.Command("git", "init", "-q", dir).Run())
		if name != "skip" {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "autopus.yaml"), []byte("mode: ["), 0600))
		}
	}
	for _, tc := range []struct {
		args                    []string
		strict, json, workspace bool
	}{
		{[]string{"--json"}, false, true, false},
		{[]string{"--strict"}, true, false, false},
		{[]string{"--strict", "--format=json"}, true, true, false},
		{[]string{"--workspace", "--strict", "--json"}, true, true, true},
		{[]string{"--workspace"}, false, false, true},
	} {
		dir := root
		if !tc.workspace {
			dir = filepath.Join(root, "a")
		}
		cmd := NewRootCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"doctor", "--dir", dir}, tc.args...))
		err := cmd.Execute()
		if tc.strict {
			require.Error(t, err)
			require.True(t, isAlreadyReported(err))
		} else {
			require.NoError(t, err)
		}
		if tc.json {
			var result struct {
				Status string
				Data   struct {
					OverallOK    bool `json:"overall_ok"`
					Repositories []struct{ Path, Status string }
					Skipped      []struct{ Path string }
				}
			}
			require.NoError(t, json.Unmarshal(out.Bytes(), &result))
			require.Equal(t, "error", result.Status)
			require.False(t, result.Data.OverallOK)
			if tc.workspace {
				require.Len(t, result.Data.Repositories, 2)
				require.Equal(t, "error", result.Data.Repositories[1].Status)
				require.Len(t, result.Data.Skipped, 1)
				require.Equal(t, "skip", result.Data.Skipped[0].Path)
			}
		} else {
			require.Contains(t, out.String(), "FAIL")
			if tc.workspace {
				require.Contains(t, out.String(), "[b]")
			}
		}
	}
}

func TestDoctorUpdateComparison(t *testing.T) {
	var out bytes.Buffer
	before := []jsonCheck{{ID: "fix", Status: "fail"}, {ID: "same", Status: "warn"}, {ID: "missing", Status: "fail"}, {ID: "new", Status: "pass"}}
	after := []jsonCheck{{ID: "fix", Status: "pass"}, {ID: "same", Status: "warn"}, {ID: "new", Status: "fail"}}
	printDoctorComparison(&out, before, after)
	for _, want := range []string{"resolved: fix", "unchanged: same", "new: new", "unverified: missing"} {
		require.Contains(t, out.String(), want)
	}
}

func TestDoctorStrictWarnings(t *testing.T) {
	r := doctorJSONReport{status: jsonStatusWarn, checks: []jsonCheck{{Status: "warn"}}}
	r.finalize()
	require.Equal(t, jsonStatusWarn, r.status)
	require.NoError(t, doctorExit(true, r.status == jsonStatusError))
	r.checks = append(r.checks, jsonCheck{Status: "fail"})
	r.finalize()
	require.Error(t, doctorExit(true, r.status == jsonStatusError))
}
