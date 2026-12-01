package changemutate

import (
	"context"
	"testing"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/mutate"
)

const slowTest = `package m

import (
	"testing"
	"time"
)

func TestBig(t *testing.T) {
	time.Sleep(20 * time.Second)
	_ = Big(nil, 0)
}
`

// M1: a mutant the remaining budget cut short is not run, not "killed by
// timeout"; a mutant that used its whole time is.
func TestRunOne_BudgetCutIsNotAKill(t *testing.T) {
	dir := gitRepo(t, map[string]string{"find.go": baseFind})
	write(t, dir, map[string]string{"find.go": changedFind, "find_test.go": slowTest})
	ms := Generate("find.go", []byte(changedFind), func(l int) bool { return l == 7 })
	if len(ms) == 0 {
		t.Fatal("no mutant on line 7")
	}
	tg := &target{dir: ".", modDir: dir, absDir: dir, tests: []string{"TestBig"}, testPkgs: []string{"."}}
	o := Options{Root: dir}
	q := queued{ms[0], tg}

	// The budget ends 3 s from now; the mutant would get 6 s, so it starts
	// (3 s is over a third of 6 s) and the budget cuts it.
	started := time.Now()
	cut := runOne(context.Background(), o, t.TempDir(), 0, q, 6*time.Second, time.Now().Add(3*time.Second))
	if time.Since(started) < 2*time.Second {
		t.Fatal("precondition: the mutant must actually run until the budget cuts it")
	}
	if cut.Verdict != NotRun {
		t.Errorf("budget-cut run: %s (%s), want not run", cut.Verdict, cut.KilledBy)
	}
	// Positive control: a 3 s per-mutant time used in full is a hang.
	hung := runOne(context.Background(), o, t.TempDir(), 0, q, 3*time.Second, time.Now().Add(time.Minute))
	if hung.Verdict != mutate.Killed || hung.KilledBy != "timeout" {
		t.Errorf("full-time run: %s (%s), want killed by timeout", hung.Verdict, hung.KilledBy)
	}
}
