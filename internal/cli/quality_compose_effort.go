package cli

import (
	"maps"

	"github.com/insajin/autopus-adk/pkg/config"
)

// composeEffortTab is the effort half of one Claude Code or Codex tab's
// working composition (SPEC-MODELUX-003 REQ-MUX3-03, REQ-MUX3-04): the
// explicit efforts the tool's preset stored when the tab opened, and those
// the operator's answers leave. The tab's planner and labeler share one, so
// a later group's labels, the preview, and the write read the same efforts.
// Every effort it holds is a config.QualityEfforts level.
type composeEffortTab struct {
	run        *composeSessionRun
	tool       qualityModelTool
	startTiers map[string]string
	start      map[string]string
	working    map[string]string
}

// newComposeToolTab wires tool's tab: a planner and a labeler over one
// effort state that starts from the efforts the tool's preset stores.
func newComposeToolTab(run *composeSessionRun, tool qualityModelTool) (composeToolPlanner, composeLabeler) {
	start := qualityToolEfforts(run.cfg.Quality, tool)
	tab := &composeEffortTab{
		run: run, tool: tool, startTiers: run.toolStart(tool), start: start, working: maps.Clone(start),
	}
	labeler := composeLabeler{run: run, platform: tool.platform, effort: tab,
		candidate: func(tiers map[string]string) *config.HarnessConfig { return tab.candidate(tiers, tab.working) }}
	return composeToolPlanner{run: run, tool: tool, effort: tab}, labeler
}

// candidate is the config tiers and efforts leave once written: the loaded
// config when both equal the tab's start, otherwise the tool bound to
// <provider>-custom holding them (Per-Tool Binding Contract).
func (e *composeEffortTab) candidate(tiers, efforts map[string]string) *config.HarnessConfig {
	if maps.Equal(tiers, e.startTiers) && maps.Equal(efforts, e.start) {
		return e.run.view()
	}
	return e.custom(tiers, efforts)
}

// custom binds the tool to <provider>-custom whatever the start was: the
// binding any stored effort lands the tab in.
func (e *composeEffortTab) custom(tiers, efforts map[string]string) *config.HarnessConfig {
	return withQualityToolPresetEfforts(e.run.view(), e.tool, qualityToolPresetName(e.tool), tiers, efforts)
}

// composeEffortsWith returns a copy of base with every agent at level.
func composeEffortsWith(base map[string]string, agents []string, level string) map[string]string {
	efforts := make(map[string]string, len(base)+len(agents))
	maps.Copy(efforts, base)
	for _, agent := range agents {
		if level == "" {
			delete(efforts, agent)
		} else {
			efforts[agent] = level
		}
	}
	return efforts
}
