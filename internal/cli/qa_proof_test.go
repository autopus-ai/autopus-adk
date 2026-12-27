package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/qa/capture"
	"github.com/insajin/autopus-adk/pkg/verifygate"
	"github.com/stretchr/testify/require"
)

func TestRiskEscalatesSmallEdit(t *testing.T) {
	for _, p := range []string{"api/permissions.ts", "lib/deleteAccount.go", "server/auth/login.py", "billing/refund.go", "web/role_guard.rs"} {
		b := verifygate.Behavior{Lines: 1, Paths: []string{p}}
		require.Equal(t, followupFull, followupTierFor(b), p)
		require.True(t, (sessionRound{tier: followupLight, lines: 3}).escalates(b), p)
	}
	require.Equal(t, followupLight, followupTierFor(verifygate.Behavior{Lines: 1, Paths: []string{"ui/author.go"}}))
}

func TestStopRequiresCurrentRunnableQA(t *testing.T) {
	optInFollowup(t, "on")
	d := newStopRepo(t, "")
	require.NoError(t, os.WriteFile(filepath.Join(d, "auth.go"), []byte("package stopgate\nfunc Allow() bool{return true}\n"), 0600))
	require.Contains(t, runStop(t, d, "proof").Reason, "full verification")
	require.Contains(t, runStop(t, d, "proof").Reason, "auto qa proof")
}

func runProofCommand(t *testing.T, args ...string) error {
	t.Helper()
	cmd := newQACmd()
	cmd.SetArgs(args)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	return cmd.Execute()
}

func TestQAProofRequiresCompleteCurrentEvidence(t *testing.T) {
	d := qaExecProject(t, strings.SplitN(qaExecCases, "  - id: greets-wrongly", 2)[0])
	require.NoError(t, os.MkdirAll(filepath.Join(d, ".autopus/specs/INTENT-hello"), 0700))
	writeTestFile(t, d, ".autopus/specs/INTENT-hello/acceptance.md", "### AC-1: Greeting\nGiven a CLI\nWhen invoked\nThen prints hello\n")
	verify := func() error { return runProofCommand(t, "proof", "INTENT-hello", "--project-dir", d) }
	_, err := runQAExecCLI(t, d, "--all")
	require.NoError(t, err)
	require.NoError(t, runProofCommand(t, "hunt", "verify", "--dir", d))
	require.ErrorContains(t, verify(), "exploration")
	require.NoError(t, runProofCommand(t, "hunt", "verify", "--dir", d, "--explored", "ran hello with normal and empty inputs"))
	require.NoError(t, verify())
	var r qaExecReport
	require.NoError(t, readQAState(d, qaRunFile, qaRunSchema, &r))
	r.Cases = nil
	require.NoError(t, saveQAState(d, qaRunFile, r))
	require.ErrorContains(t, verify(), "missing exec evidence")
	writeTestFile(t, d, "main.go", qaExecProduct+"\n")
	require.ErrorContains(t, verify(), "stale exec")
}

func TestQAProofRiskCannotBeWaived(t *testing.T) {
	d := newStopRepo(t, largeStopChange())
	internal := func() error {
		return runProofCommand(t, "proof", "--project-dir", d, "--internal", "only arithmetic helpers")
	}
	require.NoError(t, internal())
	writeTestFile(t, d, "auth.go", "package stopgate\nfunc Login(){}\n")
	require.ErrorContains(t, internal(), "risky")
}

func TestQAProofRequiresCapturedScreens(t *testing.T) {
	index := capture.Index{Steps: []capture.Step{{ScreenRef: "checkout", Status: "passed", StepID: "autopus-generated-cart.spec.ts-cart-checkout"}, {ScreenRef: "receipt", Status: "skipped", StepID: "autopus-generated-cart.spec.ts-cart-receipt"}, {ScreenRef: "receipt", Status: "passed", StepID: "autopus-generated-other.spec.ts-other-receipt"}}}
	require.ErrorContains(t, checkProofScreens(index, "cart", []string{"checkout", "receipt"}), "receipt")
	index.Steps[1].Status = "passed"
	require.NoError(t, checkProofScreens(index, "cart", []string{"checkout", "receipt"}))
	require.ErrorContains(t, checkProofScreens(index, "cart", []string{"refund"}), "refund")
}

func TestQAProofScreenIDsAreLocalToSpec(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "e2e/autopus-generated"), 0700))
	ref := "autopus-generated/welcome.spec.ts"
	writeTestFile(t, root, "e2e/"+ref, "abc")
	index := capture.Index{Replay: &capture.Replay{SpecRefs: []string{ref}, Digest: "sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
		Steps: []capture.Step{{ScreenRef: "home", Status: "passed", StepID: "autopus-generated-welcome.spec.ts-welcome-explore-home-0-0-796901c7"}}}
	require.NoError(t, checkProofReplay(root, index, "welcome"))
	require.ErrorContains(t, checkProofReplay(root, index, "admin"), "admin")
	writeTestFile(t, root, "e2e/"+ref, "updated")
	require.ErrorContains(t, checkProofReplay(root, index, "welcome"), "digest")
}

func TestQAProofRequiredBeforeReviewPass(t *testing.T) {
	optInFollowup(t, "on")
	dir := newStopRepo(t, largeStopChange())
	session := "proof-review"
	require.Contains(t, runStop(t, dir, session).Reason, "full verification")
	root := reviewGitT(t, dir, "rev-parse", "--show-toplevel")
	check := func(kind string) {
		r, ok := readLastRun(root)
		require.True(t, ok)
		require.Equal(t, kind, r.Kind)
	}
	check(lastUnverified)
	require.Contains(t, runStop(t, dir, session).Reason, "auto qa proof")
	check(lastUnverified)
	require.NoError(t, runProofCommand(t, "proof", "--project-dir", dir, "--internal", "arithmetic helpers only"))
	require.Empty(t, runStop(t, dir, session).Decision)
	check(lastPass)
	require.NoError(t, os.Remove(filepath.Join(dir, qaStateDir, proofFile)))
	require.Contains(t, runStop(t, dir, session).Reason, "auto qa proof")
	check(lastUnverified)
}
