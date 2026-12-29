package verifygate

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

type vitestReport struct {
	Success *bool `json:"success"`
	Results []struct {
		Name       string `json:"name"`
		Message    string `json:"message"`
		Assertions []struct {
			Status   string   `json:"status"`
			Messages []string `json:"failureMessages"`
		} `json:"assertionResults"`
	} `json:"testResults"`
}

func (g *redTarget) vitest(ctx context.Context, old nodeProject, budget time.Duration) (RedVerdict, string, bool) {
	step, ok := old.step(g.owner, "test")
	if !ok {
		return RedUnavailable, "unverified: no test script for " + g.owner, false
	}
	script, ok := vitestCommand(old.packages[g.owner].Scripts["test"])
	if !ok {
		return RedUnavailable, "unverified: no supported Vitest script for " + g.owner, false
	}
	if _, skip := Precheck(step); skip {
		return RedUnavailable, "unverified: Vitest runner or dependencies unavailable", false
	}
	native, files := old.nativeSuite(g.owner, g.tests)
	if len(files) == 0 {
		return native.replayEvidence(ctx, budget)
	}
	deadline := time.Now().Add(budget)
	if step.Argv[0] == "npm" {
		step.Argv = append(step.Argv, "--")
	}
	if !slices.Contains(script, "run") && !slices.Contains(script, "--run") {
		step.Argv = append(step.Argv, "--run")
	}
	// Keep npm and setup output (even valid JSON) out of the reporter channel.
	guard, err := newVitestGuard(old.root)
	if err != nil {
		return RedUnavailable, "unverified: Vitest report directory unavailable", false
	}
	step.Argv = append(step.Argv, "--reporter=json", "--reporter="+guard.module, "--outputFile="+guard.report)
	for _, f := range files {
		rel, err := filepath.Rel(step.Dir, filepath.Join(old.root, filepath.FromSlash(f)))
		if err != nil || !filepath.IsLocal(rel) {
			return RedUnavailable, "unverified: invalid test location", false
		}
		step.Argv = append(step.Argv, "./"+filepath.ToSlash(rel))
	}
	result, err := RunCaptured(ctx, step, nil, budget)
	if err != nil || result.TimedOut {
		return RedUnavailable, "unverified: Vitest did not complete", false
	}
	if !guard.clean(result.Output) {
		return RedUnavailable, "unverified: incomplete Vitest run or unhandled runtime error", false
	}
	body, err := harnessfb.ReadFile(old.root, filepath.Base(filepath.Dir(guard.report))+"/report.json")
	if err != nil {
		return RedUnavailable, "unverified: invalid or missing Vitest report", false
	}
	result.Output = body
	verdict, detail := vitestEvidence(old.root, files, result)
	if verdict == RedUnavailable || len(native.files) == 0 {
		return verdict, detail, false
	}
	other, reason, knownGap := native.replayEvidence(ctx, time.Until(deadline))
	if other == RedUnavailable || other == RedProven {
		verdict = other
	}
	return verdict, detail + "; " + reason, knownGap
}

// Only the dedicated reporter file is passed here.
// Accept only the reporter's file-level evidence for the requested targets.
func vitestEvidence(root string, tests []string, run Captured) (RedVerdict, string) {
	var report vitestReport
	if json.Unmarshal(run.Output, &report) != nil || report.Success == nil || report.Results == nil {
		return RedUnavailable, "unverified: invalid or missing Vitest report"
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return RedUnavailable, "unverified: scratch root unavailable"
	}
	expected := map[string]bool{}
	for _, f := range tests {
		expected[filepath.Join(real, filepath.FromSlash(f))] = true
	}
	passed, failed := 0, 0
	for _, file := range report.Results {
		name := filepath.Clean(file.Name)
		if file.Message != "" || !expected[name] || len(file.Assertions) == 0 {
			return RedUnavailable, "unverified: Vitest setup error or unexpected file"
		}
		delete(expected, name)
		for _, a := range file.Assertions {
			switch a.Status {
			case "passed":
				passed++
			case "failed":
				if len(a.Messages) == 0 {
					return RedUnavailable, "unverified: no assertion message"
				}
				for _, m := range a.Messages {
					if !vitestAssertion(m) {
						return RedUnavailable, "unverified: Vitest runtime or setup error"
					}
				}
				failed++
			default:
				return RedUnavailable, "unverified: skipped or incomplete Vitest assertion"
			}
		}
	}
	if len(expected) != 0 || passed+failed == 0 {
		return RedUnavailable, "unverified: not all Vitest files ran"
	}
	detail := fmt.Sprintf("Vitest on HEAD: %d passed, %d assertion failures", passed, failed)
	if run.Exit == 0 && *report.Success && failed == 0 {
		return RedPassesBefore, detail
	}
	if run.Exit == 1 && !*report.Success && failed > 0 {
		return RedProven, detail
	}
	return RedUnavailable, "unverified: Vitest exit disagrees with assertions"
}
