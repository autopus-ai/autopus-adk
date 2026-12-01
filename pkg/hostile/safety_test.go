package hostile

import (
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// H1: a command that ignores --dry-run, and a declared command with
// arguments, run only in throwaway clones with an isolated HOME: nothing
// lands in the checkout or the real HOME.
func TestRun_WritingRunsNeverTouchTheCheckoutOrHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := fixtureRepo(t)
	writeFiles(t, dir, map[string]string{"internal/cli/write.go": strings.Replace(fixtureWrite, `"wrote"`, `"wrote it"`, 1)})
	r := runSet(t, dir, Declared{Name: "write", Args: []string{"--force"}})
	if got := scenariosRun(r, "write", "--force"); !slices.Equal(got, writeScenarios) {
		t.Fatalf("positive control: the declared run ran in %v\n%s", got, r.Text())
	}
	for _, res := range r.Runs {
		if res.Command == "write" && !res.NotRun && !strings.Contains(res.Output, "wrote it") {
			t.Errorf("%s did not run the command: %q", res.Scenario, res.Output)
		}
	}
	for _, p := range []string{filepath.Join(dir, "written.txt"), filepath.Join(home, ".toolstate")} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("a hostile run wrote %s", p)
		}
	}
	// The uncommitted change is in the clones: the binary is built from
	// the work tree, and the copies carry it too.
	if r.Status != "same" {
		t.Errorf("status %s\n%s", r.Status, r.Text())
	}
}

// H3: offline denies the network where the platform can; otherwise the
// report says only the proxy variables were set.
func TestRun_OfflineCutsTheNetworkOrSaysItDidNot(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer func() { _ = l.Close() }()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	dir := fixtureRepo(t)
	writeFiles(t, dir, map[string]string{"internal/cli/net.go": strings.Replace(fixtureNet, `"dial ok"`, `"dial worked"`, 1)})
	r := runSet(t, dir, Declared{Name: "net", Args: []string{l.Addr().String()}})
	byScenario := map[string]string{}
	for _, res := range r.Runs {
		if res.Command == "net" && len(res.Args) == 1 && res.Args[0] != "--help" {
			byScenario[res.Scenario] = res.Output
		}
	}
	if byScenario[Normal] != "dial worked" {
		t.Fatalf("positive control: the normal run reaches the listener: %q\n%s", byScenario[Normal], r.Text())
	}
	if strings.HasPrefix(r.OfflineMode, "network denied") {
		if byScenario[Offline] != "dial failed" {
			t.Errorf("offline claims the network is denied but the dial got %q", byScenario[Offline])
		}
	} else if !strings.Contains(r.OfflineMode, "raw TCP and DNS still reach the network") {
		t.Errorf("offline mode does not say what it covers: %q", r.OfflineMode)
	}
	if !strings.Contains(r.Text(), "Offline means: ") {
		t.Errorf("report does not state the offline mode:\n%s", r.Text())
	}
}

// H6: the isolated HOME takes every home-scoped variable with it.
func TestIsolatedEnv_DropsHomeScopedVariables(t *testing.T) {
	base := []string{"HOME=/real", "CODEX_HOME=/real/.codex", "CLAUDE_CONFIG_DIR=/real/.claude", "ORCA_CODEX_HOME=/real/o",
		"ORCA_CLAUDE_CONFIG_DIR=/real/oc", "XDG_CONFIG_HOME=/real/.config", "GOPATH=/real/go", "PATH=/bin", "TMPDIR=/t"}
	env := isolatedEnv(base, "/iso", "/iso-tmp")
	for _, kv := range env {
		if strings.Contains(kv, "/real") && !strings.HasPrefix(kv, "GOPATH=") {
			t.Errorf("leaked into the isolated HOME: %s", kv)
		}
	}
	for _, want := range []string{"HOME=/iso", "TMPDIR=/iso-tmp", "PATH=/bin", "GOPATH=/real/go"} {
		if !slices.Contains(env, want) {
			t.Errorf("missing %s in %v", want, env)
		}
	}
}

