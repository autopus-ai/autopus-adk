package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQAExecChangedIsolation(t *testing.T) {
	cases := strings.NewReplacer("ac: AC-1", "ac: AC-1\n    paths: [greetings/]", "ac: AC-2", "ac: AC-2\n    paths: [farewell.go]").Replace(qaExecCases)
	dir := qaExecProject(t, cases)
	require.NoError(t, os.Mkdir(filepath.Join(dir, "greetings"), 0755))
	writeTestFile(t, dir, "greetings/format.go", "package greetings\n")
	writeTestFile(t, dir, "farewell.go", "package main\n")
	gitRun(t, dir, "init", "-q")
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-qm", "fixture")
	writeTestFile(t, dir, "greetings/format.go", "package greetings\nconst message = 1\n")
	out, err := runQAExecCLI(t, dir, "--all", "--json")
	require.Error(t, err)
	require.Equal(t, 1, exitCodeForError(err), out)
	last := filepath.Join(dir, ".autopus/runtime/qa-exec/last.json")
	before, err := os.ReadFile(last)
	require.NoError(t, err)
	out, err = runQAExecCLI(t, dir, "--changed", "--json")
	require.NoError(t, err, out)
	var report struct {
		Schema    string
		Selection struct {
			Reason string
			Total  int
		}
		Cases []struct{ ID, Status string }
	}
	require.NoError(t, json.Unmarshal([]byte(out), &report), out)
	require.Len(t, report.Cases, 1)
	require.Equal(t, "greets", report.Cases[0].ID)
	require.Equal(t, "passed", report.Cases[0].Status)
	require.Equal(t, 2, report.Selection.Total)
	require.Equal(t, "autopus.qa-exec.changed.v1", report.Schema)
	require.Contains(t, report.Selection.Reason, "mapped")
	changed, err := os.ReadFile(filepath.Join(dir, ".autopus/runtime/qa-exec/changed.json"))
	require.NoError(t, err)
	require.JSONEq(t, out, string(changed))
	after, err := os.ReadFile(last)
	require.NoError(t, err)
	require.Equal(t, before, after)
	out, err = runQAExecCLI(t, dir, "--resume")
	require.Error(t, err)
	require.Equal(t, 1, exitCodeForError(err), out)
	require.Contains(t, out, "2 completed")
	writeTestFile(t, dir, "unknown.go", "package main\n")
	out, err = runQAExecCLI(t, dir, "--changed")
	require.Error(t, err)
	require.Equal(t, 1, exitCodeForError(err), out)
	require.Contains(t, out, "unverified")
	require.Contains(t, out, "unknown.go")
	require.Contains(t, out, "greets-wrongly")
	for _, flag := range []string{"--all", "--resume", "--failed"} {
		_, err = runQAExecCLI(t, dir, "--changed", flag)
		require.Error(t, err)
		require.Equal(t, 2, exitCodeForError(err))
	}
}

func TestQAExecChangedUnverifiedWithoutMappings(t *testing.T) {
	dir := qaExecProject(t, strings.Split(qaExecCases, "  - id: greets-wrongly")[0])
	gitRun(t, dir, "init", "-q")
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-qm", "fixture")
	writeTestFile(t, dir, "new.go", "package main\n")
	out, err := runQAExecCLI(t, dir, "--changed", "--json")
	require.Error(t, err, out)
	require.Equal(t, 2, exitCodeForError(err))
	var report struct {
		Selection struct{ Unverified []string }
		Passed    int
	}
	require.NoError(t, json.Unmarshal([]byte(out), &report), out)
	require.Equal(t, []string{"new.go"}, report.Selection.Unverified)
	require.Equal(t, 1, report.Passed)
}

func TestQAExecChangedRefusesForeignAndLinkedReports(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, ".autopus/runtime/qa-exec")
	require.NoError(t, os.MkdirAll(state, 0700))
	name := filepath.Join(state, "changed.json")
	writeTestFile(t, state, "changed.json", "human")
	_, err := runQAExecCLI(t, dir, "--changed")
	require.Error(t, err)
	preserved, err := os.ReadFile(name)
	require.NoError(t, err)
	require.Equal(t, "human", string(preserved))
	for _, parent := range []bool{true, false} {
		root := t.TempDir()
		target := filepath.Join(root, ".autopus/runtime/qa-exec")
		source := state
		if !parent {
			target = filepath.Join(target, "changed.json")
			source = name
		}
		require.NoError(t, os.MkdirAll(filepath.Dir(target), 0700))
		if err := os.Symlink(source, target); err != nil {
			t.Skip(err)
		}
		_, err := runQAExecCLI(t, root, "--changed")
		require.Error(t, err)
		preserved, err = os.ReadFile(name)
		require.NoError(t, err)
		require.Equal(t, "human", string(preserved))
	}
}
