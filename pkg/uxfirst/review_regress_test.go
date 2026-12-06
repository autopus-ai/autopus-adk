package uxfirst

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// A committed `proto -> ../../..` link must not turn serve into a server
// of the whole project, and status must say why.
func TestServer_RefusesALinkedProtoDirectory(t *testing.T) {
	root, base, _ := serve(t)
	code, _ := do(t, "GET", base, nil, "")
	require.Equal(t, http.StatusOK, code, "positive control: the real proto/ is served")
	writeRel(t, root, ".env", "PROJECT_SECRET=hunter2")
	writeRel(t, root, "index.html", "<p>project root page</p>")
	proto := filepath.Join(root, ".autopus/ux/checkout/proto")
	require.NoError(t, os.RemoveAll(proto))
	require.NoError(t, os.Symlink("../../..", proto))
	for _, p := range []string{"", ".env", "index.html"} {
		code, body := do(t, "GET", base+p, nil, "")
		assert.Equal(t, http.StatusNotFound, code, p)
		assert.NotContains(t, body, "hunter2", p)
		assert.NotContains(t, body, "project root page", p)
	}
	rec, err := Load(root, "checkout")
	require.NoError(t, err)
	assert.Contains(t, StatusOf(root, rec, t0).Problem, "not a real directory")
}

func TestServer_FramingDeniedAndDirectoryRedirect(t *testing.T) {
	root, base, _ := serve(t)
	writeRel(t, root, ".autopus/ux/checkout/proto/payment/index.html", "<link href=step.css><p>pay</p>")
	resp, err := http.Get(base)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, "DENY", resp.Header.Get("X-Frame-Options"))
	assert.Contains(t, resp.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'")

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err = client.Get(base + "payment")
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusMovedPermanently, resp.StatusCode)
	assert.Equal(t, "/payment/", resp.Header.Get("Location"))
	code, body := do(t, "GET", base+"payment/", nil, "")
	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, body, "/__ux/overlay.js")
}

func TestApprove_NeedsScreensAndNormalizesGlobs(t *testing.T) {
	root := newUIRepo(t)
	_, _, err := Start(root, "checkout", "flow", nil, t0)
	require.NoError(t, err)
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "<p>a</p>")
	_, err = Approve(root, "checkout", "test", t0)
	assert.ErrorContains(t, err, "names no screens")

	_, _, err = Start(root, "checkout", "", []string{"./app/checkout/**"}, t0)
	require.NoError(t, err)
	a, err := Approve(root, "checkout", "test", t0)
	require.NoError(t, err)
	assert.Equal(t, []string{"app/checkout/**"}, a.Screens)
	writeRel(t, root, "app/checkout/page.tsx", "x")
	assert.Empty(t, evaluate(t, root, []string{"app/checkout/page.tsx"}, nil).Missing)

	for _, bad := range []string{"", "/abs/**", "../outside/**"} {
		_, _, err := Start(root, "other", "flow", []string{bad}, t0)
		assert.Error(t, err, bad)
	}
}

func TestStatus_ScreensChangedAfterApprovalAreNamed(t *testing.T) {
	root := t.TempDir()
	rec, _, err := Start(root, "checkout", "flow", []string{"app/checkout/**"}, t0)
	require.NoError(t, err)
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "<p>a</p>")
	_, err = Approve(root, "checkout", "test", t0)
	require.NoError(t, err)
	assert.Empty(t, StatusOf(root, rec, t0).Problem, "positive control")
	rec, _, err = Start(root, "checkout", "", []string{"app/checkout/**", "app/cart/**"}, t0)
	require.NoError(t, err)
	assert.Contains(t, StatusOf(root, rec, t0).Problem, "approve again")
}

func TestScope_ReviewCases(t *testing.T) {
	for _, f := range []string{
		"e2e/pages/LoginPage.ts", "cypress/pages/CartPage.js", "AppUITests/Screens/LoginScreen.swift",
		"integration_test/robots/login_screen.dart", "spec/fixtures/pages/login.html",
		"views/layouts/main.hbs", "views/partials/header.hbs", "app/views/layouts/admin.html.erb",
	} {
		assert.False(t, IsScreen(f, nil, webYes), f)
	}
	for _, f := range []string{
		"resources/views/checkout.blade.php", "WEB-INF/views/checkout.jsp", "views/checkout.mustache",
		"src/Pages/Checkout.vue", "src/Screens/Checkout.tsx",
	} {
		assert.True(t, IsScreen(f, nil, webYes), f)
	}
}

func TestExemptReason_TemplateClosersAndPunctuation(t *testing.T) {
	cases := map[string]string{
		" --}}":                    "",
		" {% endcomment %}":        "",
		" -- --}}":                 "",
		" admin only --}}":         "admin only",
		" spike page --%>":         "spike page",
		" 내부 화면 -->":               "내부 화면",
		" legacy {% endcomment %}": "legacy",
	}
	for rest, want := range cases {
		assert.Equal(t, want, exemptReason(rest), rest)
	}
}

func TestProto_HTMCountsAsAVariant(t *testing.T) {
	root := t.TempDir()
	_, _, err := Start(root, "checkout", "flow", []string{"app/**"}, t0)
	require.NoError(t, err)
	for _, n := range []string{"index.html", "a.htm", "b.htm", "c.htm"} {
		writeRel(t, root, ".autopus/ux/checkout/proto/"+n, "<p>x</p>")
	}
	_, err = Approve(root, "checkout", "test", t0)
	assert.ErrorContains(t, err, "3 variants")
}

func TestWaiver_RepeatedIsCountedOnce(t *testing.T) {
	root := newUIRepo(t)
	for i := 0; i < 2; i++ {
		_, err := Waive(root, "admin", "internal", []string{"app/admin/**"}, t0)
		require.NoError(t, err)
	}
	_, err := Waive(root, "admin", "internal, re-reviewed", []string{"app/admin/**"}, t0)
	require.NoError(t, err)
	gitDir, err := harnessfb.GitDir(root)
	require.NoError(t, err)
	assert.Equal(t, 2, fieldmetrics.SummarizeUX(fieldmetrics.Load(gitDir), t0.Add(-1)).Waivers,
		"the same waiver twice is one; a changed reason is another")
}

func TestNewFiles_AStagedRenameIsNotNew(t *testing.T) {
	root := newUIRepo(t)
	git(t, root, "mv", "app/page.tsx", "app/home-page.tsx")
	writeRel(t, root, "app/checkout/page.tsx", "x")
	got := NewFiles(context.Background(), root, []string{"app/home-page.tsx", "app/checkout/page.tsx"})
	assert.Equal(t, []string{"app/checkout/page.tsx"}, got)
}
