package content

import (
	"fmt"
	"strings"

	"github.com/insajin/autopus-adk/pkg/workflow"
)

// teamPhaseRoles maps each route_team agent phase-id to the agent role spawned
// in its phase block. gate_build_test and release_hygiene are deterministic
// agent.exec bridges and have no role entry.
var teamPhaseRoles = map[string]string{
	"planning":       "planner",
	"test_scaffold":  "tester",
	"implementation": "executor",
	"annotation":     "annotator",
	"testing":        "tester",
	"review":         "reviewer",
}

// PLAN_SCHEMA literal text to be emitted into the template.
const planSchemaJS = `const PLAN_SCHEMA = {
  type: 'object',
  properties: {
    tasks: {
      type: 'array',
      items: {
        type: 'object',
        properties: {
          id:          { type: 'string' },
          description: { type: 'string' },
          files:       { type: 'array', items: { type: 'string' } }
        },
        required: ['id', 'description', 'files']
      }
    }
  },
  required: ['tasks']
};

`

// deriveTeamWorkflowJS produces the deterministic route_team JS workflow template
// from the schema. Phase order equals schema array order. The output is a pure
// function of the schema: no timestamps, no randomness, byte-identical across
// runs. Per-phase baseline model/effort/depth literals are read from the schema
// via ModelSet/EffortSet/DepthSet; the agent role per phase comes from the fixed
// teamPhaseRoles map.
//
// Segmented dispatch: phases are partitioned into N guard blocks, one per
// deterministic dispatcher interposition point. A segment ENDS after every
// phase that requires a Go-side barrier before the next phase runs:
//   - gate_build_test: the build/test exit-code gate.
//   - testing, even without a percentage target, and any custom coverage gate.
//   - the review phase (VerifyVotes > 0, i.e. review): the review barrier runs
//     after it.
//
// Segments are labelled A, B, C, ... in order. The dispatcher launches each
// segment, runs its interposed barrier as a hard exit-code check, then launches
// the next segment only when the verdict is pass. For the standard 8-phase
// route_team schema this yields 4 segments: A(planning,test_scaffold,
// implementation,gate_build_test) B(annotation,testing) C(review)
// D(release_hygiene). The SEGMENT constant is injected via args.
func deriveTeamWorkflowJS(schema workflow.Schema) string {
	models := schema.ModelSet()
	efforts := schema.EffortSet()
	depths := schema.DepthSet()

	var sb strings.Builder

	writeWorkflowJSMeta(&sb, generatedTeamJSHeader, "route-team", "route_team",
		"Deterministic explicit retained Workflow; not the native claude-code --team substrate.", schema.Phases)

	// Script body preamble: ctx, RT quality override, and SEGMENT selector.
	// The runtime `args` global is a JSON string, so normalize it to ARGV first.
	// RT carries the per-run quality override injected by the dispatch layer via
	// args.quality. Each agent() opt reads the RT override first and falls back to
	// the schema baseline literal. SEGMENT is delivered via args.segment.
	sb.WriteString("// Workflow API globals: agent, phase, log, args.\n")
	sb.WriteString(workflowArgvNormalizeJS)
	sb.WriteString("const ctx = ARGV;\n")
	sb.WriteString("const RT = (ARGV && ARGV.quality) || {};\n")
	sb.WriteString(`function agentOptions(phase, model, effort) {
  const options = {};
  model = (phase && phase.model) || model;
  effort = (phase && phase.effort) || effort;
  if (model) options.model = model;
  if (effort) options.effort = effort;
  return options;
}
`)
	sb.WriteString("const SEGMENT = (ARGV && ARGV.segment) || 'A';\n")
	// plan is declared at top level (not const inside the segment-A guard) so it
	// can be returned to the dispatcher. The dispatcher persists plan.tasks and
	// passes it to `auto workflow merge --ownership` to ENFORCE file ownership,
	// turning the planner's disjoint-file decomposition from a prompt-level
	// suggestion into a hard merge-time guarantee against executor overlap.
	sb.WriteString("let plan = null;\n\n")
	sb.WriteString(planSchemaJS)

	// Partition phases into N segments. A segment ends after any phase that
	// needs a deterministic dispatcher interposition before the next phase:
	// gate_build_test, testing, an optional coverage gate, or the review phase.
	isSegmentBoundary := func(p workflow.PhaseDef) bool {
		return p.ID == gateBuildTestID || p.ID == "testing" || p.CoverageThreshold > 0 || p.VerifyVotes > 0
	}
	var segments [][]workflow.PhaseDef
	var cur []workflow.PhaseDef
	for _, p := range schema.Phases {
		cur = append(cur, p)
		if isSegmentBoundary(p) {
			segments = append(segments, cur)
			cur = nil
		}
	}
	if len(cur) > 0 {
		segments = append(segments, cur)
	}

	for i, seg := range segments {
		label := string(rune('A' + i))
		fmt.Fprintf(&sb, "if (SEGMENT === '%s') {\n", label)
		for _, p := range seg {
			writeTeamPhaseBlock(&sb, p, models[p.ID], efforts[p.ID], depths[p.ID])
		}
		sb.WriteString("}\n\n")
	}

	// Return the planner output so the dispatcher can enforce file ownership at
	// the merge step. Outside segment A plan is null (planning runs only in
	// segment A).
	sb.WriteString("return { plan };\n")

	return sb.String()
}

