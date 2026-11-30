package cli

// Review reproductions for PR #396 (scratch clone only, never committed).

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func rvAgo(d time.Duration) string { return time.Now().UTC().Add(-d).Format(time.RFC3339) }

const rvDay = 24 * time.Hour

func rvSet(t *testing.T, kv map[string]string) {
	t.Helper()
	prev := map[string]*string{}
	for k, v := range kv {
		if old, ok := registryResponses[k]; ok {
			prev[k] = &old
		} else {
			prev[k] = nil
		}
		registryResponses[k] = v
	}
	t.Cleanup(func() { // put back what was there: the shared fixtures
		for k, old := range prev {
			if old == nil {
				delete(registryResponses, k)
			} else {
				registryResponses[k] = *old
			}
		}
	})
}

// C1: an upper bound that EXCLUDES the young release is blocked as if it
// pinned it (npm `<19.3.1`, PyPI `<2` the week numpy 2 came out).
func TestReview_UpperBoundExcludingTheYoungReleaseIsBlocked(t *testing.T) {
	useCooldownRegistry(t) // react 19.3.1 three days old, 19.3.0 a month old
	rvSet(t, map[string]string{
		"/pypi/numpy/json": fmt.Sprintf(`{"info":{"version":"2.0.0"},"releases":{"1.26.4":[{"upload_time_iso_8601":%q}],"2.0.0":[{"upload_time_iso_8601":%q}]}}`,
			rvAgo(120*rvDay), rvAgo(2*rvDay)),
	})
	npm := runStopReply(t, newManifestRepo(t, nil, reactManifest(">=19.0.0 <19.3.1")), freshSession(t), "done")
	t.Logf("npm >=19.0.0 <19.3.1 -> decision=%q reason=%q", npm.Decision, npm.Reason)
	py := runStopReply(t, newManifestRepo(t, nil, map[string]string{"requirements.txt": "numpy>=1.26,<2\n"}), freshSession(t)+"-py", "done")
	t.Logf("pypi numpy>=1.26,<2 -> decision=%q reason=%q", py.Decision, py.Reason)
	if npm.Decision == "block" || py.Decision == "block" {
		t.Errorf("a range that excludes the young release is blocked")
	}
}

// C2: the cooldown fingerprint carries file:line, so a formatting change
// that moves the same pin blocks again (AC-12).
func TestReview_LineShiftBlocksTheSamePinAgain(t *testing.T) {
	useCooldownRegistry(t)
	session := freshSession(t)
	dir := newManifestRepo(t, nil, reactManifest("19.3.1"))
	first := runStopReply(t, dir, session, "done")
	require.Equal(t, "block", first.Decision)
	pretty := "{\n  \"name\": \"x\",\n  \"dependencies\": {\n    \"react\": \"19.3.1\"\n  }\n}\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte(pretty), 0o644))
	second := runStopReply(t, dir, session, "done")
	t.Logf("second stop after reformatting: decision=%q reason=%q", second.Decision, second.Reason)
	if second.Decision == "block" {
		t.Errorf("the same react 19.3.1 pin blocked twice because its line moved")
	}
}

