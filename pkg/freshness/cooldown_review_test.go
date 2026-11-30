package freshness

// Review reproductions for PR #396 (scratch clone only, never committed).

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type rvRoute struct {
	status int
	body   string
}

func rvServer(t *testing.T, routes map[string]rvRoute) (*httptest.Server, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		rt, ok := routes[r.URL.EscapedPath()]
		mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		if rt.status != 0 && rt.status != 200 {
			http.Error(w, "fail", rt.status)
			return
		}
		_, _ = w.Write([]byte(rt.body))
	}))
	t.Cleanup(srv.Close)
	return srv, &mu
}

func rvClient(t *testing.T, base, cache string) *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 2 * time.Second},
		Endpoints: Endpoints{GoProxy: base, NPM: base, PyPI: base, Crates: base, DockerHub: base, GoDL: base, NodeDist: base, PythonEOL: base},
		CacheDir:  cache, TTL: 24 * time.Hour, Concurrency: 2,
		Env: func(string) string { return "" }, GoEnvFile: "off",
	}
}

func ago(d time.Duration) string { return time.Now().UTC().Add(-d).Format(time.RFC3339) }

const day = 24 * time.Hour

// R1: a Go module whose legacy +incompatible tags sort above the current
// line (k8s.io/client-go): the young latest never gets a time, so it is
// reported settled and a pin of it is "known settled".
func TestReview_GoLegacyTagsHideYoungLatest(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	routes := map[string]rvRoute{
		"/k8s.io/client-go/@latest":         {body: `{"Version":"v0.37.3"}`},
		"/k8s.io/client-go/@v/list":         {body: "v0.37.2\nv0.37.3\nv4.0.0+incompatible\nv5.0.0+incompatible\nv6.0.0+incompatible\nv7.0.0+incompatible\nv8.0.0+incompatible\nv9.0.0+incompatible\nv10.0.0+incompatible\nv11.0.0+incompatible\n"},
		"/k8s.io/client-go/@v/v0.37.3.info": {body: fmt.Sprintf(`{"Version":"v0.37.3","Time":%q}`, ago(2*day))},
		"/k8s.io/client-go/@v/v0.37.2.info": {body: fmt.Sprintf(`{"Version":"v0.37.2","Time":%q}`, ago(30*day))},
	}
	for v := 4; v <= 11; v++ {
		routes[fmt.Sprintf("/k8s.io/client-go/@v/v%d.0.0+incompatible.info", v)] = rvRoute{body: fmt.Sprintf(`{"Time":%q}`, ago(time.Duration(2000-v)*day))}
	}
	srv, _ := rvServer(t, routes)
	c := rvClient(t, srv.URL, t.TempDir())
	l := c.Lookup(context.Background(), Item{Ecosystem: EcoGo, Name: "k8s.io/client-go"})
	y, known := Young(l, "0.37.3", time.Now())
	t.Logf("Version=%s Released=%v Newest=%q times=%d young=%v known=%v", l.Version, l.Released, l.Newest, len(l.Times), y, known)
	if !y {
		t.Errorf("v0.37.3 released 2 days ago is judged young=%v known=%v (Released zero=%v)", y, known, l.Released.IsZero())
	}
}

// R2: a Go backport on an older line that is not among the 8 highest
// versions is "known settled" although it is 1 day old.
func TestReview_GoYoungBackportJudgedSettled(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	list := ""
	routes := map[string]rvRoute{"/example.com/m/@latest": {body: `{"Version":"v1.15.0"}`}}
	for i := 0; i <= 15; i++ {
		v := fmt.Sprintf("v1.%d.0", i)
		list += v + "\n"
		routes["/example.com/m/@v/"+v+".info"] = rvRoute{body: fmt.Sprintf(`{"Time":%q}`, ago(time.Duration(200-10*i)*day))}
	}
	list += "v1.2.1\n" // backport released yesterday
	routes["/example.com/m/@v/v1.2.1.info"] = rvRoute{body: fmt.Sprintf(`{"Time":%q}`, ago(day))}
	routes["/example.com/m/@v/list"] = rvRoute{body: list}
	srv, _ := rvServer(t, routes)
	l := rvClient(t, srv.URL, t.TempDir()).Lookup(context.Background(), Item{Ecosystem: EcoGo, Name: "example.com/m"})
	y, known := Young(l, "1.2.1", time.Now())
	t.Logf("times kept=%d young=%v known=%v", len(l.Times), y, known)
	if !y && known {
		t.Errorf("v1.2.1 released yesterday is reported as known settled")
	}
}

