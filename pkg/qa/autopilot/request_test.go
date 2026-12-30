package autopilot

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/qa/acceptance"
	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/insajin/autopus-adk/pkg/qa/intent"
)

type requestAgent struct{ calls []agentexec.Request }

func (a *requestAgent) Run(_ context.Context, req agentexec.Request) (agentexec.Response, error) {
	a.calls = append(a.calls, req)
	return agentexec.Response{Stdout: "```acceptance\n### AC-1: Export\nGiven a table\nWhen exported\nThen the CSV has a header\n```\n" +
		"```intent-questions\n- id: Q1\n  criterion: AC-1\n  question: Header?\n  options: [always, optional]\n  recommended: 0\n```\n"}, nil
}

func TestPrepareRequestReusesIntentAndAnswers(t *testing.T) {
	opts := Options{ProjectDir: t.TempDir(), Agent: agentexec.TargetClaude, AgentTimeout: time.Minute}
	agent := &requestAgent{}
	id, err := PrepareRequest(t.Context(), opts, "Export CSV", agent)
	require.NoError(t, err)
	require.Len(t, agent.calls, 1)
	require.Contains(t, agent.calls[0].Prompt, "Export CSV")
	require.Equal(t, agentexec.TargetClaude, agent.calls[0].Target)
	require.Equal(t, time.Minute, agent.calls[0].Timeout)
	criteria, _, err := acceptance.ParseSpec(opts.ProjectDir, id)
	require.NoError(t, err)
	require.Len(t, criteria, 1)
	require.Contains(t, criteria[0].Then, "CSV has a header")
	_, err = intent.Answer(opts.ProjectDir, id, map[string]int{"Q1": 1}, intent.AnsweredByUser)
	require.NoError(t, err)
	again, err := PrepareRequest(t.Context(), opts, " Export CSV\n", agent)
	require.NoError(t, err)
	require.Equal(t, id, again)
	require.Len(t, agent.calls, 1)
	answers, err := intent.LoadQuestions(opts.ProjectDir, id)
	require.NoError(t, err)
	require.Len(t, answers, 1)
	require.NotNil(t, answers[0].Answer)
	require.Equal(t, 1, *answers[0].Answer)
}

func TestPrepareRequestRefusesAmbiguousInputs(t *testing.T) {
	for _, tc := range []struct {
		spec    string
		resume  bool
		request string
	}{
		{"SPEC-A", false, "Export CSV"},
		{"", true, "Export CSV"},
		{"", false, "   "},
	} {
		opts := Options{ProjectDir: t.TempDir(), SpecID: tc.spec, Resume: tc.resume}
		_, err := PrepareRequest(t.Context(), opts, tc.request, &requestAgent{})
		require.Error(t, err)
	}
}

func TestPrepareRequestPreservesUnownedFiles(t *testing.T) {
	const request = "Export CSV"
	for _, tc := range []string{"partial", "different request", "linked parent", "linked file", "linked questions"} {
		t.Run(tc, func(t *testing.T) {
			opts := Options{ProjectDir: t.TempDir()}
			dir := intent.Dir(opts.ProjectDir, intent.DefaultID(request))
			other := t.TempDir()
			sentinel := filepath.Join(other, "notes")
			if tc != "linked parent" {
				require.NoError(t, os.MkdirAll(dir, 0o755))
			}
			switch tc {
			case "linked parent":
				require.NoError(t, os.Symlink(other, filepath.Join(opts.ProjectDir, ".autopus")))
			case "partial":
				sentinel = filepath.Join(dir, "questions.json")
			case "linked file":
				require.NoError(t, os.Symlink(sentinel, filepath.Join(dir, "request.md")))
			case "different request", "linked questions":
				require.NoError(t, os.WriteFile(filepath.Join(dir, "acceptance.md"), []byte("### AC-1: Import\nThen rows appear\n"), 0o600))
				if tc == "linked questions" {
					require.NoError(t, os.WriteFile(filepath.Join(dir, "request.md"), []byte(request+"\n"), 0o600))
					require.NoError(t, os.Symlink(sentinel, filepath.Join(dir, "questions.json")))
				} else {
					sentinel = filepath.Join(dir, "request.md")
					require.NoError(t, os.WriteFile(filepath.Join(dir, "questions.json"), []byte("[]"), 0o600))
				}
			}
			require.NoError(t, os.WriteFile(sentinel, []byte("mine"), 0o600))
			_, err := PrepareRequest(t.Context(), opts, request, &requestAgent{})
			content, readErr := os.ReadFile(sentinel)
			require.NoError(t, readErr)
			require.Equal(t, "mine", string(content))
			require.Error(t, err)
			if tc == "linked parent" {
				entries, err := os.ReadDir(other)
				require.NoError(t, err)
				require.Len(t, entries, 1, "unexpected output through the parent link")
			}
		})
	}
}
