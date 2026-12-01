package projctx

import (
	"fmt"
	"regexp"
	"strings"
)

// linter is one gating check CI may run that the local verification does
// not: a command it runs, or an action it uses.
type linter struct {
	name string
	run  *regexp.Regexp
	uses string
	// local is how to run it by hand.
	local string
}

var linters = []linter{
	{"golangci-lint", regexp.MustCompile(`\bgolangci-lint\b`), "golangci/golangci-lint-action", "golangci-lint run"},
	{"gci", regexp.MustCompile(`(^|[\s/])gci\s+(diff|list|write)\b`), "", "gci diff"},
	{"staticcheck", regexp.MustCompile(`\bstaticcheck\b`), "dominikh/staticcheck-action", "staticcheck ./..."},
	{"go vet", regexp.MustCompile(`\bgo\s+vet\b`), "", "go vet ./..."},
	{"gofmt", regexp.MustCompile(`\bgofmt\s+-[ld]`), "", "gofmt -l ."},
	{"goimports", regexp.MustCompile(`\bgoimports\b`), "", "goimports -l ."},
	{"govulncheck", regexp.MustCompile(`\bgovulncheck\b`), "golang/govulncheck-action", "govulncheck ./..."},
	{"eslint", regexp.MustCompile(`\beslint\b`), "", "eslint ."},
	{"prettier", regexp.MustCompile(`\bprettier\b.*--check`), "", "prettier --check ."},
	{"ruff", regexp.MustCompile(`\bruff\s+(check|format)`), "", "ruff check"},
	{"shellcheck", regexp.MustCompile(`\bshellcheck\b`), "ludeeus/action-shellcheck", "shellcheck"},
	{"actionlint", regexp.MustCompile(`\bactionlint\b`), "", "actionlint"},
	{"clippy", regexp.MustCompile(`\bcargo\s+clippy\b`), "", "cargo clippy"},
}

// detectLinters finds the gating linters CI runs that the local
// verification does not run.
func detectLinters(r *Repo) []Fact {
	localRuns := localStepText(r)
	var out []Fact
	for _, l := range linters {
		if l.run.MatchString(localRuns) {
			continue
		}
		var at []string
		for _, c := range r.cmds {
			if c.Gating && !c.Optional && l.run.MatchString(c.Text) && len(at) < 3 {
				at = append(at, c.Evidence())
			}
		}
		for _, u := range r.CI.Uses {
			if l.uses != "" && u.Gating && !u.Optional && strings.HasPrefix(u.Uses, l.uses) && len(at) < 3 {
				at = append(at, u.Loc.String())
			}
		}
		if len(at) == 0 {
			continue
		}
		claim := fmt.Sprintf("CI gates on %s; `auto verify` does not run it, so its findings first appear in CI — run `%s` before pushing.", l.name, l.local)
		if lint, loc, ok := r.makeLintTarget(); ok && !l.run.MatchString(lint) {
			claim += fmt.Sprintf(" `make lint` runs `%s` instead.", lint)
			at = append(at, loc)
		}
		out = append(out, Fact{ID: Slug("ci-lint", l.name), Claim: claim, Evidence: at})
	}
	return out
}

// localStepText is every command the local verification plan runs, with
// the package scripts its steps call expanded (`npm run test` may run
// eslint).
func localStepText(r *Repo) string {
	var b strings.Builder
	for _, s := range r.localPlan() {
		line := strings.Join(s.Argv, " ")
		b.WriteString(line + "\n")
		for _, l := range r.scriptsAt(".").calls(line) {
			b.WriteString(l.text + "\n")
		}
	}
	return b.String()
}

// makeLintTarget is the first command of the root Makefile's lint target.
func (r *Repo) makeLintTarget() (string, string, bool) {
	m := r.makefileAt(".")
	if m == nil {
		return "", "", false
	}
	lines := m.targetLines("lint", map[string]bool{})
	if len(lines) == 0 {
		return "", "", false
	}
	return lines[0].text, Loc{m.File, lines[0].line}.String(), true
}
