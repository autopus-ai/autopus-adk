package uxfirst

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func webYes(string) bool { return true }
func webNo(string) bool  { return false }

// Every framework pattern the defaults claim is a screen, each a positive
// control for the negatives below that share its directory.
func TestIsScreen_FrameworkDefaults(t *testing.T) {
	screens := []string{
		"app/checkout/page.tsx",                   // Next.js app router
		"src/app/(auth)/login/page.jsx",           // Next.js route group
		"pages/about.tsx",                         // Next.js pages router
		"src/pages/settings/index.jsx",            // pages router, nested
		"app/routes/dashboard.tsx",                // React Router / Remix route module
		"app/routes/_index.tsx",                   // flat route index module
		"src/routes/profile/+page.svelte",         // SvelteKit
		"src/pages/Account.vue",                   // Vue / Nuxt pages
		"src/views/OrderHistory.vue",              // Vue views
		"lib/features/cart/cart_screen.dart",      // Flutter *_screen.dart
		"lib/screens/onboarding.dart",             // Flutter screens/
		"App/Screens/Checkout/CheckoutView.swift", // SwiftUI view under Screens/
		"Sources/App/PaymentScreen.swift",         // SwiftUI *Screen.swift
		"app/src/main/java/x/ui/ProfileScreen.kt", // Android Compose *Screen.kt
		"src/screens/Home.tsx",                    // generic screens/ dir
		"app/views/orders/index.html.erb",         // server-side view template
		"web/pages/pricing.ts",                    // .ts page where the package has a UI framework
	}
	for _, f := range screens {
		assert.True(t, IsScreen(f, nil, webYes), f)
	}
}

func TestIsScreen_NotScreens(t *testing.T) {
	notScreens := []string{
		"src/components/Button.tsx",                // component
		"src/pages/components/Header.tsx",          // component inside pages/
		"src/pages/About.test.tsx",                 // test in pages/
		"src/screens/Home.spec.ts",                 // spec in screens/
		"src/screens/Home.stories.tsx",             // story in screens/
		"src/pages/__tests__/About.tsx",            // test dir
		"pages/_app.tsx",                           // Next.js special
		"pages/api/users.ts",                       // API route
		"app/checkout/layout.tsx",                  // layout, not a page
		"app/checkout/loading.tsx",                 // loading state
		"app/api/users/route.ts",                   // route handler
		"src/routes/profile/+layout.svelte",        // SvelteKit layout
		"src/routes/profile/+page.ts",              // SvelteKit load function
		"lib/screens/onboarding_test.dart",         // Flutter test
		"test/screens/home_screen_test.dart",       // Flutter test dir
		"App/Screens/CheckoutViewTests.swift",      // Swift test
		"App/Shared/AvatarView.swift",              // SwiftUI component outside Screens/
		"app/src/test/java/x/ProfileScreenTest.kt", // Kotlin test
		"app/views/orders/_form.html.erb",          // partial
		"src/types/pages.d.ts",                     // type declaration
		"internal/routes/users.go",                 // backend Go route
		"src/utils/format.ts",                      // plain module
	}
	for _, f := range notScreens {
		assert.False(t, IsScreen(f, nil, webYes), f)
	}
}

// A .js/.ts file under routes/ is a screen only where the package declares a
// UI framework: an Express router is not.
func TestIsScreen_ScriptFilesNeedAUIPackage(t *testing.T) {
	assert.True(t, IsScreen("routes/users.js", nil, webYes))
	assert.False(t, IsScreen("routes/users.js", nil, webNo))
	assert.False(t, IsScreen("routes/users.js", nil, nil))
	assert.True(t, IsScreen("routes/users.jsx", nil, webNo), ".jsx is UI on its own")
}

func TestIsScreen_GlobsReplaceDefaults(t *testing.T) {
	globs := []string{"src/features/**/Screen.tsx"}
	assert.True(t, IsScreen("src/features/cart/Screen.tsx", globs, webYes))
	assert.False(t, IsScreen("src/pages/About.tsx", globs, webYes), "the defaults no longer apply")
	assert.True(t, IsScreen("src/pages/About.tsx", nil, webYes), "positive control: a default screen")
	assert.False(t, IsScreen("src/features/cart/Screen.test.tsx", []string{"src/features/**"}, webYes), "tests stay excluded")
}

func TestWebUI_NearestPackageDecides(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, rel), []byte(body), 0o644))
	}
	write("package.json", `{"dependencies":{"react":"19.0.0"}}`)
	write("apps/api/package.json", `{"dependencies":{"express":"5.0.0"}}`)
	ui := WebUI(root)
	assert.True(t, ui("src/routes/home.ts"), "root package has react")
	assert.False(t, ui("apps/api/routes/users.js"), "nearest package is express only")
	assert.False(t, WebUI(t.TempDir())("routes/users.js"), "no package.json at all")
}

func TestExemption_ReadsReasonAndStripsCommentClosers(t *testing.T) {
	root := t.TempDir()
	cases := map[string]string{
		"a.tsx":  "{/* autopus:ux-exempt internal admin tool */}\nexport default function A() {}\n",
		"b.html": "<!-- autopus:ux-exempt spike page -->\n<p>x</p>\n",
		"c.dart": "// autopus:ux-exempt: generated by the scaffolder\n",
	}
	for name, body := range cases {
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(body), 0o644))
	}
	for name, want := range map[string]string{"a.tsx": "internal admin tool", "b.html": "spike page", "c.dart": "generated by the scaffolder"} {
		reason, found := Exemption(root, name)
		assert.True(t, found, name)
		assert.Equal(t, want, reason, name)
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "bare.tsx"), []byte("// autopus:ux-exempt\n"), 0o644))
	reason, found := Exemption(root, "bare.tsx")
	assert.True(t, found)
	assert.Empty(t, reason, "a bare marker gives no reason")
	require.NoError(t, os.WriteFile(filepath.Join(root, "none.tsx"), []byte("export {}\n"), 0o644))
	_, found = Exemption(root, "none.tsx")
	assert.False(t, found)
}
