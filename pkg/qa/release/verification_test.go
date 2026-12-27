package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// A required journey missing its capability used to turn the entire release into
// a warning with exit 0 even when the lane published no evidence.
func TestRequiredJourneysBlockSkippedAndFailed(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, command, extra, verdict string
	}{
		{"passed", "version", "", "passed"},
		{"skipped", "version", "profile_requirements: {capabilities: [missing-service]}", "unverified"},
		{"mismatch", "unknown-command", "", "failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			folder := filepath.Join(dir, ".autopus", "qa", "journeys")
			require.NoError(t, privatedir.Ensure(folder))
			for id, script := range map[string]string{"control": "version", "checkout": tc.command} {
				extra := ""
				if id == "checkout" {
					extra = tc.extra
				}
				body := fmt.Sprintf(`id: %s
title: fixture
surface: cli
lanes: [fast]
adapter: {id: custom-command}
command: {argv: [go, %s]}
checks: [{id: smoke, type: unit_test}]
%s
`, id, script, extra)
				require.NoError(t, privatedir.WriteFile(folder, id+".yaml", []byte(body)))
			}
			p, err := Execute(Options{ProjectDir: dir, Profile: "prelaunch"})
			if tc.verdict == "passed" {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ErrReleaseBlocked)
			}
			raw, err := os.ReadFile(filepath.Join(dir, p.ReleaseIndexPath))
			require.NoError(t, err)
			var result Index
			require.NoError(t, json.Unmarshal(raw, &result))
			require.Equal(t, tc.verdict, result.Verification)
			statuses := map[string]string{}
			for _, j := range result.LaneRows[0].Journeys {
				statuses[j.ID] = j.Status
			}
			require.Equal(t, map[string]string{"control": "passed", "checkout": tc.verdict}, statuses)
		})
	}
}

func TestReleaseJourneyPinsAndFailurePriority(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeReleaseJourney(t, dir, "smoke", "fast", "custom-command", []string{"go", "version"})
	opts := Options{ProjectDir: dir, RequiredJourneys: []string{"fast/smoke", "fast/login", "fast/login", "mobile-readiness/install"}}
	plan, err := BuildPlan(opts)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"fast/smoke", "fast/login", "mobile-readiness/install"}, plan.RequiredJourneys)
	opts.CheckExec = func() (string, error) { return "failed", errors.New("exec case upload failed") }
	index, err := Execute(opts)
	require.ErrorIs(t, err, ErrReleaseBlocked)
	require.Equal(t, "failed", index.Verification)
	require.Equal(t, "failed", index.ExecVerification)
	require.Contains(t, index.Blockers[len(index.Blockers)-1].Reason, "upload")
	require.Equal(t, []JourneyResult{{ID: "install", Required: true, Status: "unverified"}}, findLaneRow(t, index.LaneRows, "mobile-readiness").Journeys)
	opts.RequiredJourneys = []string{"invalidlane/login"}
	_, err = BuildPlan(opts)
	require.ErrorContains(t, err, "--require-journey")
}