// writeTeamPhaseBlock emits a single deterministic phase(...) block. The gate and
// release-hygiene phases are identical to route_a; agent phases emit a baseline
// comment plus an RT-overridable agent call shaped by the phase depth.
func writeTeamPhaseBlock(sb *strings.Builder, p workflow.PhaseDef, model, effort string, depth workflow.DepthProfile) {
	fmt.Fprintf(sb, "await phase('%s');\n", p.ID)
	extra := fmt.Sprintf("retry: %d budget: %d", p.Retry, p.Budget)
	if p.CoverageThreshold > 0 {
		extra += fmt.Sprintf(" coverage_threshold=%d", p.CoverageThreshold)
	}
	switch {
	case p.ID == gateBuildTestID:
		fmt.Fprintf(sb, "// Deterministic gate: verdict_source '%s'. %s\n", p.ResultType, extra)
		sb.WriteString("// This gate is executed outside the JS by the Go runtime.\n")
		fmt.Fprintf(sb, "log('gate', '%s');\n", p.ID)
	case p.ID == releaseHygieneID:
		fmt.Fprintf(sb, "// Release hygiene: generated/runtime drift + staged source size gate. %s\n", extra)
		sb.WriteString("// This gate is executed outside the JS by the Go runtime.\n")
		fmt.Fprintf(sb, "log('release_hygiene', '%s');\n", p.ID)
	case p.ID == "planning":
		writeTeamPlanningBlock(sb, p.ID, model, effort, extra)
	case depth.FanOutCap > 0:
		writeTeamFanOutBlock(sb, p.ID, model, effort, depth.FanOutCap, extra)
	case depth.VerifyVotes > 0:
		writeTeamReviewBlock(sb, p.ID, model, effort, depth, extra)
	default:
		writeTeamBaselineComment(sb, p.ID, model, effort, extra)
		role := teamPhaseRoles[p.ID]
		var prompt string
		switch p.ID {
		case "test_scaffold":
			prompt = "Scaffold tests for SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''}"
		case "annotation":
			prompt = "Scan and apply @AX annotations for SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''}"
		case "testing":
			prompt = "Run and verify tests for SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''}. Check that broken behavior fails the relevant assertion. Never add tests just to increase coverage."
		default:
			prompt = fmt.Sprintf("Execute %s agent for SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''}", role)
		}
		fmt.Fprintf(sb, "await agent(`%s`, %s);\n",
			prompt, teamAgentOpt(p.ID, model, effort, role))
	}
	sb.WriteString("\n")
}

// writeTeamPlanningBlock emits the structured-output planner call. Each task
// owns a disjoint file set in the shared working tree, and interdependent files
// stay with one executor so concurrent edits cannot overlap.
func writeTeamPlanningBlock(sb *strings.Builder, id, model, effort string, extra string) {
	writeTeamBaselineComment(sb, id, model, effort, extra)
	prompt := "Plan SPEC ${ctx.spec || ''} at ${ctx.workingDir || ''}. Decompose into independently-implementable tasks for parallel shared-working-tree execution: every task owns a DISJOINT set of files in the shared working tree, and files that depend on each other to compile (e.g. an implementation and its test, or a type and its consumers) MUST be grouped into the SAME task so a single executor owns them — never split inter-dependent files across tasks. Produce the task assignment table (id, description, file ownership)"
	opt := teamAgentOpt(id, model, effort, "planner")
	// Assigns the top-level `plan` (declared in the preamble) so it can be both
	// consumed by the fan-out and returned to the dispatcher.
	fmt.Fprintf(sb, "plan = await agent(`%s`, %s);\n", prompt, opt)
}

