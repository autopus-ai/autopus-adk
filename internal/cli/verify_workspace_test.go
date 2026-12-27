package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func newVerifyWorkspace(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("AUTOPUS_DISK_AUTO_RECLAIM", "off")
	t.Setenv("AUTOPUS_VERIFY_STOP", "on")
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".autopus"), 0755))
	for _, rel := range []string{"services/api", "web", "other", "clean"} {
		dir := filepath.Join(root, rel)
		runGitCommand(t, root, "init", "-q", dir)
		writeTestFile(t, dir, "go.mod", "module example.org/stop\n\ngo 1.22\n")
		writeTestFile(t, dir, "app.go", "package app\nconst Answer = 42\n")
		runGitCommand(t, dir, "add", ".")
		runGitCommand(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "base")
	}
	runGitCommand(t, filepath.Join(root, "web"), "worktree", "add", "--detach", filepath.Join(root, "linked"))
	for _, rel := range []string{"web", "services/api", "other", "linked"} {
		writeTestFile(t, root, rel+"/app.go", "package app\nconst Answer = badValue\n")
	}
	writeTestFile(t, root, "web/new.go", "package app\n")
	return root
}

func TestVerifyWorkspaceStopPlanAndLast(t *testing.T) {
	root := newVerifyWorkspace(t)
	t.Chdir(root)
	writeTestFile(t, root, ".autopus/workspace.yaml", "repositories: [web, services/api, clean, linked, web]\n")
	cmd := newVerifyPlanCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"--json"})
	require.NoError(t, cmd.Execute())
	var plan verifyPlanOutput
	require.NoError(t, json.Unmarshal(buf.Bytes(), &plan))
	require.ElementsMatch(t, []string{"services/api/app.go", "web/app.go", "web/new.go"}, plan.Changed)
	var builds []string
	for _, step := range plan.Steps {
		if step.Scope == "build" {
			builds = append(builds, step.Dir)
		}
	}
	require.ElementsMatch(t, []string{filepath.Join(root, "web"), filepath.Join(root, "services/api")}, builds)
	cmd = newVerifyPlanCmd()
	buf.Reset()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{})
	require.NoError(t, cmd.Execute())
	require.Contains(t, buf.String(), "services/api/app.go")
	require.Contains(t, buf.String(), "web/new.go")
	got := runStop(t, root, "workspace")
	require.Equal(t, "block", got.Decision)
	require.Contains(t, got.Reason, "services/api")
	require.Contains(t, got.Reason, "web")
	require.Contains(t, got.Reason, "badValue")
	cmd = newVerifyStopCmd()
	buf.Reset()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"--last"})
	require.NoError(t, cmd.Execute())
	for _, rel := range []string{"web", "services/api"} {
		require.Contains(t, buf.String(), rel)
	}
	require.Contains(t, buf.String(), "badValue")
	for _, rel := range []string{"linked", "other"} {
		require.NotContains(t, buf.String(), filepath.Join(root, rel))
	}
}

func TestVerifyWorkspaceRequiresExplicitSafeTargets(t *testing.T) {
	root := newVerifyWorkspace(t)
	require.NoError(t, os.Symlink(filepath.Join(root, "web"), filepath.Join(root, "alias")))
	require.Empty(t, runStop(t, root, "before").Decision)
	require.NoError(t, os.Symlink(filepath.Join(root, "services"), filepath.Join(root, "parent")))
	for _, rel := range []string{"alias", "parent/api"} {
		writeTestFile(t, root, ".autopus/workspace.yaml", "repositories: [web, "+rel+"]\n")
		bad := runStop(t, root, "unsafe")
		require.Contains(t, bad.SystemMessage, "workspace.yaml")
		require.NotContains(t, bad.Reason, "badValue")
	}
	writeTestFile(t, root, ".autopus/workspace.yaml", "repositories: [web]\n")
	require.Contains(t, runStop(t, root, "safe").Reason, "badValue")
}

func TestVerifyWorkspaceDeletionOnly(t *testing.T) {
	for _, tc := range []struct{ file, implementation, caller, failure string }{
		{"app.go", "package app", "package app\nvar n = Answer", "undefined: Answer"},
		{"gone/app.go", "package gone", "package app\nimport \"example.org/app/gone\"\nvar n = gone.Answer", "example.org/app/gone"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "api")
			require.NoError(t, os.MkdirAll(filepath.Join(root, ".autopus"), 0755))
			writeTestFile(t, root, ".autopus/workspace.yaml", "repositories: [api]\n")
			runGitCommand(t, root, "init", "-q", dir)
			writeTestFile(t, dir, "go.mod", "module example.org/app\n\ngo 1.22\n")
			require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, tc.file)), 0755))
			writeTestFile(t, dir, tc.file, tc.implementation+"\nconst Answer = 42\n")
			writeTestFile(t, dir, "caller.go", tc.caller+"\n")
			runGitCommand(t, dir, "add", ".")
			runGitCommand(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "base")
			runGitCommand(t, dir, "rm", tc.file)
			for _, target := range []string{dir, root} {
				cmd := newVerifyPlanCmd()
				cmd.SetContext(t.Context())
				plan, err := planForDirectory(cmd, target, time.Minute)
				require.NoError(t, err)
				require.NotEmpty(t, plan.Steps)
				require.Contains(t, plan.Changed[0], tc.file)
				require.Equal(t, []string{"go", "build", "./..."}, plan.Steps[0].Argv)
				var tested []string
				for _, step := range plan.Steps {
					if step.Scope == "whole" {
						tested = append(tested, step.Argv...)
					}
				}
				if tc.file == "app.go" {
					require.Contains(t, tested, ".")
				} else {
					require.Empty(t, tested)
				}
			}
			got := runStop(t, root, "deletion")
			require.Equal(t, "block", got.Decision)
			require.Contains(t, got.Reason, tc.failure)
		})
	}
}

func TestVerifyWorkspaceScopesReviewByRepository(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".autopus"), 0755))
	writeTestFile(t, root, ".autopus/workspace.yaml", "repositories: [first, second]\n")
	for _, rel := range []string{"first", "second"} {
		dir := filepath.Join(root, rel)
		runGitCommand(t, root, "init", "-q", dir)
		writeTestFile(t, dir, "app.sh", "echo initial\n")
		runGitCommand(t, dir, "add", ".")
		runGitCommand(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "base")
		writeTestFile(t, dir, "app.sh", "echo changed\n")
	}
	optInFollowup(t, "on")
	got := runStop(t, root, "shared-session")
	require.Equal(t, "block", got.Decision)
	require.Contains(t, got.Reason, "[first]")
	require.Contains(t, got.Reason, "[second]")
	require.Empty(t, runStop(t, root, "shared-session").Decision)
}
