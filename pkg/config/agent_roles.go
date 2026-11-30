package config

// Agent role names, the one spelling every package keys a role by. The
// first group is the generated agents (canonicalAgentNames); the second is
// the legacy roles older releases generated (legacyAgentNames), which the
// binary still accepts in configs and partly still dispatches work to.
const (
	AgentFrontendSpecialist = "frontend-specialist"
	AgentQAExplorer         = "qa-explorer"
	AgentReviewer           = "reviewer"
	AgentUXValidator        = "ux-validator"

	AgentAnnotator       = "annotator"
	AgentArchitect       = "architect"
	AgentDebugger        = "debugger"
	AgentDeepWorker      = "deep-worker"
	AgentDevops          = "devops"
	AgentExecutor        = "executor"
	AgentExplorer        = "explorer"
	AgentPerfEngineer    = "perf-engineer"
	AgentPlanner         = "planner"
	AgentReverseEngineer = "reverse-engineer"
	AgentSecurityAuditor = "security-auditor"
	AgentSpecWriter      = "spec-writer"
	AgentTester          = "tester"
	AgentValidator       = "validator"
)
