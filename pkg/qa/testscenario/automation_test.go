package testscenario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const manualCase = `schema_version: qamesh.test-scenarios.v1
spec: INTENT-home
cases:
  - id: home
    ac: AC-1
    kind: happy
    then: welcome
    automation: {type: manual, reason: inspect the page}
`

func TestOnlyMatchingManualCasesLoadReviewedAutomation(t *testing.T) {
	root := t.TempDir()
	writeDocument(t, root, DirRel, "home.yaml", manualCase)
	writeDocument(t, root, CandidatesDirRel, "home.yaml", manualCase)
	mapped := strings.Replace(manualCase, "type: manual, reason: inspect the page", "type: exec, exec: {argv: [./app], expect: {stdout_contains: [welcome]}}", 1)
	writeDocument(t, root, filepath.Join("qa", "automation", "home.yaml"), "home.yaml", mapped)
	docs, err := LoadDir(root)
	require.NoError(t, err)
	require.Equal(t, "exec", docs[0].Cases[0].Automation.Type)
	candidates, err := LoadCandidates(root)
	require.NoError(t, err)
	require.Equal(t, "manual", candidates[0].Cases[0].Automation.Type)
	writeDocument(t, root, DirRel, "home.yaml", strings.Replace(manualCase, "welcome", "login", 1))
	_, err = LoadDir(root)
	require.ErrorContains(t, err, "stale")
}

func TestMappingRejectsSymlinks(t *testing.T) {
	for _, parent := range []bool{true, false} {
		root := t.TempDir()
		writeDocument(t, root, DirRel, "home.yaml", manualCase)
		dst := filepath.Join(root, "qa", "automation")
		require.NoError(t, os.MkdirAll(filepath.Dir(dst), 0755))
		if !parent {
			dst = filepath.Join(dst, "home.yaml", "home.yaml")
			require.NoError(t, os.MkdirAll(filepath.Dir(dst), 0755))
		}
		require.NoError(t, os.Symlink(t.TempDir(), dst))
		_, err := LoadDir(root)
		require.Error(t, err)
	}
}

func TestAutomateVerifiedGUIOnly(t *testing.T) {
	root := t.TempDir()
	writeDocument(t, root, DirRel, "home.yaml", manualCase)
	writeDocument(t, root, ".autopus/qa/journeys", "home.yaml", `id: home
title: home
surface: frontend
lanes: [browser-staging]
adapter: {id: playwright}
command: {argv: ["npm", "exec", "playwright", "test"], cwd: ., timeout: 60s}
checks: [{id: home-check, type: deterministic, expected: {exit_code: 0}}]
source_refs: {source_spec: INTENT-home, acceptance_refs: [AC-1]}
`)
	writeDocument(t, root, ".autopus/qa/capture", "autopus-capture.fixture.cjs", "module.exports = {};")
	writeDocument(t, root, ".autopus/qa/scenarios", "welcome.yaml", `schema_version: qamesh.scenario.v2
id: welcome
title: home
journey: home
origin: http://127.0.0.1:3000
intent_source: acceptance
spec: INTENT-home
acceptance_refs: [AC-1]
screens:
  - id: home
    path: /
    steps:
      - click: {role: button, name: Show}
      - expect_text: Welcome
        ac: AC-1
`)
	for _, mapping := range []string{
		"home: {type: gui, scenario: absent}",
		"home: {type: exec, exec: {argv: [./app]}}",
		"home: {type: gui, scenario: welcome, unexpected: true}",
		"unknown: {type: gui, scenario: welcome}",
		"home: {type: gui, scenario: welcome}\n---\n{}",
	} {
		_, _, err := Automate(root, "home.yaml", []byte(mapping), true)
		require.Error(t, err)
	}
	mapping := []byte("home: {type: gui, scenario: welcome}")
	_, _, err := Automate(root, "home.yaml", mapping, true)
	require.NoError(t, err)
	docs, err := LoadDir(root)
	require.NoError(t, err)
	require.Equal(t, "welcome", docs[0].Cases[0].Automation.Scenario)
	_, _, err = Automate(root, "home.yaml", mapping, true)
	require.ErrorContains(t, err, "already automated")
}

func TestAmbiguousHuntFilenameCannotAttachTwice(t *testing.T) {
	root := t.TempDir()
	writeDocument(t, root, "qa/regressions", "hunt-login.yaml", manualCase)
	files, err := ActiveFiles(root)
	require.NoError(t, err)
	require.Equal(t, []string{"qa/regressions/hunt-login.yaml"}, files)
	writeDocument(t, root, DirRel, "hunt-login.yaml", manualCase)
	_, err = ActiveFiles(root)
	require.ErrorContains(t, err, "ambiguous")
}
