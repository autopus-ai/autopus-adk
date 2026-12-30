package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/insajin/autopus-adk/pkg/qa/intent"
	"github.com/stretchr/testify/require"
)

func TestQAGoRequestRejectsManualOrMissingCriteriaBeforePublication(t *testing.T) {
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
		dir := t.TempDir()
		const request = "Check the result"
		id := intent.DefaultID(request)
		acceptance := "### AC-1: Result\nGiven test\nWhen run\nThen ok\n" + tc.extra
		draft := strings.Replace(tc.draft, "SPEC-X", id, 1)
		// Exercise both agent calls and promotion through the public command.
		agent := `import sys
fence = chr(96) * 3
if "<<<REQUEST" in sys.stdin.read():
    print(fence+"acceptance", sys.argv[1], fence, fence+"intent-questions", "[]", fence, sep="\n")
else:
    print(fence+"yaml", sys.argv[2], fence, sep="\n")`
		argv, err := json.Marshal([]string{"python3", "-c", agent, acceptance, draft})
		require.NoError(t, err)
		t.Setenv(agentexec.OverrideEnv, string(argv))
		cmd := newQAGoCmd()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)
		cmd.SetArgs([]string{"--request", request, "--agent", "claude", "--no-loop", "--json", "--project-dir", dir})
		err = cmd.Execute()
		target := filepath.Join(dir, ".autopus", "qa", "test-scenarios", id+".yaml")
		if tc.ok {
			require.NoError(t, err, buf.String())
			require.FileExists(t, target)
		} else {
			require.Error(t, err)
			require.Contains(t, buf.String(), "qa_generate_incomplete")
			require.NoFileExists(t, target)
		}
	}
}
