package project

import (
	"os"
	"path/filepath"
	"testing"
)

// browserSignalDeps pins the package.json dependencies HasBrowserSignals
// counts. The list moved to the shared web-package registry (pkg/detect);
// this table was written against the code before the move and must keep
// passing after it.
var browserSignalDeps = []string{"@playwright/test", "playwright", "next", "nuxt", "vite", "react", "vue", "svelte"}

// The derived list is the pinned set exactly, so a registry entry that
// gains the attribute fails here even when no fixture names it.
func TestBrowserSignalPackages_AreThePinnedSet(t *testing.T) {
	got := map[string]bool{}
	for _, dep := range browserSignalPackages {
		got[dep] = true
	}
	want := map[string]bool{}
	for _, dep := range browserSignalDeps {
		want[dep] = true
	}
	if len(got) != len(browserSignalPackages) || len(got) != len(want) {
		t.Fatalf("browser signal packages %v, want %v", browserSignalPackages, browserSignalDeps)
	}
	for dep := range want {
		if !got[dep] {
			t.Errorf("missing %s", dep)
		}
	}
}

func TestHasBrowserSignals_PinnedDependencySet(t *testing.T) {
	check := func(dep string, dev bool) bool {
		dir := t.TempDir()
		field := "dependencies"
		if dev {
			field = "devDependencies"
		}
		body := `{"` + field + `":{"` + dep + `":"1.0.0"}}`
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return HasBrowserSignals(dir)
	}
	for _, dep := range browserSignalDeps {
		if !check(dep, false) || !check(dep, true) {
			t.Errorf("%s is a browser signal and was not detected", dep)
		}
	}
	// Positive control the other way: UI packages and backends outside the
	// set are not signals here.
	for _, dep := range []string{"express", "@angular/core", "solid-js", "preact", "astro", "react-dom", "lit", "angular"} {
		if check(dep, false) {
			t.Errorf("%s is not in the browser signal set but was detected", dep)
		}
	}
}
