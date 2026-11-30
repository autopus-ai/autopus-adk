package replay

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestSample_MasksCommonSecretShapes(t *testing.T) {
	for _, secretText := range []string{
		"aws configure set aws_secret_access_key wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		"export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE",
		"curl -H 'Authorization: Bearer abcdefghijklmnop1234' x",
		"git clone https://user:hunter2hunter2@github.com/o/r",
		"echo eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.sig",
	} {
		got := Sample(secretText)
		for _, leak := range []string{"wJalrXUtnFEMI", "AKIAIOSFODNN7EXAMPLE", "abcdefghijklmnop1234", "hunter2hunter2", "eyJhbGciOiJIUzI1NiJ9"} {
			if strings.Contains(got, leak) {
				t.Errorf("Sample(%q) = %q leaks %q", secretText, got, leak)
			}
		}
	}
	if got := Sample("cd /private/tmp/claude-502/scratch && go test ./pkg/replay"); strings.Contains(got, "[masked]") {
		t.Errorf("a path is not a secret: %q", got)
	}
}

func TestBashCommands_ConfigDirAndSymlink(t *testing.T) {
	real := t.TempDir()
	proj := filepath.Join(real, "projects", "p")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"go test ./..."}}]}}` + "\n"
	if err := os.WriteFile(filepath.Join(proj, "s.jsonl"), []byte(line+line), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(t.TempDir(), "cfg")
	if err := os.Symlink(real, cfg); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	cmds, truncated, err := BashCommands(t.TempDir(), nil)
	if err != nil || truncated || len(cmds) != 1 || cmds[0] != "go test ./..." {
		t.Fatalf("BashCommands = %v %v %v", cmds, truncated, err)
	}
}

func TestRun_TimeoutKillsTheDriversChildren(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := Run(ctx, t.TempDir(), "sh -c 'sleep 30' & wait", "head", []string{"x"})
	var late *TimeoutError
	if !errors.As(err, &late) || time.Since(start) > 5*time.Second {
		t.Fatalf("Run = %v after %v", err, time.Since(start))
	}
}

func TestDiff_CapsTransitionsAndUsesDriverGroups(t *testing.T) {
	var in, base, head []string
	for i := 0; i < 30; i++ {
		in = append(in, fmt.Sprintf("q%d", i))
		base = append(base, fmt.Sprintf("v1:%d", i))
		head = append(head, fmt.Sprintf("v2:%d\tsql", i))
	}
	out := Diff(in, base, head, Options{Groups: 5, Samples: 1, Transitions: 3})
	if strings.Count(out, " → ") != 3 || !strings.Contains(out, "… 27 more transitions (27 inputs)") || !strings.Contains(out, "sql 1") {
		t.Fatalf("capped:\n%s", out)
	}
}

func TestBashCommands_KeepsThisProjectOnly(t *testing.T) {
	home := t.TempDir()
	proj := filepath.Join(home, ".claude", "projects", "p")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := func(cwd, cmd string) string {
		return `{"cwd":"` + cwd + `","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"` + cmd + `"}}]}}` + "\n"
	}
	if err := os.WriteFile(filepath.Join(proj, "s.jsonl"), []byte(rec("/repo/sub", "go test")+rec("/other", "psql secret")), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	cmds, _, err := BashCommands(home, func(cwd string) bool { return strings.HasPrefix(cwd, "/repo") })
	if err != nil || len(cmds) != 1 || cmds[0] != "go test" {
		t.Fatalf("this project only: %v %v", cmds, err)
	}
}

func TestRun_InputIsUnescapedJSON(t *testing.T) {
	out, err := Run(context.Background(), t.TempDir(), "cat", "head", []string{"a && b > c"})
	if err != nil || len(out) != 1 || out[0] != `"a && b > c"` {
		t.Fatalf("Run = %q %v", out, err)
	}
}

func TestDiff_AReasonAfterTheTabIsAChange(t *testing.T) {
	out := Diff([]string{"a"}, []string{"deny\trule A"}, []string{"deny\trule B"}, Options{Groups: 5, Samples: 1})
	if !strings.Contains(out, "changed: 1 of 1 inputs") || !strings.Contains(out, "rule A") || !strings.Contains(out, "rule B") {
		t.Fatalf("a changed reason is a change:\n%s", out)
	}
}

func TestSample_GrepTokenAndPortsStay(t *testing.T) {
	for _, s := range []string{"grep -rn token internal/cli/verify_stop.go", "mysql -h db -P3306 app"} {
		if got := Sample(s); strings.Contains(got, "[masked]") {
			t.Errorf("Sample(%q) = %q", s, got)
		}
	}
	for in, leak := range map[string]string{
		"export GITHUB_TOKEN=ghp_A1b2C3d4E5f6G7h8I9j0":  "ghp_A1b2",
		"docker login -u ci --password hunter22 reg.io": "hunter22",
		"tool --token abc123xyz789 run":                 "abc123xyz789",
		"curl -H 'Authorization: token abc123def456' x": "abc123def456",
		"mysql --password hunter22 app":                 "hunter22",
		"aws --api-key K3yV4lu3x9 s3 ls":                "K3yV4lu3x9",
	} {
		if got := Sample(in); strings.Contains(got, leak) {
			t.Errorf("Sample(%q) = %q leaks %q", in, got, leak)
		}
	}
	for _, s := range []string{"kubectl get secret my-app-secret", "app --token-file /run/secrets/t", "gh secret set X --body-file f"} {
		if got := Sample(s); strings.Contains(got, "[masked]") {
			t.Errorf("not a secret: Sample(%q) = %q", s, got)
		}
	}
}
