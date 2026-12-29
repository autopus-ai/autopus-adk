package verifygate

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
)

type redTarget struct {
	language       string
	owner          string
	sources, tests []string
}

func redTargets(p nodeProject, change RedResult) []*redTarget {
	var groups []*redTarget
	add := func(f string, test bool) {
		lang, owner := "", ""
		switch ext := path.Ext(f); {
		case ext == ".go":
			lang = "Go"
		case ext == ".py":
			lang = "Python"
		case slices.Contains(nodeExts, ext):
			lang, owner = "web", p.owner(f)
		default:
			return
		}
		var g *redTarget
		for _, x := range groups {
			if x.language == lang && x.owner == owner {
				g = x
				break
			}
		}
		if g == nil {
			g = &redTarget{language: lang, owner: owner}
			groups = append(groups, g)
		}
		if test {
			g.tests = append(g.tests, f)
		} else {
			g.sources = append(g.sources, f)
		}
	}
	for _, f := range change.Sources {
		add(f, false)
	}
	for _, f := range change.Tests {
		add(f, true)
	}
	return groups
}

// A test-only edit can provide context, never proof about another language.
// Missing evidence also cannot become an all-pass verdict.
func evaluateRed(ctx context.Context, root, scratch string, change RedResult, budget time.Duration) RedResult {
	current, previous := nodeProjectAt(root), nodeProjectAt(scratch)
	groups := redTargets(current, change)
	deadline := time.Now().Add(budget)
	overall := RedProven
	reviewable := true
	var notes []string
	var weak, missing RedResult
	for _, g := range groups {
		if len(g.tests) == 0 {
			missing.Sources = append(missing.Sources, g.sources...)
			continue
		}
		verdict, reason, knownGap := g.replay(ctx, current, previous, time.Until(deadline))
		if g.language == "web" || len(groups) > 1 || verdict == RedUnavailable {
			notes = append(notes, fmt.Sprintf("%s [%s]: %s", g.language, strings.Join(g.tests, ", "), reason))
		}
		if verdict == RedUnavailable {
			overall = RedUnavailable
			reviewable = reviewable && knownGap
		}
		if len(g.sources) > 0 && verdict == RedPassesBefore {
			weak.Tests = append(weak.Tests, g.tests...)
			weak.Sources = append(weak.Sources, g.sources...)
		}
	}
	detail := strings.Join(notes, "; ")
	if len(missing.Sources) > 0 {
		missing.Verdict, missing.Detail = RedNoTest, detail
		return missing
	}
	if len(weak.Sources) > 0 {
		weak.Verdict, weak.Detail = RedPassesBefore, detail
		weak.Reviewable = reviewable
		return weak
	}
	change.Verdict, change.Detail = overall, detail
	change.Reviewable = overall == RedUnavailable && reviewable
	return change
}

func (g *redTarget) replay(ctx context.Context, current, old nodeProject, budget time.Duration) (RedVerdict, string, bool) {
	if budget <= 0 || ctx.Err() != nil {
		return RedUnavailable, "unverified: time exhausted or interrupted", false
	}
	if g.language == "web" {
		if _, ok := current.step(g.owner, "test"); !ok {
			return RedUnavailable, "unverified: no test script for " + g.owner, false
		}
		for _, file := range g.tests {
			if old.owner(file) != g.owner {
				return RedUnavailable, "unverified: package owner changed", false
			}
		}
		before, _ := old.nativeSuite(g.owner, g.tests)
		after, _ := current.nativeSuite(g.owner, g.tests)
		if !slices.Equal(before.files, after.files) {
			return RedUnavailable, "unverified: test runner changed", false
		}
		return g.vitest(ctx, old, budget)
	}
	steps := redSteps(old.root, g.tests)
	if len(steps) != 1 {
		return RedUnavailable, "unverified: no targeted test command", false
	}
	step := steps[0]
	if g.language == "Go" {
		step.Argv = slices.Insert(step.Argv, 2, "-json")
	}
	run, err := RunCaptured(ctx, step, nil, budget)
	if err != nil || run.TimedOut || run.Exit < 0 || run.Exit > 1 {
		return RedUnavailable, "unverified: runner unavailable, interrupted or timed out", false
	}
	if g.language == "Go" {
		outcomes := GoTestOutcomes(run.Output)
		if run.Exit == 0 {
			names, _ := ChangedGoTests(old.root, g.tests)
			for _, name := range names {
				seen := false
				for key, outcome := range outcomes {
					if strings.HasSuffix(key, "."+name) && outcome.Action == "pass" {
						seen = true
						break
					}
				}
				if !seen {
					return RedUnavailable, "unverified: missing or skipped " + name, false
				}
			}
		} else if len(outcomes) == 0 && !strings.Contains(string(run.Output), "undefined:") {
			return RedUnavailable, "unverified: Go test did not start", false
		}
	}
	if run.Exit == 1 {
		return RedProven, "failed on HEAD", false
	}
	return RedPassesBefore, "passed on HEAD", false
}
