package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/qa/autopilot"
	"github.com/insajin/autopus-adk/pkg/qa/generate"
	qaloop "github.com/insajin/autopus-adk/pkg/qa/loop"
	"github.com/insajin/autopus-adk/pkg/qa/promote"
	"github.com/insajin/autopus-adk/pkg/qa/scenario"
)

func fakeQAGoDeps(order *[]string) autopilot.Deps {
	return autopilot.Deps{
		Generate: func(_ context.Context, o generate.Options) (generate.Report, error) {
			*order = append(*order, "generate")
			return generate.Report{Spec: o.SpecID, Criteria: 1, Written: []string{"a.yaml"}, Scenarios: []string{"a"},
				Coverage: []generate.CriterionCoverage{{ID: "AC-1", Status: "covered_by_user_scenario", Refs: []string{"scenario:a"}}}}, nil
		},
		Promote: func(string, promote.Options) (promote.Report, error) {
			*order = append(*order, "promote")
			return promote.Report{}, nil
		},
		Compile: func(string, bool) (scenario.Result, error) {
			*order = append(*order, "compile")
			return scenario.Result{}, nil
		},
		Loop: func(context.Context, qaloop.Options) (qaloop.Report, error) {
			*order = append(*order, "loop")
			return qaloop.Report{RunID: "qaloop-1", StopReason: qaloop.StopPassed, Branch: "autopus/qa-loop/qaloop-1"}, nil
		},
	}
}

func execQAGo(t *testing.T, stdin string, args ...string) (string, []string, error) {
	t.Helper()
	var order []string
	cmd := newQAGoCmdWith(fakeQAGoDeps(&order))
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(append(args, "--agent", "claude", "--lane", "fast", "--project-dir", t.TempDir()))
	err := cmd.Execute()
	return out.String(), order, err
}

func TestQAGoCmd_AsksBeforePromotingAndRunsOnYes(t *testing.T) {
	t.Parallel()
	out, order, err := execQAGo(t, "y\n", "SPEC-X")
	require.NoError(t, err)
	assert.Equal(t, []string{"generate", "promote", "compile", "loop"}, order)
	assert.Contains(t, out, "AC-1")
	assert.Contains(t, out, "promote these candidates and run the loop?")
	assert.Contains(t, out, "next: review and merge autopus/qa-loop/qaloop-1")
}

func TestQAGoCmd_NoAnswerStopsBeforePromotion(t *testing.T) {
	t.Parallel()
	_, order, err := execQAGo(t, "", "SPEC-X")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--auto")
	assert.Equal(t, []string{"generate"}, order)
}

func TestQAGoCmd_JSONRunsUnattended(t *testing.T) {
	t.Parallel()
	_, order, err := execQAGo(t, "", "SPEC-X", "--json")
	require.NoError(t, err)
	assert.Equal(t, []string{"generate", "promote", "compile", "loop"}, order)
}

func TestQAGoCmd_WithoutSpecSkipsGeneration(t *testing.T) {
	t.Parallel()
	_, order, err := execQAGo(t, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"compile", "loop"}, order)
}

// A resumed run with nothing new to commit points at the branch it resumed.
func TestQAGoCmd_ResumeNamesTheResumedBranchToMerge(t *testing.T) {
	t.Parallel()
	var order []string
	deps := fakeQAGoDeps(&order)
	deps.LatestBranch = func(string) string { return "autopus/qa-loop/qaloop-0" }
	deps.Loop = func(_ context.Context, o qaloop.Options) (qaloop.Report, error) {
		order = append(order, "loop:"+o.BaseRef)
		return qaloop.Report{RunID: "qaloop-1", StopReason: qaloop.StopPassed, Branch: "autopus/qa-loop/qaloop-1",
			BranchDeleted: true, ResumedFrom: o.BaseRef}, nil
	}
	cmd := newQAGoCmdWith(deps)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--resume", "--agent", "claude", "--lane", "fast", "--project-dir", t.TempDir()})
	require.NoError(t, cmd.Execute())
	assert.Equal(t, []string{"loop:autopus/qa-loop/qaloop-0"}, order)
	assert.Contains(t, out.String(), "next: review and merge autopus/qa-loop/qaloop-0")
}

func TestQAGoBrowserRejectsRemoteBeforeAgent(t *testing.T) {
	cmd := newQAGoCmd()
	cmd.SetArgs([]string{"--agent", "claude", "--request", "Check signup", "--browser", "https://example.com", "--json", "--project-dir", t.TempDir()})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	require.Error(t, cmd.Execute())
	require.Contains(t, out.String(), "loopback")
}