// writeTeamFanOutBlock emits a bounded executor fan-out over disjoint paths in
// the shared working tree. The fan-out count is RT-overridable.
//
// The real Workflow runtime contract is parallel(thunks: Array<() => Promise>):
// it takes a single array of deferred call thunks, not spread already-invoked
// promises. So the loop pushes `() => agent(...)` thunks and calls
// `parallel(executors)` with the array. A degenerate floor guarantees at least
// one executor when the planner produces no tasks (FIDELITY-001 F2).
func writeTeamFanOutBlock(sb *strings.Builder, id, model, effort string, fanOut int, extra string) {
	writeTeamBaselineComment(sb, id, model, effort, fmt.Sprintf("fan_out_cap=%d %s", fanOut, extra))
	opt := teamAgentOpt(id, model, effort, "executor")
	fmt.Fprintf(sb, "const FANOUT_%s = (RT.%s && RT.%s.fan_out_cap) || %d;\n", id, id, id, fanOut)
	fmt.Fprintf(sb, "const tasks_%s = (plan && plan.tasks) || [];\n", id)
	fmt.Fprintf(sb, "const limit_%s = Math.min(tasks_%s.length, FANOUT_%s);\n", id, id, id)
	fmt.Fprintf(sb, "const executors_%s = [];\n", id)
	fmt.Fprintf(sb, "for (let i = 0; i < limit_%s; i++) {\n", id)
	fmt.Fprintf(sb, "  const task = tasks_%s[i];\n", id)
	fmt.Fprintf(sb, "  const taskPrompt = `Implement task ${task.id}: ${task.description}. Work in the shared working tree and own ONLY these files: ${task.files ? task.files.join(', ') : ''} — create or modify only files in that DISJOINT set; every other file belongs to a parallel executor and must not be created or touched. SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''}`;\n")
	fmt.Fprintf(sb, "  executors_%s.push(() => agent(taskPrompt, %s));\n", id, opt)
	sb.WriteString("}\n")
	// Degenerate floor: an empty/failed plan.tasks would otherwise leave zero
	// executors and silently no-op the implementation phase (worse than Route A).
	fmt.Fprintf(sb, "if (executors_%s.length === 0) {\n", id)
	fmt.Fprintf(sb, "  executors_%s.push(() => agent(`Implement SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''} (no planner task breakdown; implement the full SPEC)`, %s));\n", id, opt)
	sb.WriteString("}\n")
	fmt.Fprintf(sb, "await parallel(executors_%s);\n", id)
}

// writeTeamReviewBlock emits the reviewer verify-vote loop followed by the
// security_auditor pass and the optional synthesis pass. Vote count and
// synthesis are RT-overridable but fall back to the schema baseline.
func writeTeamReviewBlock(sb *strings.Builder, id, model, effort string, depth workflow.DepthProfile, extra string) {
	writeTeamBaselineComment(sb, id, model, effort,
		fmt.Sprintf("verify_votes=%d synthesis=%t %s", depth.VerifyVotes, depth.Synthesis, extra))
	fmt.Fprintf(sb, "const VOTES_%s = (RT.%s && RT.%s.verify_votes) || %d;\n", id, id, id, depth.VerifyVotes)
	fmt.Fprintf(sb, "const SYNTH_%s = (RT.%s && RT.%s.synthesis) || %t;\n", id, id, id, depth.Synthesis)

	reviewerOpt := teamAgentOpt(id, model, effort, "reviewer")
	secAuditorOpt := teamAgentOpt(id, model, effort, "security-auditor")

	fmt.Fprintf(sb, "for (let v = 0; v < VOTES_%s; v++) {\n", id)
	fmt.Fprintf(sb, "  await agent(`Review changes for SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''} (vote ${v})`, %s);\n", reviewerOpt)
	sb.WriteString("}\n")

	fmt.Fprintf(sb, "await agent(`Perform OWASP security audit for SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''}`, %s);\n", secAuditorOpt)

	fmt.Fprintf(sb, "if (SYNTH_%s) {\n", id)
	fmt.Fprintf(sb, "  await agent(`Synthesize review results for SPEC ${ctx.spec || ''} in ${ctx.workingDir || ''}`, %s);\n", reviewerOpt)
	sb.WriteString("}\n")
}

// writeTeamBaselineComment emits the REQUIRED baseline comment line. The parity
// gate reads the model=/effort=/depth tokens from this line, so its format is a
// contract: "// route_team baseline <id>: model=<m> effort=<e> [extra]".
func writeTeamBaselineComment(sb *strings.Builder, id, model, effort, extra string) {
	line := fmt.Sprintf("// route_team baseline %s: model=%s effort=%s", id, model, effort)
	if extra != "" {
		line += " " + extra
	}
	sb.WriteString(line)
	sb.WriteString("\n")
}

// Emit only explicit overrides. A schema without a model leaves the
// generated call free of any fallback model or reasoning level.
func teamAgentOpt(id, model, effort, agentType string) string {
	schema := ""
	if agentType == "planner" {
		schema = ", schema: PLAN_SCHEMA"
	}
	defaults := ""
	if model != "" || effort != "" {
		defaults = fmt.Sprintf(", '%s', '%s'", model, effort)
	}
	return fmt.Sprintf("{ agentType: '%s'%s, ...agentOptions(RT.%s%s) }", agentType, schema, id, defaults)
}
