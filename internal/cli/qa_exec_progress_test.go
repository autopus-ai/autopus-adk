package cli

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQAExecProgressAndReports(t *testing.T) {
	root := qaExecProject(t, qaExecCases)
	out, err := runQAExecCLI(t, root, "--resume")
	require.Error(t, err)
	require.Contains(t, out, "no previous")
	out, err = runQAExecCLI(t, root, "--all", "--json", "--junit", "reports/test.xml")
	require.Error(t, err)
	var report struct {
		Passed, Failed int
		Cases          []struct{ ID, Status string }
	}
	require.NoError(t, json.Unmarshal([]byte(out), &report), out)
	require.Equal(t, 1, report.Passed)
	require.Equal(t, 1, report.Failed)
	require.Len(t, report.Cases, 2)
	data, err := os.ReadFile(filepath.Join(root, "reports/test.xml"))
	require.NoError(t, err)
	var x struct {
		Tests []struct {
			Failure *string `xml:"failure"`
		} `xml:"testcase"`
	}
	require.NoError(t, xml.Unmarshal(data, &x))
	require.Len(t, x.Tests, 2)
	require.Nil(t, x.Tests[0].Failure)
	require.NotNil(t, x.Tests[1].Failure)
	out, err = runQAExecCLI(t, root, "--failed", "--json")
	require.Error(t, err)
	require.NoError(t, json.Unmarshal([]byte(out), &report), out)
	require.Len(t, report.Cases, 1)
	require.Equal(t, "greets-wrongly", report.Cases[0].ID)
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte(qaExecProduct+"\n"), 0644))
	out, err = runQAExecCLI(t, root, "--resume")
	require.Error(t, err)
	require.Contains(t, out, "changed")
}

func TestQAExecProgressResumesPartialRun(t *testing.T) {
	root := qaExecProject(t, strings.ReplaceAll(qaExecCases, "hi you", "hello you"))
	out, err := runQAExecCLI(t, root, "--all")
	require.NoError(t, err, out)
	file := filepath.Join(root, ".autopus/runtime/qa-exec/last.json")
	var snapshot map[string]any
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &snapshot))
	snapshot["cases"] = snapshot["cases"].([]any)[:1]
	snapshot["complete"] = false
	partial, err := json.Marshal(snapshot)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file, partial, 0600))
	out, err = runQAExecCLI(t, root, "--resume", "--json")
	require.NoError(t, err, out)
	var got struct{ Passed, Resumed int }
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, 2, got.Passed)
	require.Equal(t, 1, got.Resumed)
}

func TestQAExecProgressRejectsForeignReport(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	report := filepath.Join(root, "test.xml")
	require.NoError(t, os.WriteFile(report, []byte("keep"), 0644))
	_, err := runQAExecCLI(t, root, "--all", "--junit", "test.xml")
	require.Error(t, err)
	data, err := os.ReadFile(report)
	require.NoError(t, err)
	require.Equal(t, "keep", string(data))
	if err := os.Symlink(outside, filepath.Join(root, "redirect")); err != nil {
		t.Skip(err)
	}
	require.NoError(t, os.Symlink(report, filepath.Join(root, "alias.xml")))
	for _, path := range []string{"redirect/out.xml", "alias.xml", "../out.xml"} {
		_, err = runQAExecCLI(t, root, "--all", "--junit", path)
		require.Error(t, err)
	}
	_, err = runQAExecCLI(t, root, "--all", "--junit", "safe.xml")
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(root, "safe.xml"))
}

func TestIntentTraceActualEvidence(t *testing.T) {
	root := qaExecProject(t, strings.ReplaceAll(qaExecCases, "hi you", "hello you"))
	dir := filepath.Join(root, ".autopus/specs/INTENT-hello")
	require.NoError(t, os.MkdirAll(dir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "acceptance.md"), []byte("### AC-1: World\nThen hello world\n### AC-2: You\nThen hello you\n"), 0644))
	run := func(sub string, args ...string) (string, error) {
		cmd := NewRootCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"intent", sub, "INTENT-hello", "--project-dir", root, "--json"}, args...))
		err := cmd.ExecuteContext(context.Background())
		return out.String(), err
	}
	out, err := run("verify")
	require.Error(t, err)
	require.Contains(t, out, "missing")
	for _, id := range []string{"AC-1", "AC-2"} {
		out, err = run("trace", "--ac", id, "--source", "main.go")
		require.NoError(t, err, out)
	}
	out, err = run("verify")
	require.Error(t, err)
	require.Contains(t, out, "unverified")
	out, err = runQAExecCLI(t, root, "--all")
	require.NoError(t, err, out)
	out, err = run("verify")
	require.NoError(t, err, out)
	require.Contains(t, out, "greets-wrongly")
	require.Contains(t, out, "passed")
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte(qaExecProduct+"\n"), 0644))
	out, err = run("verify")
	require.Error(t, err, out)
	require.Contains(t, out, "stale")
}

func TestQAExecSingleUpdatesLatestEvidence(t *testing.T) {
	root := qaExecProject(t, qaExecCases)
	out, err := runQAExecCLI(t, root, "--file", ".autopus/qa/test-scenarios/hello.yaml", "--case", "greets-wrongly", "--json")
	require.Error(t, err)
	require.True(t, json.Valid([]byte(out)), out)
	out, err = runQAExecCLI(t, root, "--resume", "--json")
	require.Error(t, err)
	var report struct{ Resumed, Passed, Failed int }
	require.NoError(t, json.Unmarshal([]byte(out), &report), out)
	require.Equal(t, 1, report.Resumed)
	require.Equal(t, 1, report.Failed)
	require.Equal(t, 1, report.Passed)
}

func TestIntentTraceManualEvidence(t *testing.T) {
	root := qaExecProject(t, qaExecCases)
	dir := filepath.Join(root, ".autopus/specs/INTENT-manual")
	require.NoError(t, os.MkdirAll(dir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "acceptance.md"), []byte("### AC-1: button\nThen opens\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "checks.md"), []byte("click button"), 0644))
	add := []string{"--ac", "AC-1", "--source", "main.go", "--test", "checks.md", "--evidence", "proof.json"}
	run := func(sub string, args ...string) (string, error) {
		cmd := NewRootCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"intent", sub, "INTENT-manual", "--project-dir", root}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	file := filepath.Join(root, "proof.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"spec":"INTENT-manual","ac":"AC-1","status":"failed","detail":"closed"}`), 0644))
	_, err := run("trace", add...)
	require.Error(t, err)
	require.NoError(t, os.WriteFile(file, []byte(`{"spec":"INTENT-manual","ac":"AC-1","status":"passed","detail":"opened"}`), 0644))
	out, err := run("trace", add...)
	require.NoError(t, err, out)
	out, err = run("verify")
	require.NoError(t, err, out)
	require.Contains(t, out, "proof.json")
	require.NoError(t, os.WriteFile(file, []byte("tampered"), 0644))
	out, err = run("verify")
	require.Error(t, err)
	require.Contains(t, out, "stale")
}
