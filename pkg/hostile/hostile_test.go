package hostile

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

func runSet(t *testing.T, dir string, declared ...Declared) Report {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return Run(ctx, Options{Root: dir, Declared: declared, Budget: 4 * time.Minute})
}

func scenariosRun(r Report, command string, args ...string) []string {
	var out []string
	for _, res := range r.Runs {
		if res.Command == command && slices.Equal(res.Args, args) && !res.NotRun {
			out = append(out, res.Scenario)
		}
	}
	return out
}

func TestRun_ShallowCloneDifferenceIsReported(t *testing.T) {
	dir := fixtureRepo(t)
	// Touch the helper status reaches, not its constructor.
	writeFiles(t, dir, map[string]string{"internal/cli/status.go": strings.Replace(fixtureStatus,
		`"shallow: "`, `"shallow repository: "`, 1)})
	r := runSet(t, dir)
	if len(r.Commands) != 1 || r.Commands[0].Name() != "status" {
		t.Fatalf("want only status touched, got %+v\n%s", r.Commands, r.Text())
	}
	if got := scenariosRun(r, "status", "--dry-run"); !slices.Equal(got, writeScenarios) {
		t.Fatalf("status --dry-run ran in %v, want every write scenario\n%s", got, r.Text())
	}
	if got := scenariosRun(r, "status", "--help"); !slices.Equal(got, Scenarios) {
		t.Fatalf("status --help ran in %v, want every scenario\n%s", got, r.Text())
	}
	if r.Status != "differences" {
		t.Fatalf("status %s\n%s", r.Status, r.Text())
	}
	var shallow *Difference
	for i, d := range r.Differences {
		if d.Scenario == ShallowClone && d.Command == "status" {
			shallow = &r.Differences[i]
		}
		if d.Scenario != ShallowClone {
			t.Errorf("unexpected difference in %s: %+v", d.Scenario, d)
		}
	}
	if shallow == nil || shallow.NormalLine != "shallow repository: false" || shallow.Line != "shallow repository: true" {
		t.Fatalf("shallow difference missing or wrong: %+v\n%s", shallow, r.Text())
	}
	if !strings.Contains(r.Text(), "Differs: `status --dry-run` in shallow-clone: exit 0 (normal) vs 0 (shallow-clone)") {
		t.Errorf("text:\n%s", r.Text())
	}
}

func TestRun_SameEverywhereReportsNoDifference(t *testing.T) {
	dir := fixtureRepo(t)
	writeFiles(t, dir, map[string]string{"internal/cli/greet.go": strings.Replace(fixtureGreet, `"hello from "`, `"hi from "`, 1)})
	r := runSet(t, dir)
	if len(r.Commands) != 1 || r.Commands[0].Name() != "greet" {
		t.Fatalf("want only greet touched, got %+v", r.Commands)
	}
	// greet prints its working directory, which differs in every scenario
	// but normal: the comparison must see through it.
	if got := scenariosRun(r, "greet", "--dry-run"); !slices.Equal(got, writeScenarios) {
		t.Fatalf("greet ran in %v\n%s", got, r.Text())
	}
	if r.Status != "same" || len(r.Differences) != 0 {
		t.Fatalf("status %s\n%s", r.Status, r.Text())
	}
	if !strings.Contains(r.Text(), "every scenario ran and matches") {
		t.Errorf("text:\n%s", r.Text())
	}
}

func TestRun_NoChangedCommandRunsNothing(t *testing.T) {
	dir := fixtureRepo(t)
	writeFiles(t, dir, map[string]string{"README.md": "# tool\n\nmore\n"})
	r := runSet(t, dir)
	if r.Status != "no-commands" || len(r.Runs) != 0 {
		t.Fatalf("status %s, runs %d", r.Status, len(r.Runs))
	}
	if !strings.Contains(r.Text(), "no new or changed command") {
		t.Errorf("text: %s", r.Text())
	}
	// Positive control in the same repository: a declared command whose
	// paths match the README change runs.
	r = runSet(t, dir, Declared{Name: "greet", Paths: []string{"*.md"}})
	if len(r.Commands) != 1 || len(scenariosRun(r, "greet", "--help")) != len(Scenarios) {
		t.Fatalf("declared command not run: %+v\n%s", r.Commands, r.Text())
	}
}

func TestRun_NewCommandIsTouched(t *testing.T) {
	dir := fixtureRepo(t)
	writeFiles(t, dir, map[string]string{
		"internal/cli/root.go": strings.Replace(fixtureRoot, "newSleepCmd())", "newSleepCmd(), newByeCmd())", 1),
		"internal/cli/bye.go": "package cli\n\nimport \"github.com/spf13/cobra\"\n\n" +
			"func newByeCmd() *cobra.Command { return &cobra.Command{Use: \"bye\", Short: \"Leave\"} }\n",
	})
	r := runSet(t, dir)
	var names []string
	for _, c := range r.Commands {
		names = append(names, c.Name())
	}
	if !slices.Equal(names, []string{"bye"}) {
		t.Fatalf("touched %v, want [bye] (adding a child does not touch its siblings)\n%s", names, r.Text())
	}
}

func TestNormalize_HidesPathsAndTimes(t *testing.T) {
	got := normalize("at /tmp/x/repo/a.go 2026-01-02T03:04:05Z took 1.5s", []string{"/tmp/x/repo"}, "")
	if got != "at <DIR>/a.go <TIME> took <DURATION>" {
		t.Errorf("normalize = %q", got)
	}
	if normalize("exit 1 at /other", []string{"/tmp/x"}, "") != "exit 1 at /other" {
		t.Error("unrelated text changed")
	}
}
