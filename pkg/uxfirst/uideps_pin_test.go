package uxfirst

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pinnedUIDeps is the set of package.json dependencies that make a package
// a web UI for the screen rules. The list moved to the shared web-package
// registry (pkg/detect); this table was written against the code before the
// move and must keep passing after it.
var pinnedUIDeps = []string{"react", "react-dom", "next", "vue", "nuxt", "svelte", "@sveltejs/kit", "@angular/core",
	"solid-js", "preact", "react-native", "expo", "astro", "@remix-run/react", "react-router", "react-router-dom",
	"@tanstack/react-router", "lit", "@builder.io/qwik"}

// The derived list is the pinned set exactly, so a registry entry that
// gains RendersUI fails here even when no fixture names it.
func TestUIDeps_AreThePinnedSet(t *testing.T) {
	assert.ElementsMatch(t, pinnedUIDeps, uiDeps)
}

func TestWebUI_PinnedDependencySet(t *testing.T) {
	detects := func(field, dep string) bool {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"`+field+`":{"`+dep+`":"1.0.0"}}`), 0o644))
		return WebUI(root)("routes/x.ts")
	}
	for _, dep := range pinnedUIDeps {
		for _, field := range []string{"dependencies", "devDependencies", "peerDependencies"} {
			assert.True(t, detects(field, dep), "%s in %s", dep, field)
		}
	}
	for _, dep := range []string{"express", "vite", "playwright", "@playwright/test", "angular", "nestjs"} {
		assert.False(t, detects("dependencies", dep), "%s is not a UI framework", dep)
	}
}
