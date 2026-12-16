package cli

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func canaryFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	data := []byte(`mode: full
project_name: qa
platforms: [omp]
omp_context_policy:
  profile: live
  profiles:
    live:
      history_mode: active
      memory_mode: off
      history_target_tokens: 1000
      fallback: canonical_full
      capability_policy: probe_required
      runtime_root_policy: isolated_task_owned
      mutation_scope: session_overlay
`)
	require.NoError(t, os.WriteFile(filepath.Join(root, "autopus.yaml"), data, 0600))
	return root
}

func runInstalledCanary(t *testing.T, root string) error {
	t.Helper()
	cmd := NewRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"doctor", "omp-canary", "--dir", root})
	err := cmd.ExecuteContext(t.Context())
	if err == nil {
		require.Contains(t, out.String(), "receipt.json")
	}
	return err
}

func TestDoctorOMPCanaryRefusesMissingOrUnsafeRuntime(t *testing.T) {
	root := canaryFixture(t)
	t.Setenv("PATH", t.TempDir())
	require.ErrorContains(t, runInstalledCanary(t, root), "OMP executable")
	require.Equal(t, "missing", readOMPContextDoctorReceipt(root, time.Now()).Status)
	outside := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, ".autopus")))
	require.ErrorContains(t, runInstalledCanary(t, root), "unsafe")
	require.Equal(t, "invalid", readOMPContextDoctorReceipt(root, time.Now()).Status)
}

func TestDoctorOMPCanaryLive(t *testing.T) {
	if os.Getenv("AUTOPUS_OMP_LIVE") != "1" {
		t.Skip("opt-in local OMP RPC")
	}
	root := canaryFixture(t)
	require.NoError(t, runInstalledCanary(t, root))
	state := readOMPContextDoctorReceipt(root, time.Now())
	require.Equal(t, "valid", state.Status)
	require.Equal(t, "installed-canary", state.Receipt.Capabilities.ProbeSource)
	require.Positive(t, state.Receipt.Lifecycle.PreCompactionACKs)
	require.Equal(t, "supported", probeOMPContextDoctor(t.Context(), root).Status)
}

func TestDoctorOMPCanaryEvidenceIntegrity(t *testing.T) {
	root := t.TempDir()
	r := newValidOMPContextDoctorReceiptFixture(time.Now().UTC())
	r.TaskID = installedCanaryTask
	r.CanaryDigest = installedCanaryDigest(r)
	writeOMPContextDoctorReceiptFixture(t, root, r)
	require.Equal(t, "valid", readOMPContextDoctorReceipt(root, time.Now()).Status)
	r.Lifecycle.ProviderTurns++
	writeOMPContextDoctorReceiptFixture(t, root, r)
	require.Equal(t, "invalid", readOMPContextDoctorReceipt(root, time.Now()).Status)
}
func TestDoctorOMPCanaryRejectsUnauthorizedAndReplayedTurns(t *testing.T) {
	for _, tc := range []struct {
		auth, body string
		want       int
	}{
		{"", "expected", 200}, {"Bearer sample", "expected", 403}, {"", "other", 400},
	} {
		provider := &canaryProvider{prompt: "expected", answer: "ok"}
		for attempt := 0; attempt < 2; attempt++ {
			req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"local-probe","messages":[{"role":"user","content":"`+tc.body+`"}]}`))
			req.Header.Set("Authorization", tc.auth)
			w := httptest.NewRecorder()
			provider.ServeHTTP(w, req)
			if attempt == 0 {
				require.Equal(t, tc.want, w.Code)
			} else {
				require.GreaterOrEqual(t, w.Code, 400)
			}
		}
	}
}
