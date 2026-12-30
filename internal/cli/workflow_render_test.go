package cli_test

import (
	"strings"
	"testing"
)

// renderLines runs `workflow render ...` with the standard hermetic harness and
// returns stdout split into lines (panicking via t.Fatalf on Execute error).
func renderLines(t *testing.T, args ...string) []string {
	t.Helper()
	out, err := runWorkflow(nil, nil, append([]string{"workflow", "render"}, args...)...)
	if err != nil {
		t.Fatalf("render %v failed: %v\n%s", args, err, out)
	}
	return strings.Split(out, "\n")
}

// findLine returns the first line that has the given prefix, or "" if absent.
func findLine(lines []string, prefix string) string {
	for _, l := range lines {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	return ""
}

// S18: --route team lists the declared phases in order; no --route lists the four
// route_a phases in order.
func TestWorkflowRender_RouteSelectsPhaseOrder(t *testing.T) {
	t.Parallel()

	teamOrder := findLine(renderLines(t, "--route", "team", "--dry-run"), "phase order:")
	wantTeam := []string{
		"planning", "test_scaffold", "implementation", "gate_build_test",
		"testing", "review", "release_hygiene",
	}
	prev := -1
	for _, ph := range wantTeam {
		idx := strings.Index(teamOrder, ph)
		if idx < 0 {
			t.Fatalf("team phase order missing %q: %q", ph, teamOrder)
		}
		if idx <= prev {
			t.Fatalf("team phase %q out of order in %q", ph, teamOrder)
		}
		prev = idx
	}

	aOrder := findLine(renderLines(t, "--dry-run"), "phase order:")
	wantA := []string{"planning", "implementation", "gate_build_test", "release_hygiene"}
	prev = -1
	for _, ph := range wantA {
		idx := strings.Index(aOrder, ph)
		if idx < 0 {
			t.Fatalf("route_a phase order missing %q: %q", ph, aOrder)
		}
		if idx <= prev {
			t.Fatalf("route_a phase %q out of order in %q", ph, aOrder)
		}
		prev = idx
	}
	// route_a must NOT contain team-only phases.
	for _, ph := range []string{"test_scaffold", "annotation", "testing", "review"} {
		if strings.Contains(aOrder, ph) {
			t.Fatalf("route_a phase order unexpectedly contains %q: %q", ph, aOrder)
		}
	}
}

// The quality switch changes depth without overriding session settings.
func TestWorkflowRender_TeamInheritsAcrossQualityModes(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"", "balanced", "ultra"} {
		args := []string{"--route", "team", "--dry-run"}
		if mode != "" {
			args = append(args, "--quality", mode)
		}
		lines := renderLines(t, args...)
		for _, phase := range []string{"planning", "test_scaffold", "implementation", "testing", "review"} {
			line := findLine(lines, "phase "+phase+":")
			if !strings.Contains(line, "model= effort= ") {
				t.Fatalf("%q %s overrides user settings: %s", mode, phase, line)
			}
		}
		if !strings.Contains(findLine(lines, "phase implementation:"), "fan_out_cap=5") {
			t.Fatal("lost implementation fan-out")
		}
		review := findLine(lines, "phase review:")
		votes, synthesis := "verify_votes=1", "synthesis=false"
		if mode == "ultra" {
			votes, synthesis = "verify_votes=3", "synthesis=true"
		}
		if !strings.Contains(review, votes) || !strings.Contains(review, synthesis) {
			t.Fatalf("%q review depth changed: %s", mode, review)
		}
	}
}

// S15: quality is ephemeral and excluded from the prompt-manifest hash, so the
// hash is identical across quality tiers for the same route.
func TestWorkflowRender_QualityExcludedFromHash(t *testing.T) {
	t.Parallel()

	hashOf := func(lines []string) string {
		l := findLine(lines, "prompt-manifest hash:")
		return strings.TrimSpace(strings.TrimPrefix(l, "prompt-manifest hash:"))
	}

	ultra := hashOf(renderLines(t, "--route", "team", "--quality", "ultra"))
	balanced := hashOf(renderLines(t, "--route", "team", "--quality", "balanced"))
	if ultra == "" {
		t.Fatal("missing prompt-manifest hash line")
	}
	if ultra != balanced {
		t.Fatalf("prompt-manifest hash changed with quality: ultra=%q balanced=%q", ultra, balanced)
	}
}
