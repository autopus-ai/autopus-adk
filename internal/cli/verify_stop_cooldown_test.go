package cli

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// useCooldownRegistry serves react's release times: 19.3.1 three days old,
// 19.3.0 a month old.
func useCooldownRegistry(t *testing.T) {
	t.Helper()
	now := time.Now().UTC()
	registryResponses["/react"] = fmt.Sprintf(`{"time":{"created":"2013-05-29T00:00:00Z","19.3.0":%q,"19.3.1":%q},"versions":{"19.3.0":{},"19.3.1":{}}}`,
		now.Add(-30*24*time.Hour).Format(time.RFC3339), now.Add(-3*24*time.Hour).Format(time.RFC3339))
	t.Cleanup(func() { delete(registryResponses, "/react") })
	useFixtureRegistry(t, 0)
}

func reactManifest(spec string) map[string]string {
	return map[string]string{"package.json": `{"dependencies":{"react":"` + spec + `"}}` + "\n"}
}

// A newly pinned release inside the cooldown blocks once, naming the
// settled release; the settled one passes, as does a version-pin reason.
func TestVerifyStop_CooldownBlocksAReleaseInsideIt(t *testing.T) {
	useCooldownRegistry(t)
	session := freshSession(t)
	dir := newManifestRepo(t, nil, reactManifest("19.3.1"))
	got := runStopReply(t, dir, session, "done")
	assert.Equal(t, "block", got.Decision)
	assert.Contains(t, got.Reason, "react 19.3.1 was released within the 7-day cooldown; use 19.3.0 (settled)")
	assert.Contains(t, got.Reason, "version-pin: <name> <reason>")
	assert.NotEqual(t, "block", runStopReply(t, dir, session, "done").Decision, "the same pin blocks once")

	settled := freshSession(t)
	assert.NotEqual(t, "block", runStopReply(t, newManifestRepo(t, nil, reactManifest("19.3.0")), settled, "done").Decision,
		"the settled release is not behind")
	pinned := freshSession(t)
	assert.NotEqual(t, "block", runStopReply(t, newManifestRepo(t, nil, reactManifest("19.3.1")), pinned,
		"done\nversion-pin: react security fix that cannot wait").Decision)
}

func TestVerifyStop_CooldownOffWithZeroDays(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "0")
	useCooldownRegistry(t)
	session := freshSession(t)
	assert.NotEqual(t, "block", runStopReply(t, newManifestRepo(t, nil, reactManifest("19.3.1")), session, "done").Decision)
}
