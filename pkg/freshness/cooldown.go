package freshness

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DefaultCooldownDays is how long a library release must be out before it
// is recommended: a malicious release is usually found and pulled within
// days of being published.
const DefaultCooldownDays = 7

// maxReleaseTimes bounds the release times kept per package (the newest
// stable ones); an older pin is settled whatever its exact date.
const maxReleaseTimes = 40

// CooldownDays is the cooldown from AUTOPUS_DEPS_COOLDOWN_DAYS (0 turns it
// off); an unreadable value gives the default and a warning.
func CooldownDays() (int, string) {
	raw := strings.TrimSpace(os.Getenv("AUTOPUS_DEPS_COOLDOWN_DAYS"))
	if raw == "" {
		return DefaultCooldownDays, ""
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return DefaultCooldownDays, fmt.Sprintf("AUTOPUS_DEPS_COOLDOWN_DAYS=%q is not a whole number of days; using %d", raw, DefaultCooldownDays)
	}
	return n, ""
}

// cooled reports an ecosystem whose releases the cooldown covers: the
// libraries, not images (tags are re-pushed) or toolchains.
func cooled(kind string) bool {
	switch Ecosystem(kind) {
	case EcoNPM, EcoPyPI, EcoCrates, EcoGo:
		return true
	}
	return false
}

// applyCooldown recommends the newest stable release out for days: when
// the newest is younger, Version becomes the settled one and Newest keeps
// the newest. With no settled release, Version stays and CooldownEnds says
// when the newest settles.
func (l Latest) applyCooldown(now time.Time, days int) Latest {
	l.CooldownDays = days
	if l.Err != "" || len(l.Times) == 0 {
		return l
	}
	l.Released = releaseOf(l.Times, l.Version)
	if days == 0 || l.Released.IsZero() {
		return l
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	if !l.Released.After(cutoff) {
		return l
	}
	l.Newest, l.NewestAt = l.Version, l.Released
	settled, at := "", time.Time{}
	newest, _ := ParseVersion(l.Version)
	for v, t := range l.Times {
		pv, ok := ParseVersion(v)
		if !ok || pv.IsPrerelease() || t.After(cutoff) || Compare(pv, newest) > 0 {
			continue
		}
		if cur, _ := ParseVersion(settled); settled == "" || Compare(pv, cur) > 0 {
			settled, at = v, t
		}
	}
	if settled == "" {
		l.CooldownEnds = l.Released.Add(time.Duration(days) * 24 * time.Hour)
		return l
	}
	l.Version, l.Released = settled, at
	return l
}

// releaseOf is the release time of version v in times (zero if unknown).
func releaseOf(times map[string]time.Time, v string) time.Time {
	pv, ok := ParseVersion(v)
	if !ok {
		return time.Time{}
	}
	for k, t := range times {
		if pk, ok := ParseVersion(k); ok && Compare(pk, pv) == 0 && pk.Pre == pv.Pre {
			return t
		}
	}
	return time.Time{}
}

// Young reports whether version v of a package was released within the
// cooldown: known only when its time, or a newer time past the cutoff, is
// in latest.Times.
func Young(latest Latest, v string, now time.Time) (young, known bool) {
	if latest.CooldownDays == 0 || len(latest.Times) == 0 {
		return false, false
	}
	cutoff := now.Add(-time.Duration(latest.CooldownDays) * 24 * time.Hour)
	if t := releaseOf(latest.Times, v); !t.IsZero() {
		return t.After(cutoff), true
	}
	// Not among the newest releases kept: older than one that has settled,
	// so settled too.
	pv, ok := ParseVersion(v)
	if !ok {
		return false, false
	}
	for k, t := range latest.Times {
		if pk, ok := ParseVersion(k); ok && Compare(pk, pv) > 0 && !t.After(cutoff) {
			return false, true
		}
	}
	return false, false
}

// keepNewest trims times to the newest stable releases.
func keepNewest(times map[string]time.Time) map[string]time.Time {
	type rel struct {
		v string
		t time.Time
	}
	var all []rel
	for v, t := range times {
		if pv, ok := ParseVersion(v); ok && !pv.IsPrerelease() && !t.IsZero() {
			all = append(all, rel{v, t})
		}
	}
	sort.Slice(all, func(a, b int) bool { return all[a].t.After(all[b].t) })
	out := map[string]time.Time{}
	for i, r := range all {
		if i == maxReleaseTimes {
			break
		}
		out[r.v] = r.t
	}
	return out
}

// releaseTimes are a library's stable release times from its registry.
func (c *Client) releaseTimes(ctx context.Context, kind, name string, it Item) (map[string]time.Time, error) {
	times := map[string]time.Time{}
	switch Ecosystem(kind) {
	case EcoNPM:
		var doc struct {
			Time map[string]string `json:"time"`
		}
		if err := c.getJSON(ctx, c.npmBase(it)+"/"+strings.Replace(name, "/", "%2f", 1), &doc); err != nil {
			return nil, err
		}
		for v, s := range doc.Time {
			if t, err := time.Parse(time.RFC3339, s); err == nil && v != "created" && v != "modified" {
				times[v] = t
			}
		}
	case EcoPyPI:
		var doc struct {
			Releases map[string][]struct {
				Upload string `json:"upload_time_iso_8601"`
			} `json:"releases"`
		}
		if err := c.getJSON(ctx, c.Endpoints.PyPI+"/pypi/"+url.PathEscape(name)+"/json", &doc); err != nil {
			return nil, err
		}
		for v, files := range doc.Releases {
			for _, f := range files { // the first file uploaded is the release
				if t, err := time.Parse(time.RFC3339, f.Upload); err == nil && (times[v].IsZero() || t.Before(times[v])) {
					times[v] = t
				}
			}
		}
	case EcoCrates:
		var doc struct {
			Versions []struct {
				Num     string    `json:"num"`
				Created time.Time `json:"created_at"`
				Yanked  bool      `json:"yanked"`
			} `json:"versions"`
		}
		if err := c.getJSON(ctx, c.Endpoints.Crates+"/api/v1/crates/"+url.PathEscape(name)+"/versions", &doc); err != nil {
			return nil, err
		}
		for _, v := range doc.Versions {
			if !v.Yanked {
				times[v.Num] = v.Created
			}
		}
	case EcoGo:
		return c.goTimes(ctx, name)
	}
	return keepNewest(times), nil
}

// goTimes are a Go module's newest stable release times: the proxy lists
// versions, and each version's .info carries its time.
func (c *Client) goTimes(ctx context.Context, path string) (map[string]time.Time, error) {
	proxy, reason := c.goProxy()
	if proxy == "" || c.goPrivate(path) != "" {
		return nil, fmt.Errorf("%s", reason)
	}
	base := proxy + "/" + escapeModulePath(path) + "/@v/"
	body, err := c.getText(ctx, base+"list")
	if err != nil {
		return nil, err
	}
	var vs []Version
	raw := map[string]string{}
	for _, v := range strings.Fields(body) {
		if pv, ok := ParseVersion(v); ok && !pv.IsPrerelease() {
			vs = append(vs, pv)
			raw[pv.String()] = v
		}
	}
	sort.Slice(vs, func(a, b int) bool { return Compare(vs[a], vs[b]) > 0 })
	times := map[string]time.Time{}
	for i, pv := range vs {
		if i == 8 { // enough to pass a week of releases
			break
		}
		v := raw[pv.String()]
		var info struct{ Time time.Time }
		if err := c.getJSON(ctx, base+v+".info", &info); err == nil && !info.Time.IsZero() {
			times[v] = info.Time
		}
	}
	return times, nil
}
