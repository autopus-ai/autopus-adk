package absent

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func needShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("detectors run in /bin/sh; skipped is not verification")
	}
}

// fixtures writes a file holding the needle and one without it.
func fixtures(t *testing.T) (has, none string) {
	t.Helper()
	dir := t.TempDir()
	has, none = filepath.Join(dir, "has.txt"), filepath.Join(dir, "none.txt")
	if err := os.WriteFile(has, []byte("a\nNEEDLE\nb\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(none, []byte("a\nb\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return has, none
}

func check(t *testing.T, o Options) Report {
	t.Helper()
	if o.Timeout == 0 {
		o.Timeout = 30 * time.Second
	}
	if o.Rule == "" {
		o.Rule = RuleOutput
	}
	rep, err := Check(context.Background(), o)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return rep
}

func TestCheckVerdictsPerRule(t *testing.T) {
	needShell(t)
	has, none := fixtures(t)
	cases := []struct {
		name     string
		rule     Rule
		detector string
	}{
		{"output", RuleOutput, "grep -n NEEDLE {}"},
		{"exit", RuleExit, "grep -q NEEDLE {}"},
		{"count", RuleCount, "grep -c NEEDLE {}"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			absentRep := check(t, Options{Detector: c.detector, Rule: c.rule, Controls: []string{has}, Targets: []string{none}})
			if absentRep.Verdict != VerdictAbsent || absentRep.Verdict.ExitCode() != ExitAbsent {
				t.Fatalf("absent target: got %+v", absentRep)
			}
			// Positive control of the verdict itself: the same detector on a
			// target that holds the needle is reported present.
			presentRep := check(t, Options{Detector: c.detector, Rule: c.rule, Controls: []string{has}, Targets: []string{none, has}})
			if presentRep.Verdict != VerdictPresent || presentRep.Verdict.ExitCode() != ExitPresent {
				t.Fatalf("present target: got %+v", presentRep)
			}
		})
	}
}

func TestBrokenDetectorFailsOnControlBeforeTarget(t *testing.T) {
	needShell(t)
	has, none := fixtures(t)
	marker := filepath.Join(t.TempDir(), "touched")
	// Wrong needle: misses the control. It would also leave a marker when
	// run on the target, which must not happen.
	detector := "case {} in *none*) touch " + Quote(marker) + ";; esac; grep -n NEEDEL {}"
	rep := check(t, Options{Detector: detector, Controls: []string{has}, Targets: []string{none}})
	if rep.Verdict != VerdictControlFailed || rep.Verdict.ExitCode() != ExitControlFailed {
		t.Fatalf("got %+v", rep)
	}
	if len(rep.Runs) != 1 || rep.Runs[0].Role != "control" || !strings.Contains(rep.Reason, has) {
		t.Fatalf("target ran or reason misses the control: %+v", rep)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("detector ran on the target: %v", err)
	}
}

func TestEveryControlMustHit(t *testing.T) {
	needShell(t)
	has, none := fixtures(t)
	rep := check(t, Options{Detector: "grep -n NEEDLE {}", Controls: []string{has, none}, Targets: []string{none}})
	if rep.Verdict != VerdictControlFailed || !strings.Contains(rep.Reason, none) {
		t.Fatalf("second control's miss not reported: %+v", rep)
	}
}

// The historic false zeros: each must be an error or a control failure,
// never "absent".
func TestFalseZerosAreNotAbsent(t *testing.T) {
	needShell(t)
	has, none := fixtures(t)
	cases := []struct {
		name     string
		rule     Rule
		detector string
		targets  []string
		want     Verdict
	}{
		{"missing target file", RuleOutput, "grep -n NEEDLE {}", []string{none + ".missing"}, VerdictDetectorError},
		{"non-number count", RuleCount, "printf null; : {}", []string{none}, VerdictControlFailed},
		{"pipeline hides failure", RuleCount, "grep -n NEEDLE {} /nonexistent | wc -l", []string{none}, VerdictControlFailed},
		{"silent abnormal exit", RuleOutput, "grep -n NEEDLE {} || exit 2", []string{none}, VerdictDetectorError},
		{"silent failing pipeline stage", RuleCount, "{ grep -c NEEDLE {}; exit 3; } | cat", []string{none}, VerdictControlFailed},
		{"stderr noise on miss", RuleOutput, "grep -n NEEDLE {}; echo oops >&2", []string{none}, VerdictControlFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rep := check(t, Options{Detector: c.detector, Rule: c.rule, Controls: []string{has}, Targets: c.targets})
			if _, pipefail := Shell(); !pipefail && c.name == "silent failing pipeline stage" {
				// A shell without pipefail (dash, with no bash installed)
				// cannot see it; the report must say so instead.
				if rep.Pipefail {
					t.Fatal("report claims pipefail in a shell without it")
				}
				return
			}
			if rep.Verdict != c.want {
				t.Fatalf("got %s (%s), want %s", rep.Verdict, rep.Reason, c.want)
			}
		})
	}
}

