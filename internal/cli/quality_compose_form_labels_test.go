package cli

// SPEC-MODELUX-002 T3 (REQ-MUX2-05, REQ-MUX2-06; acceptance S4, S5, S6, S14):
// every form option names the cells its candidate binding resolves with the
// run's snapshot, through the functions the table and the generators call.

import (
	"context"
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

// newComposeLabelRun is a real session over fixture whose table was last
// drawn with catalog, the state every label of a form run reads.
func newComposeLabelRun(t *testing.T, fixture, catalog string) *composeSessionPlanner {
	t.Helper()
	dir, cfg := composeSessionProject(t, fixture)
	session := newComposeSession(dir, cfg, composeSessionSources(t), "ko", composeSessionFile, nil)
	session.shared.snapshot = composeTableSnapshot(t, catalog)
	return session.Planner.(*composeSessionPlanner)
}

func composeToolNamed(t *testing.T, platform string) qualityModelTool {
	t.Helper()
	for _, tool := range qualityModelTools {
		if tool.platform == platform {
			return tool
		}
	}
	t.Fatalf("no tool %q", platform)
	return qualityModelTool{}
}

func TestComposeLabels_AllToolsGroupOptionsNameEachToolsCells(t *testing.T) {
	planner := newComposeLabelRun(t, "D", "CAT-A")
	labeler := newComposeAllToolsLabeler(planner)
	options := labeler.groupOptions(planner.Start(), composeRoleGroups[0], "그대로")
	assert.Equal(t, []string{"", "fable", "opus", "sonnet", "haiku"}, composeOptionValues(options))
	assert.Equal(t, "그대로 — sonnet", options[0].label)
	for _, opt := range options[1:] {
		assert.Contains(t, opt.label, "Codex: 세션 모델")
		assert.Contains(t, opt.label, "Claude Code: ")
	}
}

func TestComposeLabels_CodexToolGroupOptions(t *testing.T) {
	for _, catalog := range []string{"CAT-A", "CAT-B", "CAT-C", "CAT-D"} {
		planner := newComposeLabelRun(t, "D", catalog)
		tool := composeToolNamed(t, "codex")
		labeler := newComposeToolLabeler(planner.run, tool)
		start := planner.run.toolStart(tool)
		for _, group := range composeRoleGroups {
			options := labeler.groupOptions(start, group, "그대로")
			assert.Contains(t, options[0].label, "세션 모델")
			for _, item := range options[1:] {
				assert.Equal(t, "세션 모델  ["+item.value+"]", item.label)
			}
		}
	}
}

func TestComposeLabels_ClaudeToolAgentListAndValues(t *testing.T) {
	planner := newComposeLabelRun(t, "D", "CAT-A")
	tool := composeToolNamed(t, "claude-code")
	labeler := newComposeToolLabeler(planner.run, tool)
	working := planner.run.toolStart(tool)
	assert.Equal(t, "reviewer — opus (세션 모델)", labeler.agentEntry(working, "reviewer"))
	assert.Equal(t, "frontend-specialist — sonnet (세션 모델)", labeler.agentEntry(working, "frontend-specialist"))
	working["frontend-specialist"] = "haiku"
	assert.Equal(t, "frontend-specialist — haiku (세션 모델)", labeler.agentEntry(working, "frontend-specialist"))
}

func TestComposeLabels_AllToolsAgentEntry(t *testing.T) {
	planner := newComposeLabelRun(t, "D", "CAT-A")
	labeler := newComposeAllToolsLabeler(planner)
	assert.Equal(t, "reviewer — opus (Claude Code: 세션 모델 | Codex: 세션 모델)", labeler.agentEntry(planner.Start(), "reviewer"))
}

// S14, oracle: for D and R, both tool tabs, and every group and tier, each
// label is what the real adapters generate from that option's candidate
// with the same snapshot; each candidate generates only its tab's tool.
func TestComposeLabels_OracleLabelsEqualRealGeneration(t *testing.T) {
	for _, fixture := range []string{"D", "R"} {
		planner := newComposeLabelRun(t, fixture, "CAT-A")
		snapshot := planner.run.snapshot
		for _, platform := range []string{"claude-code", "codex"} {
			tool := composeToolNamed(t, platform)
			labeler := newComposeToolLabeler(planner.run, tool)
			start := planner.run.toolStart(tool)
			for _, group := range composeRoleGroups {
				options := labeler.groupOptions(start, group, "그대로")
				for _, option := range options[1:] {
					next := maps.Clone(start)
					for _, agent := range group.Agents {
						next[agent] = option.value
					}
					dir := t.TempDir()
					_, err := driftAdapterFor(platform, dir, snapshot).Generate(context.Background(), planner.run.toolCandidate(tool)(next))
					require.NoError(t, err, "%s %s %s", fixture, platform, option.label)
					var cells []string
					for _, agent := range group.Agents {
						cell := composeGeneratedLabelCell(t, dir, platform, agent)
						if !containsOMPString(cells, cell) {
							cells = append(cells, cell)
						}
					}
					assert.Equal(t, strings.Join(cells, " / ")+"  ["+option.value+"]", option.label,
						"%s %s %s", fixture, platform, group.en)
				}
			}
		}
	}
}

// composeGeneratedLabelCell reads one agent's generated model and effort in
// the label notation.
func composeGeneratedLabelCell(t *testing.T, dir, platform, agent string) string {
	t.Helper()
	if platform == "claude-code" {
		v := readComposeTableClaudeProfile(t, dir, agent)
		assert.Empty(t, v.effort)
		if v.model != "inherit" {
			return v.model
		}
	} else {
		assert.Equal(t, config.CodexProfile{}, readComposeCodexProfile(t, dir, agent))
	}
	return "세션 모델"
}

func composeOptionValues[T comparable](options []composeOption[T]) []T {
	values := make([]T, 0, len(options))
	for _, option := range options {
		values = append(values, option.value)
	}
	return values
}
