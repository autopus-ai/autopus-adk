package config

import "slices"

// legacyAgentNames are the agents releases before the verification harness
// generated. A config written by such a release still names them in quality
// presets and efforts; loading accepts those keys instead of failing, since
// nothing is generated for them any more.
var legacyAgentNames = []string{
	AgentAnnotator, AgentArchitect, AgentDebugger, AgentDeepWorker, AgentDevops, AgentExecutor,
	AgentExplorer, AgentPerfEngineer, AgentPlanner, AgentReverseEngineer,
	AgentSecurityAuditor, AgentSpecWriter, AgentTester, AgentValidator,
}

// dispatchedLegacyRoles are the legacy roles the binary still routes work to
// without generating an agent for them, so the OMP role-model matrix and the
// balanced rungs keep a row for each: team workflow phases run planner,
// tester, executor, annotator, and security-auditor; `auto pipeline` runs
// planner, tester, executor, and validator; OMP's bundled task, scout, and
// sonic agents borrow the planner, explorer, and validator rows; and the
// REA analysis rung keeps reverse-engineer. The other legacy roles have no
// consumer and no row: a role_model_policy key that names one still resolves
// through the bundled agent it collapsed onto (OMPNativeAgentForRole).
var dispatchedLegacyRoles = []string{
	AgentAnnotator, AgentExecutor, AgentExplorer, AgentPlanner, AgentReverseEngineer,
	AgentSecurityAuditor, AgentTester, AgentValidator,
}

// legacyRoleTiers keeps the tier each legacy role had in the last
// seventeen-agent built-in presets (HB8, HU4). The role names still route
// work the binary performs without generating an agent for it: OMP's default
// task dispatch borrows the planner row, legacy tier routes anchor on the
// capability representatives, and `auto pipeline` dispatches these roles.
// The presets written to autopus.yaml no longer list them, so without this
// table those routes would silently drop to the fallback tier.
var legacyRoleTiers = map[string]map[string]string{
	"balanced": {
		AgentArchitect: "opus", AgentDebugger: "opus", AgentDeepWorker: "opus", AgentPlanner: "opus",
		AgentSecurityAuditor: "opus", AgentSpecWriter: "opus", AgentReverseEngineer: "opus",
		AgentAnnotator: "sonnet", AgentDevops: "sonnet", AgentExecutor: "sonnet", AgentExplorer: "sonnet",
		AgentPerfEngineer: "sonnet", AgentTester: "sonnet", AgentValidator: "sonnet",
	},
	"ultra": {
		AgentArchitect: "fable", AgentDebugger: "fable", AgentDeepWorker: "fable", AgentPlanner: "fable",
		AgentSecurityAuditor: "fable", AgentSpecWriter: "fable",
		AgentAnnotator: "opus", AgentDevops: "opus", AgentExecutor: "opus", AgentExplorer: "opus",
		AgentPerfEngineer: "opus", AgentReverseEngineer: "opus", AgentTester: "opus", AgentValidator: "opus",
	},
}

// RoleNames returns the role vocabulary: the generated agents followed by
// the legacy roles. Work the binary dispatches by role, such as pipeline
// phases and their cost accounting, resolves over this set, while anything
// that installs or renders an agent definition uses CanonicalAgentNames.
func RoleNames() []string {
	return append(CanonicalAgentNames(), legacyAgentNames...)
}

// LegacyAgentNames returns a detached copy of the agents older releases
// generated and this one no longer does.
func LegacyAgentNames() []string {
	return append([]string(nil), legacyAgentNames...)
}

// IsLegacyAgentName reports whether name is an agent an older release
// generated and this one no longer does.
func IsLegacyAgentName(name string) bool {
	return slices.Contains(legacyAgentNames, NormalizeAgentName(name))
}

// legacyRoleTier resolves a legacy role under a built-in preset written in the
// three-agent format. A preset that still names any legacy role was written
// by an older release, or by hand in its format, and keeps the old reading: an
// omitted agent takes the caller's fallback. Custom presets do the same.
func legacyRoleTier(presetName string, written map[string]string, agent string) (string, bool) {
	tier, ok := legacyRoleTiers[presetName][agent]
	if !ok {
		return "", false
	}
	for _, name := range legacyAgentNames {
		if _, named := written[name]; named {
			return "", false
		}
	}
	return tier, true
}
