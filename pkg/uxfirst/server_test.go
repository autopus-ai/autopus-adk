package uxfirst

import (
	"crypto/sha256"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const page = "<html><head><title>Checkout</title></head><body><button id=\"pay\">Pay</button></body></html>"

// serve starts the real server on a random 127.0.0.1 port.
func serve(t *testing.T) (root, base string, srv *Server) {
	t.Helper()
	root = t.TempDir()
	_, _, err := Start(root, "checkout", "flow", []string{"app/checkout/**"}, t0)
	require.NoError(t, err)
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", page)
	writeRel(t, root, ".autopus/ux/checkout/proto/styles.css", "body{}")
	srv, ln, err := Listen(root, "checkout", 0)
	require.NoError(t, err)
	hs := &http.Server{Handler: srv}
	go func() { _ = hs.Serve(ln) }()
	t.Cleanup(func() { _ = hs.Close() })
	return root, srv.URL(), srv
}

func do(t *testing.T, method, url string, headers map[string]string, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	require.NoError(t, err)
	for k, v := range headers {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(data)
}

func tokenOf(t *testing.T, html string) string {
	m := regexp.MustCompile(`data-ux-token="([0-9a-f]+)"`).FindStringSubmatch(html)
	require.NotNil(t, m, html)
	return m[1]
}

func TestServer_BindsLoopbackAndInjectsTheOverlayOnlyInTheResponse(t *testing.T) {
	root, base, srv := serve(t)
	assert.True(t, strings.HasPrefix(base, "http://127.0.0.1:"))
	host, _, err := net.SplitHostPort(strings.TrimSuffix(strings.TrimPrefix(base, "http://"), "/"))
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", host)
	assert.NotZero(t, srv.port)

	before := sha256.Sum256([]byte(page))
	code, body := do(t, "GET", base, nil, "")
	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, body, `<button id="pay">Pay</button>`)
	assert.Contains(t, body, `src="/__ux/overlay.js"`)
	assert.Less(t, strings.Index(body, "/__ux/overlay.js"), strings.Index(body, "</body>"))
	disk, err := os.ReadFile(filepath.Join(root, ".autopus/ux/checkout/proto/index.html"))
	require.NoError(t, err)
	assert.Equal(t, before, sha256.Sum256(disk), "the file on disk is unchanged")

	code, body = do(t, "GET", base+"__ux/overlay.js", nil, "")
	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, body, "attachShadow")
	code, body = do(t, "GET", base+"styles.css", nil, "")
	assert.Equal(t, http.StatusOK, code)
	assert.NotContains(t, body, "overlay", "only HTML gets the overlay")
}

func TestServer_RefusesForeignHostsTraversalAndLinks(t *testing.T) {
	root, base, srv := serve(t)
	port := srv.port
	code, _ := do(t, "GET", base, map[string]string{"Host": "attacker.example:" + itoa(port)}, "")
	assert.Equal(t, http.StatusForbidden, code, "DNS rebinding host")
	code, _ = do(t, "GET", base, map[string]string{"Host": "localhost:" + itoa(port)}, "")
	assert.Equal(t, http.StatusOK, code, "positive control: localhost on the same port")

	writeRel(t, root, ".autopus/ux/checkout/brief.md", "private")
	for _, p := range []string{"../brief.md", "..%2fbrief.md", "%2e%2e/brief.md", "../../../../etc/passwd"} {
		code, body := do(t, "GET", base+p, nil, "")
		assert.NotEqual(t, http.StatusOK, code, p)
		assert.NotContains(t, body, "private", p)
	}
	outside := filepath.Join(t.TempDir(), "secret.txt")
	require.NoError(t, os.WriteFile(outside, []byte("secret"), 0o644))
	require.NoError(t, os.Symlink(outside, filepath.Join(root, ".autopus/ux/checkout/proto/leak.txt")))
	code, body := do(t, "GET", base+"leak.txt", nil, "")
	assert.Equal(t, http.StatusNotFound, code)
	assert.NotContains(t, body, "secret")
}