// R3: a transient release-times failure is cached with the answer for the
// whole TTL; the next lookup cannot recover.
func TestReview_TimesErrIsCachedForTheTTL(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	routes := map[string]rvRoute{
		"/-/package/lib/dist-tags": {body: `{"latest":"2.1.0"}`},
		"/lib":                     {status: 503},
	}
	srv, mu := rvServer(t, routes)
	cache := t.TempDir()
	first := rvClient(t, srv.URL, cache).Lookup(context.Background(), Item{Ecosystem: EcoNPM, Name: "lib"})
	mu.Lock()
	routes["/lib"] = rvRoute{body: fmt.Sprintf(`{"time":{"2.1.0":%q,"2.0.0":%q},"versions":{"2.1.0":{},"2.0.0":{}}}`, ago(day), ago(30*day))}
	mu.Unlock()
	second := rvClient(t, srv.URL, cache).Lookup(context.Background(), Item{Ecosystem: EcoNPM, Name: "lib"})
	t.Logf("first TimesErr=%q; second (registry healthy) TimesErr=%q Version=%s Newest=%q", first.TimesErr, second.TimesErr, second.Version, second.Newest)
	if second.TimesErr != "" {
		t.Errorf("the 503 from the first lookup is served from the cache: %q", second.TimesErr)
	}
}

// R4: every Go .info failing leaves no times and no TimesErr: the
// cooldown is skipped with no warning (AC-16 wants a warning).
func TestReview_GoInfoFailuresAreSilent(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	routes := map[string]rvRoute{
		"/example.com/q/@latest":        {body: `{"Version":"v1.4.0"}`},
		"/example.com/q/@v/list":        {body: "v1.3.0\nv1.4.0\n"},
		"/example.com/q/@v/v1.4.0.info": {status: 500},
		"/example.com/q/@v/v1.3.0.info": {status: 500},
	}
	srv, _ := rvServer(t, routes)
	l := rvClient(t, srv.URL, t.TempDir()).Lookup(context.Background(), Item{Ecosystem: EcoGo, Name: "example.com/q"})
	_, known := Young(l, "1.4.0", time.Now())
	t.Logf("Times=%d TimesErr=%q known=%v", len(l.Times), l.TimesErr, known)
	if l.TimesErr == "" && !known {
		t.Errorf("release times unknown but TimesErr is empty, so nothing warns")
	}
}

// R5: npm keeps unpublished versions in `time`; the pulled release is
// recommended as the settled one.
func TestReview_NPMUnpublishedVersionChosenAsSettled(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	routes := map[string]rvRoute{
		"/-/package/lib2/dist-tags": {body: `{"latest":"1.0.2"}`},
		// 1.0.1 was malicious and unpublished: still in time, gone from versions.
		"/lib2": {body: fmt.Sprintf(`{"time":{"created":%q,"1.0.0":%q,"1.0.1":%q,"1.0.2":%q},"versions":{"1.0.0":{},"1.0.2":{}}}`,
			ago(90*day), ago(90*day), ago(9*day), ago(2*day))},
	}
	srv, _ := rvServer(t, routes)
	l := rvClient(t, srv.URL, t.TempDir()).Lookup(context.Background(), Item{Ecosystem: EcoNPM, Name: "lib2"})
	t.Logf("recommended=%s newest=%s", l.Version, l.Newest)
	if l.Version == "1.0.1" {
		t.Errorf("the unpublished 1.0.1 is recommended as settled")
	}
}

// R6: npm deprecated and PyPI yanked releases are recommended as settled.
func TestReview_DeprecatedAndYankedChosenAsSettled(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	routes := map[string]rvRoute{
		"/-/package/lib3/dist-tags": {body: `{"latest":"2.0.6"}`},
		"/lib3": {body: fmt.Sprintf(`{"time":{"2.0.4":%q,"2.0.5":%q,"2.0.6":%q},"versions":{"2.0.4":{},"2.0.5":{"deprecated":"broken, use 2.0.6"},"2.0.6":{}}}`,
			ago(60*day), ago(20*day), ago(2*day))},
		"/pypi/pylib/json": {body: fmt.Sprintf(`{"info":{"version":"2.0.6"},"releases":{"2.0.4":[{"upload_time_iso_8601":%q}],"2.0.5":[{"upload_time_iso_8601":%q,"yanked":true,"yanked_reason":"broken"}],"2.0.6":[{"upload_time_iso_8601":%q}]}}`,
			ago(60*day), ago(20*day), ago(2*day))},
	}
	srv, _ := rvServer(t, routes)
	c := rvClient(t, srv.URL, t.TempDir())
	n := c.Lookup(context.Background(), Item{Ecosystem: EcoNPM, Name: "lib3"})
	p := c.Lookup(context.Background(), Item{Ecosystem: EcoPyPI, Name: "pylib"})
	t.Logf("npm recommended=%s (2.0.5 deprecated); pypi recommended=%s (2.0.5 yanked)", n.Version, p.Version)
	if n.Version == "2.0.5" || p.Version == "2.0.5" {
		t.Errorf("a deprecated/yanked release is the settled recommendation")
	}
}

