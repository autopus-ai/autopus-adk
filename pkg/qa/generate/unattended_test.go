package generate

import (
	"context"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/stretchr/testify/require"
)

func TestRequestRejectsManualOrMissingCriteriaBeforePublication(t *testing.T) {
	input := `schema_version: qamesh.test-scenarios.v1
spec: SPEC-X
cases:
  - id: check-response
    ac: AC-1
    kind: happy
    title: Result
    given: a test project
    when: running a check
    then: the command succeeds
    automation:
      type: command
      check: {argv: [go, test, ./...]}
`
	for _, tc := range []struct {
		draft, extra string
		ok           bool
	}{
		{input, "", true},
		{strings.Replace(input, "type: command\n      check: {argv: [go, test, ./...]}", "type: manual\n      reason: inspect by hand", 1), "", false},
		{input, "\n### AC-2: Another check\nGiven test\nWhen run\nThen ok\n", false},
	} {
		dir := projectX(t, "### AC-1: Result\nGiven test\nWhen run\nThen ok\n"+tc.extra)
		report, err := Run(context.Background(), Options{ProjectDir: dir, SpecID: specX, Target: agentexec.TargetClaude, Runner: &fakeRunner{stdout: fenced(tc.draft)}, RequireRunnable: true})
		require.NoError(t, err)
		if tc.ok {
			require.Len(t, report.Written, 1)
		} else {
			require.NotEmpty(t, report.Rejected)
			require.Empty(t, report.Written)
		}
	}
}
