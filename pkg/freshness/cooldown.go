package freshness

import (
	"context"
	"encoding/json"
	"fmt"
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

// maxReleaseTimes bounds the release times kept per package: the newest
// by time, so a release missing from a complete list is older than all.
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

// timeOf is the release time of version v: the key spelled the same, or
// the same but for a leading v (never a looser match, which would pick one
// of 2.32.0.20261129 and 2.32.0.20260101 at random).
func timeOf(times map[string]time.Time, v string) (time.Time, bool) {
	if t, ok := times[v]; ok {
		return t, true
	}
	bare := strings.TrimPrefix(v, "v")
	for k, t := range times {
		if strings.TrimPrefix(k, "v") == bare {
			return t, true
		}
	}
	return time.Time{}, false
}

// applyCooldown recommends the newest stable release out for days: when
// the newest is younger, Version becomes the settled one and Newest keeps
// the newest. Without the newest's release time nothing is claimed
// settled: TimesErr says why.
func (l Latest) applyCooldown(kind string, now time.Time, days int) Latest {
	if !cooled(kind) || l.Err != "" {
		return l
	}
	l.CooldownDays = days
	if days == 0 || l.TimesErr != "" {
		return l
	}
	released, ok := timeOf(l.Times, l.Version)
	if !ok {
		l.TimesErr = "the release time of " + l.Version + " is unknown"
		return l
	}
	l.Released = released
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	if !released.After(cutoff) {
		return l
	}
	l.Newest, l.NewestAt = l.Version, released
	newest, _ := ParseVersion(l.Version)
	incompatible := strings.HasSuffix(l.Version, "+incompatible")
	settled, at := "", time.Time{}
	for v, t := range l.Times {
		pv, ok := ParseVersion(v)
		if !ok || pv.IsPrerelease() || t.After(cutoff) || Compare(pv, newest) > 0 || strings.HasSuffix(v, "+incompatible") != incompatible {
			continue
		}
		if cur, _ := ParseVersion(settled); settled == "" || Compare(pv, cur) > 0 || (Compare(pv, cur) == 0 && v > settled) {
			settled, at = v, t
		}
	}
	if settled == "" {
		l.CooldownEnds = released.Add(time.Duration(days) * 24 * time.Hour)
		return l
	}
	l.Version, l.Released = settled, at
	return l
}

// Young reports whether version v of a package was released within the
// cooldown. known is false unless its time is there, or the times are the
// package's complete list trimmed by time and their oldest is past the
// cutoff (a release missing from them is older still).
func Young(latest Latest, v string, now time.Time) (young, known bool) {
	if latest.CooldownDays == 0 {
		return false, false
	}
	cutoff := now.Add(-time.Duration(latest.CooldownDays) * 24 * time.Hour)
	if t, ok := timeOf(latest.Times, v); ok {
		return t.After(cutoff), true
	}
	// The kept times hold stable releases only, so a pre- or post-release
	// missing from them says nothing about its age.
	if pv, ok := ParseVersion(v); !ok || pv.IsPrerelease() {
		return false, false
	}
	if latest.TimesFull && !latest.TimesFloor.IsZero() && !latest.TimesFloor.After(cutoff) {
		return false, true
	}
	return false, false
}

// Withdrawn reports a release its registry withdrew: unpublished or
// deprecated on npm, yanked on PyPI or crates.io.
func Withdrawn(latest Latest, v string) bool {
	if latest.Withdrawn[v] {
		return true
	}
	return latest.Withdrawn[strings.TrimPrefix(v, "v")] || latest.Withdrawn["v"+v]
}

// keepNewest trims eligible release times to the newest by time and says
// how old the oldest kept is (zero when nothing was trimmed).
func keepNewest(times map[string]time.Time) (map[string]time.Time, time.Time) {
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
	var floor time.Time
	for i, r := range all {
		if i == maxReleaseTimes {
			floor = all[i-1].t
			break
		}
		out[r.v] = r.t
	}
	if floor.IsZero() && len(all) > 0 {
		floor = all[len(all)-1].t
	}
	return out, floor
}

// npmTimes are an npm package's release times, without the releases it
// withdrew: unpublished ones (in `time`, not in `versions`) and deprecated
// ones.
func (c *Client) npmTimes(ctx context.Context, name string, it Item, l *Latest) error {
	var doc struct {
		Time     map[string]string `json:"time"`
		Versions map[string]struct {
			Deprecated json.RawMessage `json:"deprecated"`
		} `json:"versions"`
	}
	if err := c.getJSONLimit(ctx, c.npmBase(it)+"/"+strings.Replace(name, "/", "%2f", 1), &doc, maxNPMDocBytes); err != nil {
		return err
	}
	times := map[string]time.Time{}
	l.Withdrawn = map[string]bool{}
	for v, s := range doc.Time {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil || v == "created" || v == "modified" {
			continue
		}
		meta, published := doc.Versions[v]
		if dep := strings.TrimSpace(string(meta.Deprecated)); !published || (dep != "" && dep != "false" && dep != `""`) {
			l.Withdrawn[v] = true
			continue
		}
		times[v] = t
	}
	l.Times, l.TimesFloor = keepNewest(times)
	l.TimesFull = true
	return nil
}

// maxNPMDocBytes bounds an npm package document: vite's is 39 MB.
const maxNPMDocBytes = 128 << 20

// goTimes are a Go module's release times: @latest's, and the .info of the
// newest stable versions at or below it with the same +incompatible-ness
// (a v9 +incompatible tag says nothing about a v0 module line), until one
// a month old is found.
func (c *Client) goTimes(ctx context.Context, path string, l *Latest) error {
	proxy, reason := c.goProxy()
	if proxy == "" || c.goPrivate(path) != "" {
		return fmt.Errorf("%s", reason)
	}
	base := proxy + "/" + escapeModulePath(path) + "/@v/"
	body, err := c.getText(ctx, base+"list")
	if err != nil {
		return err
	}
	latest, _ := ParseVersion(l.Version)
	incompatible := strings.HasSuffix(l.Version, "+incompatible")
	var vs []string
	for _, v := range strings.Fields(body) {
		pv, ok := ParseVersion(v)
		if ok && !pv.IsPrerelease() && Compare(pv, latest) <= 0 && strings.HasSuffix(v, "+incompatible") == incompatible {
			vs = append(vs, v)
		}
	}
	sort.Slice(vs, func(a, b int) bool {
		pa, _ := ParseVersion(vs[a])
		pb, _ := ParseVersion(vs[b])
		return Compare(pa, pb) > 0
	})
	days, _ := CooldownDays()
	month := c.now().Add(-time.Duration(max(30, days)) * 24 * time.Hour) // past any cooldown in use
	for i, v := range vs {
		if i == 8 {
			break
		}
		if _, ok := l.Times[v]; ok {
			continue
		}
		t, err := c.GoReleaseTime(ctx, path, v)
		if err != nil {
			return fmt.Errorf("the release time of %s: %w", v, err)
		}
		l.Times[v] = t
		if !t.After(month) {
			break
		}
	}
	return nil
}

// GoReleaseTime is a Go module version's time from the proxy's .info.
func (c *Client) GoReleaseTime(ctx context.Context, path, v string) (time.Time, error) {
	proxy, reason := c.goProxy()
	if proxy == "" || c.goPrivate(path) != "" {
		return time.Time{}, fmt.Errorf("%s", reason)
	}
	var info struct{ Time time.Time }
	if err := c.getJSON(ctx, proxy+"/"+escapeModulePath(path)+"/@v/"+v+".info", &info); err != nil {
		return time.Time{}, err
	}
	if info.Time.IsZero() {
		return time.Time{}, fmt.Errorf("no time in the .info")
	}
	return info.Time, nil
}
