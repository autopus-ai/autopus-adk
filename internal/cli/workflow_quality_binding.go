package cli

import (
	"encoding/json"
	"strings"

	"github.com/insajin/autopus-adk/pkg/workflow"
)

// teamQualityArgsKey is the field in args the generated route_team JS reads
// to load the per-phase quality binding (REQ-005). The value is the JSON of
// the bare phase map so the JS can read RT.<phase>.model/effort/...
const teamQualityArgsKey = "quality"

// Agent phases accept explicit effort overrides; gates do not.
var teamAgentPhases = []string{"planning", "test_scaffold", "implementation", "annotation", "testing", "review"}

// Quality controls concurrency and verification depth. The parent session
// supplies model and reasoning unless the caller explicitly overrides them.
func resolveTeamQualityBinding(quality, _ string) workflow.QualityBinding {
	depth := workflow.ResolveDepth(quality)
	phases := make(map[string]workflow.PhaseBinding, len(teamAgentPhases))
	for _, phase := range teamAgentPhases {
		var pb workflow.PhaseBinding
		switch phase {
		case "implementation":
			pb.FanOutCap = depth.FanOutCap
		case "review":
			pb.VerifyVotes = depth.VerifyVotes
			pb.Synthesis = depth.Synthesis
		}
		phases[phase] = pb
	}

	return workflow.QualityBinding{Phases: phases}
}

// @AX:NOTE [AUTO]: ultracode is a Claude Code session mode and must become xhigh before entering the persisted workflow effort enum. @AX:SPEC SPEC-FABLE5-001
func normalizeWorkflowBindingEffort(value string) (string, bool) {
	effort := strings.TrimSpace(value)
	if effort == "" {
		return "", true
	}
	if effort == "ultracode" {
		return string(EffortXHigh), true
	}
	return effort, isValidEffort(EffortValue(effort))
}

func applyTeamEffortOverride(binding workflow.QualityBinding, effort string) workflow.QualityBinding {
	phases := make(map[string]workflow.PhaseBinding, len(binding.Phases))
	for phase, phaseBinding := range binding.Phases {
		phaseBinding.Effort = effort
		phases[phase] = phaseBinding
	}
	return workflow.QualityBinding{Phases: phases}
}

func compactUltraQualityBinding() workflow.QualityBinding {
	canonical := resolveTeamQualityBinding("ultra", "")
	phases := make(map[string]workflow.PhaseBinding, len(canonical.Phases))
	for phase, binding := range canonical.Phases {
		phases[phase] = binding
	}
	review := phases["review"]
	review.VerifyVotes = 1
	review.Synthesis = false
	phases["review"] = review
	return workflow.QualityBinding{Phases: phases}
}

// serializeTeamQualityBinding marshals the BARE phase map (not the wrapper) so
// the generated JS reads RT.<phase>.<field> directly from args.quality.
func serializeTeamQualityBinding(b workflow.QualityBinding) (string, error) {
	data, err := json.Marshal(b.Phases)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
