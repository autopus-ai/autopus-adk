package live

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/stretchr/testify/require"
)

type nextStep func(agentexec.Request) string

func (f nextStep) Run(_ context.Context, req agentexec.Request) (agentexec.Response, error) {
	return agentexec.Response{Stdout: f(req)}, nil
}

func TestBrowserDecision(t *testing.T) {
	for _, bad := range []string{`{"click":{"role":"button"},"expect_text":"ok"}`, `{"expect_text":""}`, `{"fill":{"label":"foo","value_env":"TOKEN"}}`, `{"ac":"AC-2","expect_text":"ok"}`, `{"done":true}`} {
		_, err := decision(bad, "AC-1")
		require.Error(t, err, bad)
	}
	step, err := decision(`{"expect_text":"Saved"}`, "AC-1")
	require.NoError(t, err)
	require.Equal(t, "AC-1", step.Ac)
	require.Equal(t, "Saved", step.ExpectText)
}

func TestLiveReplay(t *testing.T) {
	if err := exec.Command("node", "-e", "require('@playwright/test').chromium.launch().then(b=>b.close())").Run(); err != nil {
		t.Skip("local Playwright Chromium unavailable")
	}
	dir := t.TempDir()
	require.NoError(t, checklist.CreateFile(dir, ".autopus/specs/INTENT-test/acceptance.md", []byte("### AC-1: Save\nGiven the form\nWhen Save is clicked\nThen Saved appears\n")))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<!doctype html><button onclick="this.textContent='Saved'">Save</button>`))
	}))
	defer server.Close()
	opts := Options{ProjectDir: dir, SpecID: "INTENT-test", URL: server.URL, CheckOnly: true, Agent: agentexec.TargetClaude}
	for _, expected := range []string{"Missing", "Saved"} {
		calls := 0
		opts.Runner = nextStep(func(req agentexec.Request) string {
			require.Equal(t, agentexec.ModeGenerate, req.Mode)
			_, err := os.Stat(filepath.Join(req.WorkDir, "step-"+string(rune('0'+calls))+".png"))
			require.NoError(t, err)
			calls++
			if calls == 1 {
				require.Contains(t, req.Prompt, "button Save")
				return `{"click":{"role":"button","name":"Save"}}`
			}
			require.Contains(t, req.Prompt, "button Saved")
			return `{"expect_text":"` + expected + `"}`
		})
		report, err := Run(context.Background(), opts)
		require.Equal(t, 2, calls, "%v", err)
		require.Len(t, report.Cases, 1)
		require.Equal(t, 1, report.Total)
		if expected == "Missing" {
			require.Error(t, err)
			require.Equal(t, "failed", report.Cases[0].Status)
			require.Contains(t, report.Cases[0].Reason, "Missing")
		} else {
			require.NoError(t, err)
			require.Equal(t, 1, report.Passed)
			require.Equal(t, "passed", report.Cases[0].Status)
			opts.Replay = report.RunID
			opts.Runner = nextStep(func(agentexec.Request) string { t.Fatal("replay invoked AI"); return "" })
			again, err := Run(context.Background(), opts)
			require.NoError(t, err)
			require.Equal(t, 1, again.Passed)
			// Keep the baseline run id while weakening an assertion and changing the criteria set.
			name := filepath.Join(dir, report.Cases[0].File)
			original, err := os.ReadFile(name)
			require.NoError(t, err)
			changed := strings.Replace(string(original), "expect_text: Saved", "expect_role: {role: button}", 1)
			require.NotEqual(t, string(original), changed)
			require.NoError(t, os.WriteFile(name, []byte(changed), 0600))
			_, err = Run(t.Context(), opts)
			require.ErrorContains(t, err, "scenario changed")
			require.NoError(t, os.WriteFile(name, original, 0600))
			acceptancePath := filepath.Join(dir, ".autopus/specs/INTENT-test/acceptance.md")
			require.NoError(t, os.WriteFile(acceptancePath, []byte("### AC-1: Save\nGiven the form\nWhen Save is clicked\nThen Saved appears\n\n### AC-2: Another\nGiven form\nWhen click\nThen saved\n"), 0600))
			_, err = Run(t.Context(), opts)
			require.ErrorContains(t, err, "criteria changed")
		}
	}
}

func TestLoopbackBoundary(t *testing.T) {
	for _, raw := range []string{"https://production.example", "http://127.0.0.1@evil.test", "http://localhost:9999//evil", "http://localhost?token=value", "http://localhost\\@example.com"} {
		_, _, err := Target(raw)
		require.Error(t, err)
	}
	origin, path, err := Target("http://127.0.0.1:8000/search")
	require.NoError(t, err)
	require.Equal(t, "http://127.0.0.1:8000", origin)
	require.Equal(t, "/search", path)
}
