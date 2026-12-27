package verifygate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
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

func (g *redTarget) vitest(ctx context.Context, old nodeProject, budget time.Duration) (RedVerdict, string) {
	for _, file := range g.tests {
		if old.owner(file) != g.owner {
			return RedUnavailable, "unverified: package owner changed"
		}
	}
	step, ok := old.step(g.owner, "test")
	if !ok {
		return RedUnavailable, "unverified: no test script for " + g.owner
	}
	script := strings.Fields(old.packages[g.owner].Scripts["test"])
	if len(script) == 0 || filepath.Base(script[0]) != "vitest" {
		return RedUnavailable, "unverified: no supported Vitest script for " + g.owner
	}
	if _, skip := Precheck(step); skip {
		return RedUnavailable, "unverified: Vitest runner or dependencies unavailable"
	}
	if step.Argv[0] == "npm" {
		step.Argv = append(step.Argv, "--")
	}
	if !slices.Contains(script, "run") && !slices.Contains(script, "--run") {
		step.Argv = append(step.Argv, "--run")
	}
	step.Argv = append(step.Argv, "--reporter=json")
	for _, f := range g.tests {
		rel, err := filepath.Rel(step.Dir, filepath.Join(old.root, filepath.FromSlash(f)))
		if err != nil || !filepath.IsLocal(rel) {
			return RedUnavailable, "unverified: invalid test location"
		}
		step.Argv = append(step.Argv, "./"+filepath.ToSlash(rel))
	}
	result, err := RunCaptured(ctx, step, nil, budget)
	if err != nil || result.TimedOut {
		return RedUnavailable, "unverified: Vitest did not complete"
	}
	return vitestEvidence(old.root, g.tests, result)
}

// Package managers may print banners before JSON and diagnostics after it.
// Accept only the reporter's file-level evidence for the requested targets.
func vitestEvidence(root string, tests []string, run Captured) (RedVerdict, string) {
	var report vitestReport
	found := false
	for _, line := range bytes.Split(run.Output, []byte("\n")) {
		var candidate vitestReport
		if json.Unmarshal(line, &candidate) == nil && candidate.Success != nil && candidate.Results != nil {
			if found {
				return RedUnavailable, "unverified: ambiguous Vitest output"
			}
			found = true
			report = candidate
		}
	}
	if !found {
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
					m = strings.TrimSpace(m)
					if !strings.HasPrefix(m, "AssertionError:") && !strings.HasPrefix(m, "AssertionError [") &&
						!strings.HasPrefix(m, "TestingLibraryElementError:") {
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