// C3: k8s.io/client-go shape: legacy v4..v11 +incompatible tags fill the 8
// kept times, so a pin of the 2-day-old v0.37.3 neither blocks nor warns,
// and `auto deps latest` claims it is out 7 days or more.
func TestReview_GoLegacyTagsLetAYoungPinThrough(t *testing.T) {
	kv := map[string]string{
		"/k8s.io/client-go/@latest":         `{"Version":"v0.37.3"}`,
		"/k8s.io/client-go/@v/list":         "v0.37.2\nv0.37.3\nv4.0.0+incompatible\nv5.0.0+incompatible\nv6.0.0+incompatible\nv7.0.0+incompatible\nv8.0.0+incompatible\nv9.0.0+incompatible\nv10.0.0+incompatible\nv11.0.0+incompatible\n",
		"/k8s.io/client-go/@v/v0.37.3.info": fmt.Sprintf(`{"Version":"v0.37.3","Time":%q}`, rvAgo(2*rvDay)),
		"/k8s.io/client-go/@v/v0.37.2.info": fmt.Sprintf(`{"Version":"v0.37.2","Time":%q}`, rvAgo(30*rvDay)),
	}
	for v := 4; v <= 11; v++ {
		kv[fmt.Sprintf("/k8s.io/client-go/@v/v%d.0.0+incompatible.info", v)] = fmt.Sprintf(`{"Time":%q}`, rvAgo(time.Duration(2000-v)*rvDay))
	}
	rvSet(t, kv)
	useFixtureRegistry(t, 0)
	gomod := "module example.com/x\n\ngo 1.27\n\nrequire k8s.io/client-go v0.37.3\n"
	got := runStopReply(t, newManifestRepo(t, nil, map[string]string{"go.mod": gomod}), freshSession(t), "done")
	t.Logf("stop: decision=%q reason=%q system=%q", got.Decision, got.Reason, got.SystemMessage)

	cmd := newDepsLatestCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"go:k8s.io/client-go"})
	require.NoError(t, cmd.Execute())
	t.Logf("auto deps latest:\n%s", out.String())
	if got.Decision != "block" {
		t.Errorf("a 2-day-old v0.37.3 pin passes the cooldown gate")
	}
}

// C4: a young backport on an older line while the latest is settled: the
// message says no release has settled yet.
func TestReview_YoungBackportMessage(t *testing.T) {
	rvSet(t, map[string]string{
		"/-/package/react/dist-tags": `{"latest":"19.3.1"}`,
		"/react":                     fmt.Sprintf(`{"time":{"18.3.1":%q,"18.3.2":%q,"19.3.1":%q}}`, rvAgo(400*rvDay), rvAgo(2*rvDay), rvAgo(30*rvDay)),
	})
	useFixtureRegistry(t, 0)
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	cfgDir := newManifestRepo(t, nil, reactManifest("18.3.2"))
	got := runStopReply(t, cfgDir, freshSession(t), "done")
	t.Logf("decision=%q reason=%q", got.Decision, got.Reason)
}

// C5: every Go .info failing: no times and no warning in the stop output.
func TestReview_GoTimesUnknownDoesNotWarn(t *testing.T) {
	rvSet(t, map[string]string{
		"/example.com/q/@latest": `{"Version":"v1.4.0"}`,
		"/example.com/q/@v/list": "v1.3.0\nv1.4.0\n",
	}) // no .info routes: 404 for each
	useFixtureRegistry(t, 0)
	gomod := "module example.com/x\n\ngo 1.27\n\nrequire example.com/q v1.4.0\n"
	got := runStopReply(t, newManifestRepo(t, nil, map[string]string{"go.mod": gomod}), freshSession(t), "done")
	t.Logf("decision=%q reason=%q system=%q", got.Decision, got.Reason, got.SystemMessage)
}

// N: `auto deps outdated` with the newest (young) release pinned.
func TestReview_OutdatedShowsSettledAsLatest(t *testing.T) {
	useCooldownRegistry(t)
	dir := newManifestRepo(t, nil, map[string]string{"package.json": `{"dependencies":{"react":"19.3.1"},"devDependencies":{"left":"1.0.0"}}` + "\n"})
	cmd := newDepsOutdatedCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--dir", dir})
	require.NoError(t, cmd.Execute())
	t.Logf("auto deps outdated:\n%s", out.String())
}

// N: post release as PyPI latest: not in Times, printed as settled.
func TestReview_PostReleaseLatestClaimsSettled(t *testing.T) {
	rvSet(t, map[string]string{
		"/pypi/postpkg/json": fmt.Sprintf(`{"info":{"version":"1.0.0.post1"},"releases":{"1.0.0":[{"upload_time_iso_8601":%q}],"1.0.0.post1":[{"upload_time_iso_8601":%q}]}}`,
			rvAgo(30*rvDay), rvAgo(2*time.Hour)),
	})
	useFixtureRegistry(t, 0)
	cmd := newDepsLatestCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"pypi:postpkg"})
	require.NoError(t, cmd.Execute())
	t.Logf("auto deps latest (1.0.0.post1 uploaded 2h ago):\n%s", out.String())
}
