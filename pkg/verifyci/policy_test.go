package verifyci

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLocalPolicyRequiresExplicitOriginAndUniqueChecks(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	git("init", "-q")
	git("remote", "add", "origin", "git@github.com:org/repo.git")
	policy := WorkflowTrust{Repository: "org/repo", Workflow: ".github/workflows/go.yml", Branch: "main", Checks: []string{"whole-go"}, WorkflowSHA256: strings.Repeat("a", 64)}
	encoded, err := json.Marshal(policy)
	require.NoError(t, err)
	// A global config must not opt a repository into trusting remote checks.
	t.Setenv("GIT_CONFIG_GLOBAL", t.TempDir()+"/global")
	git("config", "--global", "autopus.stopCI", string(encoded))
	_, on, err := LocalPolicy(t.Context(), dir)
	require.NoError(t, err)
	require.False(t, on)
	git("config", "--local", "autopus.stopCI", string(encoded))
	actual, on, err := LocalPolicy(t.Context(), dir)
	require.NoError(t, err)
	require.True(t, on)
	require.Equal(t, policy, actual)
	git("remote", "set-url", "origin", "git@github.com:other/repo.git")
	_, _, err = LocalPolicy(t.Context(), dir)
	require.ErrorContains(t, err, "origin")
	git("remote", "set-url", "origin", "git@github.com:org/repo.git")
	policy.Checks = append(policy.Checks, "whole-go")
	encoded, err = json.Marshal(policy)
	require.NoError(t, err)
	git("config", "--local", "autopus.stopCI", string(encoded))
	_, _, err = LocalPolicy(t.Context(), dir)
	require.ErrorContains(t, err, "check")
}

func TestWorkflowTrustRejectsPinDriftBeforeArtifactLookup(t *testing.T) {
	p, api := githubFixture()
	p.WorkflowSHA256 = strings.Repeat("f", 64)
	api["repos/acme/project/contents/.github/workflows/ci.yaml?ref="+githubHead] = `{"type":"file","encoding":"base64","content":"d29ya2Zsb3c="}`
	_, err := verify(t.Context(), api, p, githubTree, "env", []string{"example.org/app"})
	require.ErrorContains(t, err, "SHA-256")
	p.WorkflowSHA256 = "da7f739f627198465eeab537a6f7a435dc4a0c332f9e4a8462293eb3f4ab7ee0"
	_, err = verify(t.Context(), api, p, githubTree, "env", []string{"example.org/app"})
	require.ErrorContains(t, err, "artifact")
}

func TestGoEnvironmentRejectsLocalModuleReplacements(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "off")
	edit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("go", append([]string{"mod"}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	edit("init", "example.org/app")
	edit("edit", "-replace=example.org/dep=example.org/fixed@v1.2.3")
	digest, err := GoEnvironment(t.Context(), dir)
	require.NoError(t, err)
	require.NotEmpty(t, digest)
	for _, path := range []string{"../dep", t.TempDir()} {
		edit("edit", "-replace=example.org/dep="+path)
		_, err := GoEnvironment(t.Context(), dir)
		require.ErrorContains(t, err, "local replace")
	}
}
