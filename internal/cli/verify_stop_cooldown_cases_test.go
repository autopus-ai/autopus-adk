package cli

// Cooldown cases the review of PR #396 found: young post releases,
// spaced exact pins, cooldowns longer than a month, withdrawn pins.

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// V1 (B5): a young backport while the latest is settled names the settled latest.
func TestVerify2_BackportMessageNamesSettledLatest(t *testing.T) {
	rvSet(t, map[string]string{
		"/-/package/react/dist-tags": `{"latest":"19.3.1"}`,
		"/react": fmt.Sprintf(`{"time":{"18.3.1":%q,"18.3.2":%q,"19.3.1":%q},"versions":{"18.3.1":{},"18.3.2":{},"19.3.1":{}}}`,
			rvAgo(400*rvDay), rvAgo(2*rvDay), rvAgo(30*rvDay)),
	})
	useFixtureRegistry(t, 0)
	got := runStopReply(t, newManifestRepo(t, nil, reactManifest("18.3.2")), freshSession(t), "done")
	t.Logf("decision=%q reason=%q", got.Decision, got.Reason)
	require.Equal(t, "block", got.Decision)
	require.Contains(t, got.Reason, "npm:react 18.3.2 was released within the 7-day cooldown; use 19.3.1 (settled)")
}

// V2 (B1 remainder): a young PyPI post release pinned exactly.
func TestVerify2_YoungPostReleasePin(t *testing.T) {
	rvSet(t, map[string]string{
		"/pypi/postpkg/json": fmt.Sprintf(`{"info":{"version":"1.0.0.post1"},"releases":{"0.9.0":[{"upload_time_iso_8601":%q}],"1.0.0":[{"upload_time_iso_8601":%q}],"1.0.0.post1":[{"upload_time_iso_8601":%q}]}}`,
			rvAgo(90*rvDay), rvAgo(30*rvDay), rvAgo(2*time.Hour)),
	})
	useFixtureRegistry(t, 0)
	got := runStopReply(t, newManifestRepo(t, nil, map[string]string{"requirements.txt": "postpkg==1.0.0.post1\n"}), freshSession(t), "done")
	t.Logf("postpkg==1.0.0.post1 (2h old): decision=%q reason=%q system=%q", got.Decision, got.Reason, got.SystemMessage)
	require.NotEqual(t, "block", got.Decision, "no time for it: nothing is claimed")
	require.Contains(t, got.SystemMessage, "release date of 1.0.0.post1 unknown")
}

// V3 (regression): an exact pin written with spaces (`numpy == 2.0.0`).
func TestVerify2_SpacedExactPin(t *testing.T) {
	rvSet(t, map[string]string{
		"/pypi/numpy/json": fmt.Sprintf(`{"info":{"version":"2.0.0"},"releases":{"1.26.4":[{"upload_time_iso_8601":%q}],"2.0.0":[{"upload_time_iso_8601":%q}]}}`,
			rvAgo(120*rvDay), rvAgo(2*rvDay)),
	})
	useFixtureRegistry(t, 0)
	plain := runStopReply(t, newManifestRepo(t, nil, map[string]string{"requirements.txt": "numpy==2.0.0\n"}), freshSession(t), "done")
	spaced := runStopReply(t, newManifestRepo(t, nil, map[string]string{"requirements.txt": "numpy == 2.0.0\n"}), freshSession(t)+"-sp", "done")
	t.Logf("numpy==2.0.0   -> decision=%q system=%q", plain.Decision, plain.SystemMessage)
	t.Logf("numpy == 2.0.0 -> decision=%q system=%q", spaced.Decision, spaced.SystemMessage)
	require.Equal(t, "block", plain.Decision)
	require.Equal(t, "block", spaced.Decision, "the same pin written with spaces")
}

// V4 (regression): a Go cooldown longer than 30 days.
func TestVerify2_GoCooldownLongerThanAMonth(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "45")
	rvSet(t, map[string]string{
		"/example.com/long/@latest":        fmt.Sprintf(`{"Version":"v1.5.0","Time":%q}`, rvAgo(2*rvDay)),
		"/example.com/long/@v/list":        "v1.3.0\nv1.4.0\nv1.5.0\n",
		"/example.com/long/@v/v1.5.0.info": fmt.Sprintf(`{"Time":%q}`, rvAgo(2*rvDay)),
		"/example.com/long/@v/v1.4.0.info": fmt.Sprintf(`{"Time":%q}`, rvAgo(35*rvDay)),
		"/example.com/long/@v/v1.3.0.info": fmt.Sprintf(`{"Time":%q}`, rvAgo(60*rvDay)),
	})
	useFixtureRegistry(t, 0)
	cmd := newDepsLatestCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"go:example.com/long"})
	require.NoError(t, cmd.Execute())
	t.Logf("AUTOPUS_DEPS_COOLDOWN_DAYS=45, v1.3.0 is 60 days old:\n%s", out.String())
	gomod := "module example.com/x\n\ngo 1.27\n\nrequire example.com/long v1.4.0\n"
	got := runStopReply(t, newManifestRepo(t, nil, map[string]string{"go.mod": gomod}), freshSession(t), "done")
	t.Logf("pin v1.4.0 (35 days, inside a 45-day cooldown): decision=%q reason=%q", got.Decision, got.Reason)
	require.Contains(t, out.String(), "settled  v1.3.0")
	require.Equal(t, "block", got.Decision)
	require.Contains(t, got.Reason, "use v1.3.0 (settled)")
}

// V5 (B2): pinning an unpublished npm release warns.
func TestVerify2_WithdrawnPinWarns(t *testing.T) {
	rvSet(t, map[string]string{
		"/-/package/lib2/dist-tags": `{"latest":"1.0.2"}`,
		"/lib2": fmt.Sprintf(`{"time":{"1.0.0":%q,"1.0.1":%q,"1.0.2":%q},"versions":{"1.0.0":{},"1.0.2":{}}}`,
			rvAgo(90*rvDay), rvAgo(9*rvDay), rvAgo(2*rvDay)),
	})
	useFixtureRegistry(t, 0)
	got := runStopReply(t, newManifestRepo(t, nil, map[string]string{"package.json": `{"dependencies":{"lib2":"1.0.1"}}` + "\n"}), freshSession(t), "done")
	t.Logf("pin of unpublished 1.0.1: decision=%q system=%q", got.Decision, got.SystemMessage)
	fix := runStopReply(t, newManifestRepo(t, nil, map[string]string{"package.json": `{"dependencies":{"lib2":"1.0.2"}}` + "\n"}), freshSession(t)+"-fix", "done")
	t.Logf("pin of the young fix 1.0.2: decision=%q reason=%q", fix.Decision, fix.Reason)
	require.NotEqual(t, "block", got.Decision)
	require.Contains(t, got.SystemMessage, "release 1.0.1 is withdrawn")
	require.Equal(t, "block", fix.Decision)
	require.Contains(t, fix.Reason, "use 1.0.0 (settled)")
}