func TestServer_WritesNeedTokenOriginAndJSON(t *testing.T) {
	root, base, srv := serve(t)
	_, html := do(t, "GET", base, nil, "")
	token := tokenOf(t, html)
	origin := "http://127.0.0.1:" + itoa(srv.port)
	note := `{"page":"index.html","selector":"#pay","snippet":"Pay","text":"make it the primary color"}`
	good := map[string]string{"Origin": origin, "Content-Type": "application/json", "X-UX-Token": token}

	bad := []map[string]string{
		{"Origin": origin, "Content-Type": "application/json"},                                                // no token
		{"Origin": origin, "Content-Type": "application/json", "X-UX-Token": strings.Repeat("0", len(token))}, // wrong token
		{"Origin": "http://evil.example", "Content-Type": "application/json", "X-UX-Token": token},            // cross-site
		{"Content-Type": "application/json", "X-UX-Token": token},                                             // no origin
		{"Origin": origin, "Content-Type": "text/plain", "X-UX-Token": token},                                 // simple request
	}
	for i, h := range bad {
		code, _ := do(t, "POST", base+"__ux/notes", h, note)
		assert.Equal(t, http.StatusForbidden, code, i)
	}
	open, _ := OpenNotes(root, "checkout")
	assert.Empty(t, open, "no refused request wrote a note")

	code, _ := do(t, "POST", base+"__ux/notes", good, note)
	assert.Equal(t, http.StatusCreated, code)
	assert.Equal(t, "note", reviewEvent(t, srv))
	open, _ = OpenNotes(root, "checkout")
	require.Len(t, open, 1)
	assert.Equal(t, "#pay", open[0].Selector)
	assert.Equal(t, "Pay", open[0].Snippet)

	code, body := do(t, "GET", base+"__ux/notes", nil, "")
	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, body, "make it the primary color")

	code, _ = do(t, "POST", base+"__ux/approve", map[string]string{"Origin": "http://evil.example", "Content-Type": "application/json", "X-UX-Token": token}, "{}")
	assert.Equal(t, http.StatusForbidden, code)
	_, ok := LoadApproval(root, "checkout")
	assert.False(t, ok)
	code, _ = do(t, "POST", base+"__ux/approve", good, reviewBody(t, html))
	assert.Equal(t, http.StatusOK, code)
	a, ok := LoadApproval(root, "checkout")
	require.True(t, ok)
	assert.Equal(t, "browser", a.Via)
	assert.Equal(t, "approved", reviewEvent(t, srv))
	assert.Len(t, a.Files, 2)
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestReviewBindsChoiceScopeAndDisplayedContent(t *testing.T) {
	root, base, _ := serve(t)
	_, html := do(t, "GET", base, nil, "")
	headers := map[string]string{"Origin": strings.TrimSuffix(base, "/"), "Content-Type": "application/json", "X-UX-Token": tokenOf(t, html)}
	post := func(body string) int {
		code, _ := do(t, "POST", base+"__ux/approve", headers, body)
		return code
	}
	require.NotEqual(t, http.StatusOK, post("{}"), "an unspecified target cannot approve")
	require.NotEqual(t, http.StatusOK, post(`{"review":"yes"}`))
	choice := "A header + B table"
	rec, _, err := StartWithChoice(root, "checkout", "", nil, t0, &choice)
	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, post(reviewBody(t, html)))
	_, html = do(t, "GET", base, nil, "")
	assert.Contains(t, html, choice)
	assert.Contains(t, html, "app/checkout/**")
	writeRel(t, root, ".autopus/ux/checkout/proto/styles.css", "body{color:red}")
	require.Equal(t, http.StatusConflict, post(reviewBody(t, html)))
	_, ok := LoadApproval(root, "checkout")
	require.False(t, ok)
	_, html = do(t, "GET", base, nil, "")
	require.Equal(t, http.StatusOK, post(reviewBody(t, html)))
	a, ok := LoadApproval(root, "checkout")
	require.True(t, ok)
	assert.Equal(t, choice, a.Choice)
	assert.Equal(t, StateApproved, StatusOf(root, rec, t0).State)
	_, current := do(t, "GET", base+"__ux/status", nil, "")
	assert.Contains(t, current, `"state":"approved"`)
	assert.Contains(t, current, choice)
	require.Equal(t, http.StatusOK, post(reviewBody(t, html)))
	again, ok := LoadApproval(root, "checkout")
	require.True(t, ok)
	assert.Equal(t, a.At, again.At)
	changed := []string{"app/checkout/page.tsx"}
	assert.Empty(t, Evaluate(root, changed, nil, nil, t0).Missing)
	for _, field := range []string{"choice", "screens"} {
		update := rec
		if field == "choice" {
			update.Choice = "B only"
		} else {
			update.Screens = []string{"app/**"}
		}
		require.NoError(t, writeJSON(root, rel(rec.ID, recordFile), update))
		assert.Equal(t, StateStale, StatusOf(root, update, t0).State)
		assert.Len(t, Evaluate(root, changed, nil, nil, t0).Missing, 1)
		assert.Equal(t, http.StatusConflict, post(reviewBody(t, html)))
	}
}

func reviewEvent(t *testing.T, srv *Server) string {
	t.Helper()
	select {
	case event := <-srv.Events():
		return event
	case <-time.After(2 * time.Second):
		t.Fatal("missing review event")
		return ""
	}
}

func reviewBody(t *testing.T, html string) string {
	t.Helper()
	m := regexp.MustCompile(`data-ux-review="([0-9a-f]+)"`).FindStringSubmatch(html)
	require.NotNil(t, m)
	return `{"review":"` + m[1] + `"}`
}

func TestStaticReviewOnlyPermitsTheOverlayScript(t *testing.T) {
	root, base, _ := serve(t)
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", `<body><script nonce="agent">alert(1)</script></body>`)
	for _, target := range []string{base, base + "index.html"} {
		resp, err := http.Get(target)
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		require.NoError(t, err)
		nonce := regexp.MustCompile(`data-ux-state="[^"]+" nonce="([^"]+)"`).FindSubmatch(body)
		require.Len(t, nonce, 2)
		policy := resp.Header.Get("Content-Security-Policy")
		assert.Contains(t, policy, "script-src 'nonce-"+string(nonce[1])+"'")
		assert.NotContains(t, policy, "'unsafe-inline'")
		assert.NotEqual(t, "agent", string(nonce[1]))
	}
}