// R7: four-part versions collapse to three numbers, so releaseOf picks a
// random one of them and Young flips between runs.
func TestReview_FourPartVersionsAreNondeterministic(t *testing.T) {
	now := time.Now()
	l := Latest{CooldownDays: 7, Times: map[string]time.Time{"2.32.0.20241016": now.Add(-40 * day), "2.32.0.20261129": now.Add(-day)}}
	counts := map[bool]int{}
	for i := 0; i < 200; i++ {
		y, _ := Young(l, "2.32.0.20261129", now)
		counts[y]++
	}
	t.Logf("Young(2.32.0.20261129, 1 day old): true=%d false=%d", counts[true], counts[false])
	if counts[false] > 0 {
		t.Errorf("a 1-day-old four-part release is judged settled %d/200 times", counts[false])
	}
}

// R8: an old-binary cache entry (no times, no times_error) inside the TTL
// makes the cooldown silently unknown.
func TestReview_OldCacheEntryIsSilent(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	cache := t.TempDir()
	c := rvClient(t, "http://127.0.0.1:1", cache)
	c.writeCache("npm:react|http://127.0.0.1:1", Latest{Version: "19.3.1", Source: "x", FetchedAt: time.Now().Add(-time.Hour)})
	l := c.Lookup(context.Background(), Item{Ecosystem: EcoNPM, Name: "react"})
	_, known := Young(l, "19.3.1", time.Now())
	t.Logf("Version=%s Times=%d TimesErr=%q known=%v", l.Version, len(l.Times), l.TimesErr, known)
	if !known && l.TimesErr == "" {
		t.Errorf("a cached answer without release times neither refetches nor reports why")
	}
}

// N: one PyPI lookup downloads the same JSON document twice.
func TestReview_PyPIDocumentFetchedTwice(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	var mu sync.Mutex
	hits := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()
		switch r.URL.Path {
		case "/pypi/dj/json":
			_, _ = w.Write([]byte(fmt.Sprintf(`{"info":{"version":"6.1.3"},"releases":{"6.1.3":[{"upload_time_iso_8601":%q}]}}`, ago(30*day))))
		case "/api/v1/crates/sd":
			_, _ = w.Write([]byte(`{"crate":{"max_stable_version":"1.0.0"}}`))
		case "/api/v1/crates/sd/versions":
			_, _ = w.Write([]byte(fmt.Sprintf(`{"versions":[{"num":"1.0.0","created_at":%q}]}`, ago(30*day))))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	c := rvClient(t, srv.URL, t.TempDir())
	c.Lookup(context.Background(), Item{Ecosystem: EcoPyPI, Name: "dj"})
	c.Lookup(context.Background(), Item{Ecosystem: EcoCrates, Name: "sd"})
	t.Logf("requests per path: %v", hits)
}

// Privacy: GOPRIVATE modules and a private PyPI index never reach the
// public endpoints for release times either; npm times use the .npmrc registry.
func TestReview_PrivateNamesStayPrivate(t *testing.T) {
	t.Setenv("AUTOPUS_DEPS_COOLDOWN_DAYS", "")
	var mu sync.Mutex
	var paths []string
	pub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		http.NotFound(w, r)
	}))
	t.Cleanup(pub.Close)
	priv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/-/package/@corp%2fx/dist-tags", "/-/package/@corp/x/dist-tags":
			_, _ = w.Write([]byte(`{"latest":"1.0.0"}`))
		case "/@corp%2fx", "/@corp/x":
			_, _ = w.Write([]byte(fmt.Sprintf(`{"time":{"1.0.0":%q}}`, ago(day))))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(priv.Close)
	env := map[string]string{"GOPRIVATE": "corp.example.com", "PIP_INDEX_URL": "https://pypi.corp.example.com/simple"}
	c := rvClient(t, pub.URL, t.TempDir())
	c.Env = func(k string) string { return env[k] }
	g := c.Lookup(context.Background(), Item{Ecosystem: EcoGo, Name: "corp.example.com/secret"})
	p := c.Lookup(context.Background(), Item{Ecosystem: EcoPyPI, Name: "corp-secret"})
	n := c.Lookup(context.Background(), Item{Ecosystem: EcoNPM, Name: "@corp/x", Registry: priv.URL})
	t.Logf("public paths hit: %v; go err=%q pypi err=%q npm(private registry) version=%s newest=%q times=%d", paths, g.Err, p.Err, n.Version, n.Newest, len(n.Times))
	if len(paths) != 0 {
		t.Errorf("private names reached the public endpoint: %v", paths)
	}
}

// Range and pseudo-version specs: what Young is asked about.
func TestReview_RangeAndPseudoSpecs(t *testing.T) {
	now := time.Now()
	l := Latest{CooldownDays: 7, Version: "19.3.0", Newest: "19.3.1", Times: map[string]time.Time{"19.3.1": now.Add(-3 * day), "19.3.0": now.Add(-30 * day), "19.2.0": now.Add(-60 * day)}}
	for _, spec := range []string{"^19.2.0", "~19.3.0", "*", "latest", ">=19.0.0", "~=19.3.0", "19.x", "v19.3.2-0.20261129000000-abcdef123456"} {
		c, ok := ParseConstraint(spec, false)
		y, k := Young(l, c.Base.String(), now)
		t.Logf("spec %-40q ok=%v base=%-40q young=%v known=%v", spec, ok, c.Base.String(), y, k)
	}
}
