package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

const workspaceVerifyHelp = "Outside a Git work tree, list trusted child repositories in .autopus/workspace.yaml " +
	"(repositories: [web, services/api]). Only those repositories can run commands. Symlinks are rejected, linked worktrees are skipped, " +
	"and changed repositories share the Stop budget."

type verifyChild struct {
	path, root string
	changed    []string
}

// Resolve the complete execution allow-list before running any builds. The
// general workspace status scanner also includes unlisted siblings, which
// must never get to supply executable scripts to a Stop hook.
func verifyChildren(ctx context.Context, dir string) ([]verifyChild, error) {
	paths, err := setup.DeclaredWorkspacePaths(dir)
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	var children []verifyChild
	seen := map[string]bool{}
	for _, rel := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		target := filepath.Join(dir, filepath.FromSlash(rel))
		info, err := os.Lstat(filepath.Join(target, ".git"))
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			continue // linked worktree or submodule
		}
		root, changed, ok := verifygate.StopChanges(ctx, target)
		if !ok || !sameRepository(root, target) {
			return nil, fmt.Errorf("cannot verify workspace repository %q", rel)
		}
		if !seen[root] {
			children = append(children, verifyChild{rel, root, changed})
			seen[root] = true
		}
	}
	return children, nil
}

func sameRepository(root, target string) bool {
	actual, err := os.Stat(root)
	if err != nil {
		return false
	}
	expected, err := os.Lstat(target)
	return err == nil && expected.IsDir() && os.SameFile(actual, expected)
}

func verificationTargets(ctx context.Context, dir string) ([]verifyChild, error) {
	root, changed, ok := verifygate.StopChanges(ctx, dir)
	if ok {
		return []verifyChild{{root: root, changed: changed}}, nil
	}
	if root != "" {
		return nil, fmt.Errorf("cannot read Git status in %s", root)
	}
	children, err := verifyChildren(ctx, dir)
	if err == nil && len(children) == 0 {
		err = fmt.Errorf("%s is not inside a git work tree. %s", dir, workspaceVerifyHelp)
	}
	return children, err
}

func planForDirectory(cmd *cobra.Command, dir string, budget time.Duration) (verifyPlanOutput, error) {
	children, err := verificationTargets(cmd.Context(), dir)
	if err != nil {
		return verifyPlanOutput{}, err
	}
	if repo := children[0]; repo.path == "" {
		return buildVerifyPlan(repo.root, repo.changed, planBudget(cmd, repo.root, budget)), nil
	}
	budget = planBudget(cmd, dir, budget)
	out := buildVerifyPlan(dir, nil, budget)
	out.Workspace = true
	for _, child := range children {
		for _, file := range child.changed {
			out.Changed = append(out.Changed, child.path+"/"+file)
		}
		plan := buildVerifyPlan(child.root, child.changed, budget)
		out.Steps = append(out.Steps, plan.Steps...)
	}
	if len(out.Changed) > 0 {
		out.Note = fmt.Sprintf(verifyPlanNote, budget) + " " + workspaceVerifyHelp
		if len(out.Steps) == 0 {
			out.Note = "No build or test toolchain covers the changed repositories."
		}
	}
	return out, nil
}

func printVerifyResults(cmd *cobra.Command, dir string) error {
	w := cmd.OutOrStdout()
	children, err := verificationTargets(cmd.Context(), dir)
	if err != nil {
		return err
	}
	for _, child := range children {
		if child.path != "" {
			fmt.Fprintf(w, "[%s]\n", terminalSafe(child.path))
		}
		if err := printLastRun(cmd, w, child.root); err != nil {
			return err
		}
	}
	return nil
}

func stopWorkspace(cmd *cobra.Command, in stopHookInput, dir string, budget time.Duration, followup bool) stopHookOutput {
	original := cmd.Context()
	ctx, cancel := context.WithTimeout(original, budget)
	defer cancel()
	children, err := verifyChildren(ctx, dir)
	if err != nil {
		return stopHookOutput{SystemMessage: "auto verify stop: workspace unverified: " + err.Error()}
	}
	var active []verifyChild
	for _, child := range children {
		if len(child.changed) > 0 {
			active = append(active, child)
		}
	}
	if len(active) == 0 {
		return stopHookOutput{}
	}
	// Codex's sub-agent markers refer to the original session. Check them
	// before scoping the cache and the review/followup state by repository.
	if backgroundWriters(in) > 0 {
		return stopHookOutput{SystemMessage: "auto verify stop: background agents active; workspace verification deferred to the next stop"}
	}
	cmd.SetContext(ctx)
	defer cmd.SetContext(original)
	var out stopHookOutput
	// A stable share is part of each tree hash; elapsed wall time must not
	// invalidate an otherwise reusable result on the very next Stop.
	share := budget / time.Duration(len(active))
	for _, child := range active {
		if ctx.Err() != nil {
			out.SystemMessage = joinWarnings(out.SystemMessage, child.path+": workspace verification unfinished: "+ctx.Err().Error())
			continue
		}
		scoped := in
		scoped.Cwd = child.root
		scoped.SessionID = in.SessionID + "-" + followupTreeKey(child.root)
		result := stopRepository(cmd, scoped, child.root, child.changed, share, followup)
		if result.Decision == "block" {
			out.Decision = "block"
			out.Reason = joinWarnings(out.Reason, "["+child.path+"] "+result.Reason)
		}
		if result.SystemMessage != "" {
			out.SystemMessage = joinWarnings(out.SystemMessage, "["+child.path+"] "+result.SystemMessage)
		}
	}
	return out
}

func stopRepository(cmd *cobra.Command, in stopHookInput, root string, changed []string, budget time.Duration, followup bool) stopHookOutput {
	budget = stopBudget(cmd, root, budget)
	a := &stopAttempt{At: time.Now().UTC(), debtBudget: min(budget, debtStopBudget)}
	if cmd.Flags().Changed("budget") {
		// Explicit requests reserve up to a tenth for cold indexing. Keep the
		// default short for interactive hooks, and respect the workspace share.
		a.debtBudget = min(budget, max(debtStopBudget, budget/10))
	}
	key := followupTreeKey(root)
	// A bare CLI invocation must not share the global "unknown" pass with
	// another checkout that happens to have the same HEAD and file contents.
	if in.SessionID == "" {
		in.SessionID = "anonymous-" + key
	}
	lock, err := beginStopAttempt(cmd.Context(), key, a)
	if err != nil {
		return stopHookOutput{SystemMessage: attemptWarning(err)}
	}
	defer func() { _ = lock.Unlock() }()
	in.attempt = a
	block, warning := preBuildGates(cmd.Context(), in, root, changed)
	if block == nil {
		if early := deletedTestGate(cmd.Context(), in, root, changed); early != nil {
			result := withSecretWarning(*early, warning)
			block = &result
		}
	}
	var out stopHookOutput
	if block != nil {
		out = *block
		a.Problem = joinWarnings(a.Problem, "Verification blocked before build: "+firstLine(block.Reason))
	} else {
		out = withSecretWarning(verifyChanged(cmd, in, root, changed, budget, followup), warning)
		if a.Problem != "" && out.Decision == "block" {
			a.Problem = joinWarnings(a.Problem, firstLine(out.Reason))
		}
	}
	// Leave the start record on panic, cancellation or process death. Only a
	// completed attempt can make the underlying build visible to reviewers.
	if cmd.Context().Err() == nil {
		if err := a.finish(key); err != nil {
			return withSecretWarning(out, attemptWarning(err))
		}
	}
	return out
}
