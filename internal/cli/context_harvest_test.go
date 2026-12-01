package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/projctx"
)

// incidentTranscript is a Claude Code transcript in which the agent writes
// a project memory about a/ and the Stop hook blocks on a slow package.
func incidentTranscript(t *testing.T, path, memDir string) {
	t.Helper()
	mem := "---\nname: a-needs-setup\ndescription: Tests in a/ must run after the setup target.\nmetadata:\n  type: project\n---\n\nTests in a/ must run after the setup target.\n"
	lines := []map[string]any{
		{"type": "user", "timestamp": "2026-12-01T09:00:00Z", "message": map[string]any{"role": "user", "content": "go"}},
		{"type": "assistant", "timestamp": "2026-12-01T09:00:05Z", "message": map[string]any{"content": []any{map[string]any{
			"type": "tool_use", "id": "w1", "name": "Write", "input": map[string]any{"file_path": filepath.Join(memDir, "a-needs-setup.md"), "content": mem}}}}},
		{"type": "attachment", "timestamp": "2026-12-01T09:01:00Z", "attachment": map[string]any{"type": "hook_blocking_error", "hookEvent": "Stop",
			"toolUseID": "s1", "blockingError": map[string]any{"command": "auto verify stop",
				"blockingError": "Verification failed: `go test -json ./a` (did not finish within the 7m it had of the 8m budget).\n"}}},
	}
	var b strings.Builder
	for _, l := range lines {
		data, _ := json.Marshal(l)
		b.Write(append(data, '\n'))
	}
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(b.String()), 0o600))
}

// AC-1, AC-3 through the Stop hook's path: `auto harness observe` reads the
// session and its memory write and Stop block become pending proposals.
func TestAutoContextCmd_StopHookHarvests(t *testing.T) {
	contextRepo(t, false)
	t.Setenv(harnessFeedbackEnv, "")
	tr := filepath.Join(t.TempDir(), "s.jsonl")
	incidentTranscript(t, tr, filepath.Join(t.TempDir(), "projects", "-w", "memory"))
	_, err := runAuto(t, "harness", "observe", "--session-id", "s1", "--transcript", tr, "--no-propose")
	require.NoError(t, err)
	out, err := runAuto(t, "context", "list")
	require.NoError(t, err)
	assert.Contains(t, out, "- memory-a-needs-setup [repo, memory]")
	assert.Contains(t, out, "- stop-block-slow-go-test-json-a [repo, stop-block]")
	assert.Contains(t, out, "오를 수 있는 칸: 강제한다 (enforce)")
	assert.Contains(t, out, "칸이 올라가 은퇴한 사실: 0 (없앤다 0, 강제한다 0)")
	assert.Contains(t, out, "승인된 사실 (.autopus/context): 0개", "nothing is admitted without a person")
}

// `auto context harvest` finds this repository's transcripts by itself.
func TestAutoContextCmd_HarvestFindsTranscripts(t *testing.T) {
	contextRepo(t, false)
	store, err := projctx.Open(t.Context(), ".")
	require.NoError(t, err)
	cfg := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	enc := regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(store.Root, "-")
	incidentTranscript(t, filepath.Join(cfg, "projects", enc, "s.jsonl"), filepath.Join(cfg, "projects", enc, "memory"))
	out, err := runAuto(t, "context", "harvest")
	require.NoError(t, err)
	assert.Contains(t, out, "세션 기록 1개를 읽었습니다")
	assert.Contains(t, out, "사실 제안 2개 (승인 대기)")
}

// AC-4 offline: without gh the CI harvest says so and exits 0.
func TestAutoContextCmd_HarvestCIOffline(t *testing.T) {
	contextRepo(t, false)
	old := contextGH
	contextGH = func(context.Context, ...string) ([]byte, error) { return nil, errors.New("offline") }
	t.Cleanup(func() { contextGH = old })
	out, err := runAuto(t, "context", "harvest", "--ci")
	require.NoError(t, err)
	assert.Contains(t, out, "gh로 CI 실행 목록을 읽지 못해")
	assert.Contains(t, out, "사실 제안 0개")
}

// AC-8 through the commands: dropping -race from CI retires nothing; the
// pre-push hook running it does, through check --retire, and status counts it.
func TestAutoContextCmd_RetireCounts(t *testing.T) {
	dir := contextRepo(t, true)
	_, err := runAuto(t, "context", "scan")
	require.NoError(t, err)
	_, err = runAuto(t, "context", "approve", "ci-go-test-race")
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".githooks"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".githooks/pre-push"), []byte("#!/bin/sh\ngo test -race ./...\n"), 0o755))
	out, err := runAuto(t, "context", "check", "--retire")
	require.NoError(t, err)
	assert.Contains(t, out, "ci-go-test-race [repo] 함정이 사라져 은퇴함")
	out, err = runAuto(t, "context", "status")
	require.NoError(t, err)
	assert.Contains(t, out, "칸이 올라가 은퇴한 사실: 1 (없앤다 0, 강제한다 1)")
}
