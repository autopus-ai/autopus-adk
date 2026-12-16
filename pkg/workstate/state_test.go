package workstate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/stretchr/testify/require"
)

func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", dir).Run())
	require.NoError(t, os.WriteFile(filepath.Join(dir, "input"), []byte("initial"), 0600))
	return dir
}

func TestCheckpointPreservesConstraintsAndDetectsChangedFiles(t *testing.T) {
	ctx, root := t.Context(), repo(t)
	first, err := Checkpoint(ctx, root, "job", Notes{Request: "build", Pending: []string{"confirm deploy"}})
	require.NoError(t, err)
	require.NotEmpty(t, first.Tree)
	second, err := Checkpoint(ctx, root, "job", Notes{Request: "also test", Next: []string{"verify"}})
	require.NoError(t, err)
	require.Equal(t, []string{"build", "also test"}, second.Requests)
	require.Equal(t, []string{"confirm deploy"}, second.Pending)
	_, err = Resume(ctx, root, "job")
	require.ErrorContains(t, err, "pending")
	require.NoError(t, os.WriteFile(filepath.Join(root, "input"), []byte("user edits"), 0600))
	item, err := Resume(ctx, root, "job")
	require.ErrorContains(t, err, "changed")
	require.True(t, item.Stale)
	got, err := os.ReadFile(filepath.Join(root, "input"))
	require.NoError(t, err)
	require.Equal(t, "user edits", string(got))
}

func TestClaimsBlockIntersectingPathsAndOrderDependencies(t *testing.T) {
	ctx, root := t.Context(), repo(t)
	claim := func(id, path string, after ...string) error {
		_, err := Claim(ctx, root, id, "author", []string{path}, after, "read")
		return err
	}
	require.NoError(t, claim("api", "src/api"))
	require.ErrorContains(t, claim("conflict", "src/api/main.go"), "api")
	require.NoError(t, claim("apis", "src/apis"))
	require.NoError(t, claim("client", "src/client", "api"))
	require.Error(t, claim("unsafe", "../escape"))
	items, err := Inspect(ctx, root)
	require.NoError(t, err)
	layers, err := Graph(items, nil)
	require.NoError(t, err)
	require.Equal(t, [][]string{{"api", "apis"}, {"client"}}, layers)
	_, err = Release(ctx, root, "api", "wrong", true)
	require.Error(t, err)
	_, err = Release(ctx, root, "api", "author", true)
	require.NoError(t, err)
	require.NoError(t, claim("free", "src/api/main.go"))
}

func TestStateRefusesLinksAndHumanFiles(t *testing.T) {
	ctx, root := t.Context(), repo(t)
	outside := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, ".autopus")))
	_, err := Checkpoint(ctx, root, "job", Notes{Request: "text"})
	require.Error(t, err)
	root = repo(t)
	target := filepath.Join(root, statePath)
	require.NoError(t, os.MkdirAll(filepath.Dir(target), 0700))
	human := filepath.Join(outside, "human")
	require.NoError(t, os.WriteFile(human, []byte("human"), 0600))
	require.NoError(t, os.Symlink(human, target))
	_, err = Checkpoint(ctx, root, "job", Notes{Request: "text"})
	require.Error(t, err)
	require.NoError(t, os.Remove(target))
	require.NoError(t, os.WriteFile(target, []byte("human"), 0600))
	_, err = Checkpoint(ctx, root, "job", Notes{Request: "text"})
	require.Error(t, err)
	for _, path := range []string{human, target} {
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, "human", string(data))
	}
}

type fixtureRunner func(context.Context, agentexec.Request) (agentexec.Response, error)

func (f fixtureRunner) Run(c context.Context, r agentexec.Request) (agentexec.Response, error) {
	return f(c, r)
}

