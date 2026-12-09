// Package content_test는 에이전트 콘텐츠 패키지의 테스트이다.
package content_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/content"
)

func TestConvertAgentToPlatform_Claude(t *testing.T) {
	t.Parallel()

	agent := content.AgentDefinition{
		Name:      "planner",
		Role:      "기획 전문 에이전트",
		ModelTier: "opus",
		Category:  "planning",
		Triggers:  []string{"plan"},
		Skills:    []string{"planning"},
	}

	result, err := content.ConvertAgentToPlatform(agent, "claude")
	require.NoError(t, err)
	// claude: .claude/agents/autopus/<name>.md 포맷
	assert.Contains(t, result, "planner")
	assert.Contains(t, result, "기획 전문 에이전트")
}

func TestConvertAgentToPlatform_Codex(t *testing.T) {
	t.Parallel()

	agent := content.AgentDefinition{
		Name: "planner",
		Role: "기획 전문 에이전트",
	}

	result, err := content.ConvertAgentToPlatform(agent, "codex")
	require.NoError(t, err)
	// codex: AGENTS.md 섹션 포맷
	assert.Contains(t, result, "planner")
}

func TestConvertAgentToPlatform_Gemini(t *testing.T) {
	t.Parallel()

	agent := content.AgentDefinition{
		Name: "planner",
		Role: "기획 전문 에이전트",
	}

	result, err := content.ConvertAgentToPlatform(agent, "gemini")
	require.NoError(t, err)
	// gemini: .gemini/skills/auto-agent-<name>/SKILL.md
	assert.Contains(t, result, "auto-agent-planner")
}

func TestConvertAgentToPlatform_UnknownPlatform(t *testing.T) {
	t.Parallel()

	agent := content.AgentDefinition{Name: "test"}
	_, err := content.ConvertAgentToPlatform(agent, "unknown")
	assert.Error(t, err)
}

func TestLoadAgentsFromFS(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"agents/planner.md": &fstest.MapFile{
			Data: []byte(`---
name: planner
role: 기획 전문 에이전트
model_tier: opus
category: planning
triggers:
  - "plan"
skills:
  - planning
---

# Planner Agent

기획을 담당하는 에이전트입니다.
`),
		},
		"agents/executor.md": &fstest.MapFile{
			Data: []byte(`---
name: executor
role: 실행 에이전트
model_tier: sonnet
category: execution
---

# Executor Agent
`),
		},
	}

	agents, err := content.LoadAgentsFromFS(fsys, "agents")
	require.NoError(t, err)
	assert.Len(t, agents, 2)

	names := make(map[string]bool)
	for _, a := range agents {
		names[a.Name] = true
	}
	assert.True(t, names["planner"])
	assert.True(t, names["executor"])
}

func TestLoadAgentsFromFS_FallbackName(t *testing.T) {
	t.Parallel()

	// Agent without name uses filename as name.
	fsys := fstest.MapFS{
		"agents/no-name.md": &fstest.MapFile{
			Data: []byte(`---
role: 이름 없는 에이전트
---

body
`),
		},
	}

	agents, err := content.LoadAgentsFromFS(fsys, "agents")
	require.NoError(t, err)
	require.Len(t, agents, 1)
	assert.Equal(t, "no-name", agents[0].Name)
}

func TestLoadAgentsFromFS_InvalidDir(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{}
	_, err := content.LoadAgentsFromFS(fsys, "nonexistent")
	assert.Error(t, err)
}
