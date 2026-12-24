package uxfirst

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

func TestStart_NormalizesGlobs(t *testing.T) {
	root := t.TempDir()
	rec, _, err := Start(root, "checkout", "flow", []string{"./app/checkout/**"}, t0)
	require.NoError(t, err)
	assert.Equal(t, []string{"app/checkout/**"}, rec.Screens)
	for _, bad := range []string{"", "/abs/**", "../outside/**"} {
		_, _, err := Start(root, "other", "flow", []string{bad}, t0)
		assert.Error(t, err, bad)
	}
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
