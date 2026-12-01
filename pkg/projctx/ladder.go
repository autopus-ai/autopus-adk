package projctx

import (
	"regexp"
	"strings"
)

// Rung is a step of the ladder a fact climbs: a fact an agent must know
// means a trap is still there, and the higher it moves, the fewer agents
// need to know it.
type Rung string

const (
	// RungEliminate: fix the environment, script or tool so the trap is gone.
	RungEliminate Rung = "eliminate"
	// RungEnforce: a check, hook or test refuses the mistake.
	RungEnforce Rung = "enforce"
	// RungInform: a shared fact with evidence and a staleness check.
	RungInform Rung = "inform"
)

// Rungs are the rungs from the top of the ladder down.
func Rungs() []Rung { return []Rung{RungEliminate, RungEnforce, RungInform} }

// rungRule labels the facts whose id starts with prefix. how may name the
// part of the id after the prefix as %s.
type rungRule struct {
	prefix string
	rung   Rung
	how    string
}

// rungRules are checked in order; the first prefix that matches decides.
var rungRules = []rungRule{
	{"ci-test-env-", RungEliminate, "provision the variable (and the service behind it) in the project's setup, or make the tests fail instead of skip where CI requires them"},
	{"probe-all-skip-", RungEliminate, "provision what the skip line asks for in the project's setup, or make the tests fail instead of skip where CI requires them"},
	{"probe-env-cannot-run-", RungEliminate, "install the step's dependencies in the project's setup so every checkout can verify"},
	{"probe-env-", RungEliminate, "change this machine's environment (unset or fix the setting) so it matches CI"},
	{"probe-tool-", RungEliminate, "update the installed tool to the version the repository expects"},
	{"ci-prepare-", RungEliminate, "make the tests prepare what they need themselves (TestMain or a test helper), or have the local verification run the preparing target"},
	{"ci-go-test-tags-", RungEnforce, "run the packages built with `-tags %s` in the local verification: a pre-push or pre-commit hook (directly or through the Makefile target it calls)"},
	{"ci-go-test-race", RungEnforce, "run go test with -race in a pre-push or pre-commit hook (directly or through the Makefile target it calls)"},
	{"ci-go-test-timeout", RungEnforce, "pass the same -timeout to go test in a pre-push or pre-commit hook (directly or through the Makefile target it calls)"},
	{"ci-go-test-p-1", RungEnforce, "run go test with -p 1 in a pre-push or pre-commit hook (directly or through the Makefile target it calls)"},
	{"ci-lint-", RungEnforce, "run %s in a pre-push or pre-commit hook (directly or through the Makefile target it calls)"},
	{"probe-slow-", RungEnforce, "split the package, or raise hooks.verify_stop_budget in autopus.yaml so the Stop hook can run it"},
	{"stop-block-slow-", RungEnforce, "split the package, or raise hooks.verify_stop_budget in autopus.yaml so the Stop hook can run it"},
	{"stop-block-test-", RungEliminate, "find why the same failure recurs across sessions and fix it where it starts"},
	{"ci-failure-timeout-", RungEnforce, "raise the job's timeout-minutes or split the job so it fits"},
	{"ci-failure-", RungEliminate, "fix or quarantine the recurring failure so CI fails only for a change"},
	{"ci-cross-run-artifact", RungEliminate, "build the input in the same run instead of downloading another run's artifact"},
	{"golden-", RungInform, "a check that fails when the inputs change without re-recorded goldens would move it to enforce"},
	{"sql-mock-", RungInform, "running the SQL against a real database in the local verification would move it to enforce"},
	{"ci-secret-scan-", RungInform, "a repository setting that allows only merge commits would move it to enforce"},
	{"commit-msg-", RungInform, "a repository setting or merge queue that sets the merge subject would move it to enforce"},
}

// mustDo is a memory claim that states a prerequisite or an obligation: a
// verification step can enforce it.
var mustDo = regexp.MustCompile(`(?i)\b(must|before|first|requires?|needs? to|always run|run .* first)\b`)

// Ladder decides, in code, the highest rung a fact can reach and how.
func Ladder(f Fact) (Rung, string) {
	if f.Source == SourceMemory {
		if mustDo.MatchString(f.Claim) {
			return RungEnforce, "make it a prerequisite the verification runs (a Makefile dependency or a test setup step)"
		}
		return RungInform, "a check that proves it would move it to enforce"
	}
	for _, r := range rungRules {
		if rest, ok := strings.CutPrefix(f.ID, r.prefix); ok {
			return r.rung, strings.Replace(r.how, "%s", rest, 1)
		}
	}
	return RungInform, "a check that refuses the mistake would move it to enforce"
}

// Labelled is f with its ladder label, computed when it has none (a fact
// written before labels existed).
func (f Fact) Labelled() Fact {
	if f.Rung == "" {
		f.Rung, f.How = Ladder(f)
	}
	return f
}
