package opencode

import (
	"context"
	"fmt"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
)

func (a *Adapter) prepareFiles(_ context.Context, cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	if cfg == nil {
		return nil, fmt.Errorf("하네스 설정이 필요합니다")
	}

	if err := a.validateRuntime(); err != nil {
		return nil, err
	}

	var set adapter.MappingSet
	appendFiles := set.Add

	agentsMapping, err := a.prepareAgentsMapping(cfg)
	if err != nil {
		return nil, err
	}
	set.Files = append(set.Files, agentsMapping)

	if err := appendFiles(a.prepareRuleMappings()); err != nil {
		return nil, err
	}
	if err := appendFiles(a.prepareSkillMappings(cfg)); err != nil {
		return nil, err
	}
	if err := appendFiles(a.prepareAgentMappings(cfg)); err != nil {
		return nil, err
	}
	if err := appendFiles(a.prepareCommandMappings(cfg)); err != nil {
		return nil, err
	}
	if err := appendFiles(a.preparePluginMappings(cfg)); err != nil {
		return nil, err
	}
	if err := appendFiles(a.prepareGitHookMappings(cfg)); err != nil {
		return nil, err
	}

	configMapping, err := a.prepareConfigMapping()
	if err != nil {
		return nil, err
	}
	set.Files = append(set.Files, configMapping)

	return a.adaptRuntimeMappings(sanitizeUnsupportedClaudeTeamMappings(set.Files)), nil
}
