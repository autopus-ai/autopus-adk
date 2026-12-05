package absent

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A hit past the kept output still counts: the report keeps 64 KiB, the
// verdict reads every byte.
func TestHitPastTheOutputLimitCounts(t *testing.T) {
	needShell(t)
	has, none := fixtures(t)
	detector := "head -c 70000 /dev/zero | tr '\\0' '\\n'; grep -h NEEDLE {} || :"
	rep := check(t, Options{Detector: detector, Controls: []string{has}, Targets: []string{none, has}})
	if rep.Verdict != VerdictPresent {
		t.Fatalf("late hit lost: %s (%s)", rep.Verdict, rep.Reason)
	}
	// Positive control of the miss: the same detector on the target
	// without the needle is absent.
	if rep := check(t, Options{Detector: detector, Controls: []string{has}, Targets: []string{none}}); rep.Verdict != VerdictAbsent {
		t.Fatalf("blank output read as a hit: %s (%s)", rep.Verdict, rep.Reason)
	}
}

// Processes the shell leaves behind are killed, and their run is an error:
// a hit they print after the shell exited would be lost.
func TestLeftoverProcessesAreAnError(t *testing.T) {
	needShell(t)
	marker := filepath.Join(t.TempDir(), "leaked")
	late := check(t, Options{Detector: "case {} in t) (sleep 3; echo NEEDLE) & exit 1;; *) echo hit;; esac",
		Controls: []string{"c"}, Targets: []string{"t"}})
	if late.Verdict != VerdictDetectorError {
		t.Fatalf("late writer read as a miss: %s (%s)", late.Verdict, late.Reason)
	}
	leak := check(t, Options{Detector: "(sleep 1; touch " + Quote(marker) + ") >/dev/null 2>&1 & echo hit; : {}",
		Controls: []string{"c"}, Targets: []string{"t"}})
	if leak.Verdict != VerdictControlFailed {
		t.Fatalf("leftover process not reported: %s (%s)", leak.Verdict, leak.Reason)
	}
	time.Sleep(2 * time.Second)
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a leftover process outlived the check")
	}
	// Positive control: a detector that waits for its own background job
	// is an ordinary hit.
	if rep := check(t, Options{Detector: "(echo hit) & wait; : {}", Controls: []string{"c"}, Targets: []string{"t"}}); rep.Verdict != VerdictPresent {
		t.Fatalf("a waited background job was flagged: %s (%s)", rep.Verdict, rep.Reason)
	}
}

// The shell has pipefail where one exists; the report says which.
func TestShellReportsPipefail(t *testing.T) {
	needShell(t)
	shell, pipefail := Shell()
	if shell == "" {
		t.Fatal("no shell found")
	}
	if _, err := os.Stat("/bin/bash"); err == nil && (shell != "/bin/bash" || !pipefail) {
		t.Fatalf("bash present but shell %s pipefail %v", shell, pipefail)
	}
}
