package cli

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/execcheck"
	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
)

// A standalone fixture outside the active scenarios remains a one-off run.
// An active case contributes to the same evidence used by resume and intent.
func runQAActiveCase(ctx context.Context, dir, file, spec string, c testscenario.Case) (execcheck.Result, error) {
	var empty execcheck.Result
	root, err := filepath.Abs(dir)
	if err != nil {
		return empty, err
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return empty, err
	}
	if filepath.Dir(abs) != filepath.Join(root, testscenario.DirRel) || filepath.Ext(abs) != ".yaml" {
		return execcheck.Run(ctx, dir, *c.Automation.Exec)
	}
	lock, err := qaStateLock(ctx, root)
	if err != nil {
		return empty, err
	}
	defer func() { _ = lock.Unlock() }()
	scope, err := qaScope(ctx, root)
	if err != nil {
		return empty, err
	}
	var state qaExecReport
	if err := readQAState(root, qaRunFile, qaRunSchema, &state); err != nil && !os.IsNotExist(err) {
		return empty, err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return empty, err
	}
	row := qaCaseResult{File: filepath.ToSlash(rel), Spec: spec, AC: c.Ac, ID: c.ID}
	updated := qaExecReport{Schema: qaRunSchema, Scope: scope}
	if state.Scope == scope {
		for _, prev := range state.Cases {
			if prev.key() != row.key() {
				updated.add(prev)
			}
		}
	}
	if err := saveQAState(root, qaRunFile, updated); err != nil {
		return empty, err
	}
	start := time.Now()
	result, runErr := execcheck.Run(ctx, root, *c.Automation.Exec)
	if ctx.Err() != nil {
		return empty, ctx.Err()
	}
	row.Seconds = time.Since(start).Seconds()
	row.Finished = time.Now().UTC()
	switch {
	case runErr != nil:
		row.Status = "error"
	case result.Passed():
		row.Status = "passed"
	default:
		row.Status = "failed"
		for _, m := range result.Mismatches {
			row.Fields = append(row.Fields, m.Field)
		}
	}
	updated.add(row)
	if err := saveQAState(root, qaRunFile, updated); err != nil {
		return empty, err
	}
	return result, runErr
}