func TestRunReadOnlyFallbackAndDrift(t *testing.T) {
	ctx, root := t.Context(), repo(t)
	_, err := Checkpoint(ctx, root, "job", Notes{Request: "inspect"})
	require.NoError(t, err)
	var calls []string
	runner := fixtureRunner(func(_ context.Context, r agentexec.Request) (agentexec.Response, error) {
		calls = append(calls, string(r.Target))
		require.Equal(t, agentexec.ModeGenerate, r.Mode)
		if r.Target == "claude" {
			return agentexec.Response{Stderr: "rate limit exceeded"}, errors.New("exit")
		}
		return agentexec.Response{Stdout: "answer"}, nil
	})
	opts := RunOptions{Agents: []string{"claude", "codex"}, Timeout: time.Second, Runner: runner}
	item, err := Run(ctx, root, "job", opts)
	require.NoError(t, err)
	require.Equal(t, []string{"claude", "codex"}, calls)
	require.Equal(t, "answer", item.Result)
	require.Equal(t, "rate_limit", item.Attempts[0].Reason)
	_, err = Checkpoint(ctx, root, "next", Notes{Request: "inspect"})
	require.NoError(t, err)
	opts.Runner = fixtureRunner(func(_ context.Context, r agentexec.Request) (agentexec.Response, error) {
		require.NoError(t, os.WriteFile(filepath.Join(root, "input"), []byte("unexpected"), 0600))
		return agentexec.Response{Stderr: "rate limit exceeded"}, errors.New("exit")
	})
	item, err = Run(ctx, root, "next", opts)
	require.ErrorContains(t, err, "changed")
	require.Len(t, item.Attempts, 1)
}

func TestInterruptedRunRestoresLatestSnapshotWithoutDispatch(t *testing.T) {
	ctx, root := t.Context(), repo(t)
	_, err := Checkpoint(ctx, root, "job", Notes{Request: "inspect", Next: []string{"pending analysis"}})
	require.NoError(t, err)
	item, lock, err := begin(ctx, root, "job", RunOptions{})
	require.NoError(t, err)
	active, err := Get(ctx, root, "job")
	require.NoError(t, err)
	require.Equal(t, "running", active.Status)
	require.NoError(t, lock.Unlock())
	resumed, err := Resume(ctx, root, "job")
	require.NoError(t, err)
	require.Equal(t, "interrupted", resumed.Status)
	require.Equal(t, item.Revision, resumed.Revision)
	require.Equal(t, []string{"pending analysis"}, resumed.Next)
}

func TestWorkstateDoesNotFallbackOnTaskFailure(t *testing.T) {
	ctx, root := t.Context(), repo(t)
	_, err := Checkpoint(ctx, root, "job", Notes{Request: "inspect"})
	require.NoError(t, err)
	opts := RunOptions{Agents: []string{"claude", "codex"}, Timeout: time.Second, Runner: fixtureRunner(func(_ context.Context, r agentexec.Request) (agentexec.Response, error) {
		require.Equal(t, agentexec.TargetClaude, r.Target)
		return agentexec.Response{Stderr: "tests failed: rate limit fixture"}, errors.New("exit")
	})}
	item, err := Run(ctx, root, "job", opts)
	require.ErrorContains(t, err, "task_failed")
	require.Len(t, item.Attempts, 1)
	require.Equal(t, "failed", item.Status)
}

func TestWorkstateReleaseDoesNotBlockIndependentClaims(t *testing.T) {
	ctx, root := t.Context(), repo(t)
	for _, id := range []string{"a", "b"} {
		var deps []string
		if id == "b" {
			deps = []string{"a"}
		}
		_, err := Claim(ctx, root, id, "dev", []string{id}, deps, "")
		require.NoError(t, err)
	}
	_, err := Release(ctx, root, "a", "dev", false)
	require.NoError(t, err)
	_, err = Claim(ctx, root, "a", "dev", []string{"a"}, []string{"b"}, "")
	require.Error(t, err)
	_, err = Claim(ctx, root, "c", "dev", []string{"c"}, nil, "")
	require.NoError(t, err)
}
