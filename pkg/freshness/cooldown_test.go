package freshness

import (
	"testing"
	"time"
)

func TestApplyCooldown_SettledAndBoundary(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	l := Latest{Version: "2.1.0", Times: map[string]time.Time{"2.1.0": now.Add(-2 * day), "2.0.5": now.Add(-20 * day), "3.0.0-rc1": now.Add(-day)}}
	got := l.applyCooldown("npm", now, 7)
	if got.Version != "2.0.5" || got.Newest != "2.1.0" || !got.Released.Equal(now.Add(-20*day)) {
		t.Fatalf("settled: %+v", got)
	}
	exact := Latest{Version: "2.1.0", Times: map[string]time.Time{"2.1.0": now.Add(-7 * day)}}.applyCooldown("npm", now, 7)
	if exact.Version != "2.1.0" || exact.Newest != "" {
		t.Fatalf("seven days exactly is settled: %+v", exact)
	}
	almost := Latest{Version: "2.1.0", Times: map[string]time.Time{"2.1.0": now.Add(-7*day + time.Hour)}}.applyCooldown("npm", now, 7)
	if almost.Newest != "2.1.0" || almost.CooldownEnds.IsZero() {
		t.Fatalf("no release settled: %+v", almost)
	}
	if off := l.applyCooldown("npm", now, 0); off.Version != "2.1.0" {
		t.Fatalf("zero days is off: %+v", off)
	}
}

func TestYoung_KnownAndOlderThanKept(t *testing.T) {
	now := time.Now()
	l := Latest{CooldownDays: 7, Times: map[string]time.Time{"1.4.0": now.Add(-time.Hour), "1.3.0": now.Add(-30 * 24 * time.Hour)},
		TimesFull: true, TimesFloor: now.Add(-30 * 24 * time.Hour)}
	if y, k := Young(l, "1.4.0", now); !y || !k {
		t.Fatal("1.4.0 is young")
	}
	if y, k := Young(l, "1.1.0", now); y || !k {
		t.Fatal("a release older than every kept one is settled")
	}
	if _, k := Young(Latest{CooldownDays: 7}, "1.4.0", now); k {
		t.Fatal("no times: unknown")
	}
}

func TestCooldownDays_Env(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "-3")
	if d, w := CooldownDays(); d != DefaultCooldownDays || w == "" {
		t.Fatalf("a negative value warns and uses the default: %d %q", d, w)
	}
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "14")
	if d, w := CooldownDays(); d != 14 || w != "" {
		t.Fatal("14")
	}
}
