package cli

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	qarelease "github.com/insajin/autopus-adk/pkg/qa/release"
	qarun "github.com/insajin/autopus-adk/pkg/qa/run"
)

func TestQACoverageRunStatistics(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runPath := filepath.Join(dir, "run-index.json")
	index := qarun.Index{Lane: "fast", StartedAt: "2026-12-27T00:00:00Z", EndedAt: "2026-12-27T00:12:00Z"}
	for i, s := range []string{"passed", "failed", "passed", "passed", "passed", "failed", "passed", "passed", "blocked", "skipped"} {
		id := fmt.Sprintf("journey-%d", i)
		index.Checks = append(index.Checks, qarun.IndexCheck{JourneyID: id, Status: s})
		index.AdapterResults = append(index.AdapterResults, qarun.AdapterResult{JourneyID: id, Status: s})
	}
	index.Checks = append(index.Checks, qarun.IndexCheck{JourneyID: "journey-1", Status: "passed"})
	stats := func(index qarun.Index) map[string]any {
		writeJSONFile(t, runPath, index)
		cmd := newQACmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"coverage", "--run-index", runPath, "--project-dir", dir, "--json"})
		require.NoError(t, cmd.Execute())
		data := decodeJSONMap(t, out.Bytes())["data"].(map[string]any)
		require.Contains(t, data, "run_statistics")
		return data["run_statistics"].(map[string]any)
	}
	observed := stats(index)
	require.Equal(t, float64(10), observed["total"])
	require.Equal(t, float64(8), observed["executed"])
	require.Equal(t, float64(2), observed["unexecuted"])
	require.Equal(t, float64(2), observed["failed"])
	require.Equal(t, float64(80), observed["execution_percent"])
	require.Equal(t, float64(25), observed["defect_detection_percent"])
	require.Equal(t, float64(720), observed["elapsed_seconds"])
	empty := stats(qarun.Index{})
	for _, k := range []string{"execution_percent", "defect_detection_percent", "elapsed_seconds"} {
		require.Contains(t, empty, k)
		require.Nil(t, empty[k])
	}
}

func TestQACoverageUnverifiedJourney(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runPath := filepath.Join(dir, "run-index.json")
	releasePath := filepath.Join(dir, "release-index.json")
	writeJSONFile(t, runPath, qarun.Index{
		Lane:   "fast",
		Checks: []qarun.IndexCheck{{JourneyID: "login", Status: "blocked"}},
	})
	writeJSONFile(t, releasePath, qarelease.Index{
		Verification: "unverified", LaneRows: []qarelease.LaneRow{{
			Lane: "browser-staging", Journeys: []qarelease.JourneyResult{{ID: "login", Status: "unverified", Required: true}},
		}},
	})
	p, err := buildQACoveragePayload(qaCoverageOptions{ProjectDir: dir, RunIndexPath: runPath, ReleaseIndexPath: releasePath})
	require.NoError(t, err)
	require.Equal(t, "unverified", p.Status)
	require.Equal(t, 2, p.Summary.JourneyCount)
	require.Equal(t, 0, p.Summary.FailedCheckCount)
	require.Equal(t, "browser-staging", p.Journeys[1].Lane)
	require.Equal(t, "unverified", p.Journeys[1].Status)
}

func TestQACoverageManualInventory(t *testing.T) {
	d := qaExecProject(t, qaExecCases+`  - id: inspect
    kind: edge
    ac: AC-3
    title: Check paper copies
    given: printer
    when: print
    then: readable
    automation: {type: manual, reason: physical device}
`)
	cmd := newQACmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"coverage", "--project-dir", d, "--json"})
	require.NoError(t, cmd.Execute())
	data := decodeJSONMap(t, out.Bytes())["data"].(map[string]any)
	require.Equal(t, []any{"INTENT-hello/inspect"}, data["manual_cases"])
}
