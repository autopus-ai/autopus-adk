package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/testgate"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// envTestGate overrides hooks.test_gate: "on" or "off".
const envTestGate = "AUTOPUS_TEST_GATE"

// testGateState reports whether the test gate is on for a project whose
// config is cfg (nil when it has none), and what decided it.
func testGateState(cfg *config.HarnessConfig) (bool, string) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(envTestGate))) {
	case "on", "1", "true":
		return true, envTestGate
	case "off", "0", "false":
		return false, envTestGate
	}
	if cfg != nil && cfg.Hooks.TestGate != nil {
		return cfg.Hooks.IsTestGateEnabled(), "hooks.test_gate"
	}
	return true, "default"
}

// testGateReason returns why a test command is refused, or "" to allow it.
// Each run is judged by the repository it is in, wherever the session's own
// directory is, and by that repository's config.
func testGateReason(ctx context.Context, command, dir string) string {
	if on, by := testGateState(nil); !on && by == envTestGate {
		return ""
	}
	// Reading the text is cheap; only a command that names tests goes on.
	d := testgate.Decide(command, dir, func(root string) []testgate.Cover {
		if root != testgate.RepoRoot(dir) {
			return nil // the Stop hook verifies the session's own repository only
		}
		return stopHookCovers(ctx, root)
	})
	if d == nil {
		return ""
	}
	where := d.Run.Dir
	if where == "" {
		where = dir
	}
	if on, _ := testGateState(nearestConfig(where)); !on {
		return ""
	}
	recordTestGate(d, where)
	if d.Reason != "" {
		return ""
	}
	how := fmt.Sprintf(" If this run is needed (reproducing a CI failure, a shared fixture or build change), give the reason: "+
		"`%s='<why>' <command>`.", testgate.ReasonVar)
	if d.Mutation {
		return terminalSafe("Test gate: this hand-written mutation loop over `" + d.Run.Match + "` was not started. " +
			"`auto verify mutate` breaks the changed Go lines and runs only the changed tests, within a time and count limit, " +
			"without editing the work tree (after a commit: --base <ref>; tests behind a build tag: verify.mutation.tags)." + how)
	}
	return terminalSafe(fmt.Sprintf("Test gate: `%s` was not started, because %s runs the same tests. "+
		"Run what your change needs instead: %s.%s `auto verify policy` lists what is covered.",
		d.Run.Match, d.Source, narrowerCommand(ctx, d), how))
}

// stopHookCovers lists what the Stop hook would run at the end of this
// session for root's uncommitted changes. A hook that is off, or whose last
// run here ran out of time, covers nothing.
func stopHookCovers(ctx context.Context, root string) []testgate.Cover {
	cfg := nearestConfig(root)
	if cfg == nil || !cfg.Hooks.IsVerifyStopEnabled() || strings.EqualFold(os.Getenv("AUTOPUS_VERIFY_STOP"), "off") {
		return nil
	}
	if last, ok := readLastRun(root); ok && last.Kind == lastUnverified {
		return nil
	}
	// root stays as the command named it; git would resolve a symlink in it.
	_, changed, ok := verifygate.StopChanges(ctx, root)
	if !ok || len(changed) == 0 {
		return nil
	}
	var covers []testgate.Cover
	for _, step := range verifygate.StopPlan(root, changed) {
		if planScope(step) == "whole" {
			covers = append(covers, testgate.Planned(step.Argv, step.Dir, "the Stop hook (at the end of this turn)")...)
		}
	}
	return covers
}

// narrowerCommand is what to run instead of d.
func narrowerCommand(ctx context.Context, d *testgate.Denial) string {
	switch d.Run.Tool {
	case "go":
		if command := changedGoTests(ctx, d.Run); command != "" {
			return "the tests this change edited, `" + command + "`, or others by name with -run"
		}
		return "`go test -run '^TestName$' ./the/package`"
	case "cargo":
		return "`cargo test <test name or module>`"
	case "pytest":
		return "`pytest path/to/test_file.py`"
	case "playwright":
		return "`playwright test path/to/file.spec.ts`"
	}
	return "`" + d.Run.Tool + " path/to/file.test.ts`"
}

// maxNarrowCommand keeps the suggested command short enough to read.
const maxNarrowCommand = 400

// changedGoTests runs the tests the change edited, built as run is.
func changedGoTests(ctx context.Context, run testgate.Run) string {
	dir := run.Dir
	root := testgate.RepoRoot(dir)
	_, changed, ok := verifygate.ChangedFiles(ctx, dir)
	if !ok || root == "" {
		return ""
	}
	names, pkgs := verifygate.ChangedGoTests(root, changed)
	if len(names) == 0 {
		return ""
	}
	// The packages are relative to the repository; go wants the module.
	module := dir
	for ; !regularFile(filepath.Join(module, "go.mod")); module = filepath.Dir(module) {
		if module == filepath.Dir(module) {
			return ""
		}
	}
	prefix, err := filepath.Rel(root, module)
	if err != nil {
		return ""
	}
	var inside []string
	for _, p := range pkgs {
		rel, err := filepath.Rel(prefix, filepath.Clean(p))
		if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
			return ""
		}
		inside = append(inside, "./"+strings.TrimPrefix(filepath.ToSlash(rel), "./"))
	}
	flags := ""
	if run.Race {
		flags = "-race "
	}
	if len(run.Tags) > 0 {
		flags += "-tags " + strings.Join(run.Tags, ",") + " "
	}
	command := "go test " + flags + "-run '^(" + strings.Join(names, "|") + ")$' " + strings.Join(inside, " ")
	if module != dir {
		command = "cd " + shellQuote(module) + " && " + command
	}
	if len(command) > maxNarrowCommand {
		return ""
	}
	return command
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// recordTestGate counts the refusal, or the reason that lifted it. Counting
// never changes the verdict.
func recordTestGate(d *testgate.Denial, dir string) {
	git, err := harnessfb.GitDir(dir)
	if err != nil {
		return
	}
	kind := fieldmetrics.TestGateBlock
	if d.Reason != "" {
		kind = fieldmetrics.TestGateReason
	}
	_ = fieldmetrics.Record(git, fieldmetrics.Event{Kind: kind, Subject: d.Run.Tool, Detail: d.Reason})
}
