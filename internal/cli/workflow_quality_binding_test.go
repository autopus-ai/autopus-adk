package cli

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// S20: resolveTeamQualityBinding + serializeTeamQualityBinding produce the bare
// phase map the generated JS reads, with the ultra implementation/review values.
func TestResolveTeamQualityBinding_SerializesBarePhaseMap(t *testing.T) {
	t.Parallel()

	if teamQualityArgsKey != "quality" {
		t.Fatalf("teamQualityArgsKey = %q, want quality", teamQualityArgsKey)
	}

	b := resolveTeamQualityBinding("ultra", "")
	s, err := serializeTeamQualityBinding(b)
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}

	var phases map[string]map[string]any
	if err := json.Unmarshal([]byte(s), &phases); err != nil {
		t.Fatalf("unmarshal bare phase map %q: %v", s, err)
	}

	planning, ok := phases["planning"]
	if !ok {
		t.Fatalf("missing planning entry in %q", s)
	}
	if planning["model"] != "" || planning["effort"] != "" {
		t.Fatalf("planning overrides session settings: %v", planning)
	}
	impl, ok := phases["implementation"]
	if !ok || impl["fan_out_cap"] != float64(5) || impl["model"] != "" || impl["effort"] != "" {
		t.Fatalf("expected fan-out only, got implementation %v", impl)
	}

	review, ok := phases["review"]
	if !ok {
		t.Fatalf("missing review entry in %q", s)
	}
	if vv, _ := review["verify_votes"].(float64); vv != 3 {
		t.Fatalf("review verify_votes = %v, want 3", review["verify_votes"])
	}
	if review["synthesis"] != true {
		t.Fatalf("review synthesis = %v, want true", review["synthesis"])
	}
}

func TestTeamBindingsPreserveDepthAndInheritModel(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"balanced", "ultra"} {
		b := resolveTeamQualityBinding(mode, "high")
		for _, phase := range []string{"planning", "implementation", "test_scaffold", "testing", "review"} {
			got, ok := b.Phases[phase]
			if !ok || got.Model != "" || got.Effort != "" {
				t.Errorf("%s %s should inherit, got %+v", mode, phase, got)
			}
		}
		if err := validateWorkflowQualityBinding(b); err != nil {
			t.Fatal(err)
		}
		bad := b.Phases["review"]
		bad.Effort = "invalid"
		b.Phases["review"] = bad
		if err := validateWorkflowQualityBinding(b); err == nil {
			t.Fatal("invalid effort accepted")
		}
	}
}

func TestResolveWorkflowBinding_ExplicitEffortOverridesAllAgentPhases(t *testing.T) {
	t.Parallel()

	canonical := resolveTeamQualityBinding("balanced", "")
	for _, effort := range []string{"low", "medium", "high", "xhigh", "max"} {
		effort := effort
		t.Run(effort, func(t *testing.T) {
			t.Parallel()
			got := resolveWorkflowBinding(workflowBindingOptions{
				quality: "balanced", riskTier: "high", effort: effort,
			}, nil)
			phases := decodeBindingPhases(t, got.Quality)
			for phase, want := range canonical.Phases {
				want.Effort = effort
				if !reflect.DeepEqual(phases[phase], want) {
					t.Fatalf("phase %q = %+v, want %+v", phase, phases[phase], want)
				}
			}
			if got.SelectionReason != bindingReasonBalanced {
				t.Fatalf("selection reason = %q, want %q", got.SelectionReason, bindingReasonBalanced)
			}
		})
	}
}

func TestResolveWorkflowBinding_UltracodeNormalizesToXHigh(t *testing.T) {
	t.Parallel()

	got := resolveWorkflowBinding(workflowBindingOptions{
		quality: "balanced", riskTier: "high", effort: "ultracode",
	}, nil)
	for phase, binding := range decodeBindingPhases(t, got.Quality) {
		if binding.Effort != "xhigh" {
			t.Fatalf("phase %q effort = %q, want xhigh", phase, binding.Effort)
		}
	}
	if strings.Contains(string(got.Quality), "ultracode") {
		t.Fatalf("workflow quality contains session-only ultracode: %s", got.Quality)
	}
}

func TestResolveWorkflowBinding_InvalidBalancedEffortFailsClosedBeforeQualitySelection(t *testing.T) {
	t.Parallel()

	got := resolveWorkflowBinding(workflowBindingOptions{
		quality: "balanced", riskTier: "low", effort: "future-value",
	}, nil)
	want, err := serializeTeamQualityBinding(resolveTeamQualityBinding("ultra", ""))
	if err != nil {
		t.Fatal(err)
	}
	if got.SelectionReason != bindingReasonValidationFailed {
		t.Fatalf("selection reason = %q, want %q", got.SelectionReason, bindingReasonValidationFailed)
	}
	if got.ReviewVotes != 3 || string(got.Quality) != want {
		t.Fatalf("invalid effort binding = votes %d quality %s, want canonical Full Ultra %s", got.ReviewVotes, got.Quality, want)
	}
	if strings.Contains(string(got.Quality), "future-value") {
		t.Fatalf("invalid effort leaked into quality: %s", got.Quality)
	}
}

func TestResolveWorkflowBinding_EmptyBalancedEffortPreservesCanonicalBytes(t *testing.T) {
	t.Parallel()

	got := resolveWorkflowBinding(workflowBindingOptions{
		quality: "balanced", riskTier: "critical", effort: "",
	}, nil)
	want, err := serializeTeamQualityBinding(resolveTeamQualityBinding("balanced", ""))
	if err != nil {
		t.Fatal(err)
	}
	if got.SelectionReason != bindingReasonBalanced || string(got.Quality) != want {
		t.Fatalf("empty Balanced binding = reason %q quality %s, want %q / %s",
			got.SelectionReason, got.Quality, bindingReasonBalanced, want)
	}
}

func TestWorkflowBinding_CommandThreadsGlobalEffortFromContext(t *testing.T) {
	t.Parallel()

	cmd := newWorkflowBindingCmd(nil)
	cmd.SetContext(withGlobalFlags(context.Background(), globalFlags{Effort: "high"}))
	got := executeBindingCommand(t, cmd, "--quality", "balanced", "--risk-tier", "high")
	for phase, binding := range decodeBindingPhases(t, got.Quality) {
		if binding.Effort != "high" {
			t.Fatalf("phase %q effort = %q, want high", phase, binding.Effort)
		}
	}
}
