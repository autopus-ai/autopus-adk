package freshness

// Cooldown cases from the review of PR #396: pre- and post-releases, deprecated-only packages.

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// keepNewest drops pre-release-looking versions, so Young's "older than
// the floor" inference also covers young ones it never kept.
func TestYoung_PreAndPostReleasesAreUnknown(t *testing.T) {
	now := time.Now()
	all := map[string]time.Time{"1.0.0": now.Add(-30 * day), "0.9.0": now.Add(-90 * day), "1.0.0.post1": now.Add(-2 * time.Hour), "1.1.0rc1": now.Add(-time.Hour)}
	kept, floor := keepNewest(all)
	l := Latest{CooldownDays: 7, Times: kept, TimesFull: true, TimesFloor: floor}
	for _, v := range []string{"1.0.0.post1", "1.1.0rc1"} {
		y, k := Young(l, v, now)
		t.Logf("%s (released %s ago): young=%v known=%v; kept=%v", v, now.Sub(all[v]).Round(time.Minute), y, k, len(kept))
		if k {
			t.Errorf("%s is not among the kept stable times: its age is unknown, not settled", v)
		}
	}
}

// An answer whose release list is legitimately empty (every npm version
// deprecated) is cached, then treated as an older auto's entry.
func TestVerify2_AllDeprecatedPackageCache(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	routes := map[string]rvRoute{
		"/-/package/gone/dist-tags": {body: `{"latest":"2.0.0"}`},
		"/gone":                     {body: fmt.Sprintf(`{"time":{"1.0.0":%q,"2.0.0":%q},"versions":{"1.0.0":{"deprecated":"moved to @x/gone"},"2.0.0":{"deprecated":"moved to @x/gone"}}}`, ago(400*day), ago(300*day))},
	}
	srv, mu := rvServer(t, routes)
	cache := t.TempDir()
	first := rvClient(t, srv.URL, cache).Lookup(context.Background(), Item{Ecosystem: EcoNPM, Name: "gone"})
	mu.Lock()
	routes["/-/package/gone/dist-tags"] = rvRoute{status: 503}
	mu.Unlock()
	second := rvClient(t, srv.URL, cache).Lookup(context.Background(), Item{Ecosystem: EcoNPM, Name: "gone"})
	t.Logf("first: Version=%s TimesErr=%q; second (registry down): TimesErr=%q", first.Version, first.TimesErr, second.TimesErr)
}
