package replay

import (
	"strings"
	"testing"
)

func TestFirstWord_PastCdAndAssignments(t *testing.T) {
	for in, want := range map[string]string{
		"cd /x && go test ./...":                          "go",
		"cd /x; pytest":                                   "pytest",
		"S=/tmp/x; cat > a <<'EOF'\nbody\nEOF":            "cat",
		"TUIUX_WRITE_GOLDENS=1 go test ./... 2>&1 | tail": "go",
		"/usr/bin/time go test":                           "time",
		"":                                                "(empty)",
		"cd /x":                                           "cd",
	} {
		if got := FirstWord(in); got != want {
			t.Errorf("FirstWord(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSample_OneLineCutAndMasked(t *testing.T) {
	s := Sample("curl -H 'Authorization: ghp_A1b2C3d4E5f6G7h8I9j0K1l2M3n4O5p6Q7r8' x <<EOF\nbody\nEOF")
	if strings.Contains(s, "ghp_A1b2") || !strings.Contains(s, "[masked]") || !strings.Contains(s, "curl") || strings.Contains(s, "\n") {
		t.Fatalf("Sample = %q", s)
	}
	if got := Sample("/Users/me/Documents/github/autopus-workspace"); strings.Contains(got, "[masked]") {
		t.Fatalf("a long path of letters is not a secret: %q", got)
	}
}

func TestDiff_TransitionsByFirstWord(t *testing.T) {
	in := []string{"ls -la", "git status", "go test"}
	out := Diff(in, []string{"allow", "allow", "deny"}, []string{"deny", "allow", "deny"}, Options{Groups: 5, Samples: 2})
	for _, want := range []string{"changed: 1 of 3 inputs", "allow → deny: 1", "ls 1", "ls -la"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "git status") {
		t.Errorf("an unchanged input is shown:\n%s", out)
	}
}

func TestDistribution_SamplesAreDistinct(t *testing.T) {
	in := []string{"python3 - <<'EOF'\na\nEOF", "python3 - <<'EOF'\nb\nEOF", "python3 x.py"}
	out := Distribution(in, []string{"refuse", "refuse", "refuse"}, Options{Groups: 5, Samples: 2})
	if strings.Count(out, "python3 - <<'EOF'") != 1 || !strings.Contains(out, "python3 x.py") {
		t.Fatalf("distinct samples:\n%s", out)
	}
}