func TestFixedPOSIXShellSplitsWords(t *testing.T) {
	needShell(t)
	// zsh prints 1 here; a POSIX sh splits the value into two words.
	rep := check(t, Options{Detector: `v="a b"; set -- $v; [ $# -eq 2 ] && echo split; : {}`, Controls: []string{"x"}, Targets: []string{"y"}})
	if rep.Verdict != VerdictPresent {
		t.Fatalf("detector did not see POSIX word splitting: %+v", rep)
	}
}

func TestTimeoutIsNeverAbsent(t *testing.T) {
	needShell(t)
	start := time.Now()
	rep := check(t, Options{Detector: `case {} in t) sleep 30;; *) echo hit;; esac`, Controls: []string{"c"}, Targets: []string{"t"}, Timeout: 500 * time.Millisecond})
	if rep.Verdict != VerdictDetectorError || !rep.Runs[1].TimedOut || rep.Verdict.ExitCode() != ExitDetectorError {
		t.Fatalf("got %+v", rep)
	}
	if elapsed := time.Since(start); elapsed > 15*time.Second {
		t.Fatalf("timeout did not stop the detector: %s", elapsed)
	}
}

func TestInputIsQuotedAsOneWord(t *testing.T) {
	needShell(t)
	input := "it's a $(touch pwned) `x` file"
	dir := t.TempDir()
	rep := check(t, Options{Detector: `printf '%s' {}`, Controls: []string{input}, Targets: []string{"t"}, Dir: dir})
	if got := rep.Runs[0].Stdout; got != input {
		t.Fatalf("input changed by the shell: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "pwned")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("input was executed")
	}
}

func TestValidateRejectsUsageErrors(t *testing.T) {
	base := Options{Detector: "grep x {}", Controls: []string{"c"}, Targets: []string{"t"}, Rule: RuleOutput, Timeout: time.Second}
	if err := base.Validate(); err != nil {
		t.Fatalf("valid options rejected: %v", err)
	}
	for name, mut := range map[string]func(*Options){
		"no control":     func(o *Options) { o.Controls = nil },
		"no target":      func(o *Options) { o.Targets = nil },
		"no placeholder": func(o *Options) { o.Detector = "grep x file" },
		"unknown rule":   func(o *Options) { o.Rule = "lines" },
		"zero timeout":   func(o *Options) { o.Timeout = 0 },
		"quoted {}":      func(o *Options) { o.Detector = "grep x '{}'" },
		"dquoted {}":     func(o *Options) { o.Detector = `grep x "{}"` },
		"dash input":     func(o *Options) { o.Targets = []string{"-s"} },
	} {
		o := base
		mut(&o)
		if _, err := Check(context.Background(), o); !errors.Is(err, ErrUsage) {
			t.Errorf("%s: got %v, want a usage error", name, err)
		}
	}
}

func TestWriteTextNamesRuleAndVerdict(t *testing.T) {
	needShell(t)
	has, none := fixtures(t)
	var buf bytes.Buffer
	WriteText(&buf, check(t, Options{Detector: "grep -c NEEDLE {}", Rule: RuleCount, Controls: []string{has}, Targets: []string{none}}))
	out := buf.String()
	shell, _ := Shell()
	for _, want := range []string{"hit rule count", shell + " -c", "HIT", "ABSENT", "verdict: absent"} {
		if !strings.Contains(out, want) {
			t.Errorf("report misses %q:\n%s", want, out)
		}
	}
}