// H5: a configured duration is content; a measured one and the run's own
// temporary paths are not.
func TestNormalize_KeepsSettingsHidesMeasurements(t *testing.T) {
	if normalize("timeout 30s", nil, "") == normalize("timeout 5s", nil, "") {
		t.Error("a changed setting (timeout 30s vs 5s) was hidden")
	}
	if normalize("done in 1.25s", nil, "") != normalize("done in 0.75s", nil, "") {
		t.Error("a measured duration still differs")
	}
	if normalize("failed (23s)", nil, "") != normalize("failed (20s)", nil, "") {
		t.Error("an elapsed time in parentheses still differs")
	}
	if normalize("took 3s", nil, "") != "took <DURATION>" {
		t.Errorf("took 3s -> %q", normalize("took 3s", nil, ""))
	}
	a := normalize("cache at /s/tmp-normal/run-123/x.db", nil, "/s/tmp-normal")
	b := normalize("cache at /s/tmp-offline/run-987/x.db", nil, "/s/tmp-offline")
	if a != b || a != "cache at <TMP>" {
		t.Errorf("temporary paths: %q vs %q", a, b)
	}
}

// H4: a run the budget cut short is not run, and a report with runs that
// were not compared is never "every scenario matches".
func TestRunOne_BudgetCutIsNotRunAndNeverSame(t *testing.T) {
	sh := scenario{name: Offline, dir: t.TempDir(), env: os.Environ(), tmp: filepath.Join(t.TempDir(), "tmp")}
	c := Command{Path: []string{"-c", "sleep 5"}}
	cut := runOne(t.Context(), "/bin/sh", c, nil, sh, nil, 30*time.Second, time.Now().Add(time.Second))
	if !cut.NotRun || cut.TimedOut {
		t.Errorf("budget-cut run: %+v", cut)
	}
	hung := runOne(t.Context(), "/bin/sh", c, nil, sh, nil, time.Second, time.Now().Add(time.Minute))
	if hung.NotRun || !hung.TimedOut {
		t.Errorf("full-time run: %+v", hung)
	}

	cmd := Command{Path: []string{"x"}, Runs: [][]string{{"--help"}}}
	var runs []Result
	for _, s := range Scenarios {
		runs = append(runs, Result{Command: "x", Args: []string{"--help"}, Scenario: s, Output: "same"})
	}
	all := Report{Commands: []Command{cmd}, Runs: runs}.finish()
	if all.Status != "same" {
		t.Fatalf("positive control: every pair ran and matched: %s", all.Status)
	}
	runs[3] = Result{Command: "x", Args: []string{"--help"}, Scenario: Scenarios[3], NotRun: true, Exit: -1}
	part := Report{Commands: []Command{cmd}, Runs: runs}.finish()
	if part.Status != "incomplete" || len(part.Differences) != 0 || strings.Contains(part.Text(), "matches") {
		t.Errorf("status %s, %d differences\n%s", part.Status, len(part.Differences), part.Text())
	}
	stuck := slices.Clone(runs)
	for i := range stuck {
		stuck[i] = Result{Command: "x", Args: []string{"--help"}, Scenario: stuck[i].Scenario, Exit: -1, TimedOut: true, Output: "partial " + stuck[i].Scenario}
	}
	if r := (Report{Commands: []Command{cmd}, Runs: stuck}).finish(); len(r.Differences) != 0 {
		t.Errorf("hung everywhere compared partial output: %+v", r.Differences)
	}
	stuck[2].TimedOut, stuck[2].Exit = false, 0
	if r := (Report{Commands: []Command{cmd}, Runs: stuck}).finish(); len(r.Differences) != 1 {
		t.Errorf("positive control: finishing where normal stuck is a difference: %+v", r.Differences)
	}
	missing := Report{Commands: []Command{cmd}, Runs: runs[:2]}.finish()
	if missing.Status != "incomplete" {
		t.Errorf("scenarios never set up: status %s", missing.Status)
	}
}
