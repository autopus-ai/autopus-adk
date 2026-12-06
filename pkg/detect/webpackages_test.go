package detect

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWebPackages_NamesAreUniqueAndEveryEntryHasARole(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range WebPackages {
		assert.False(t, seen[p.Name], "duplicate %s", p.Name)
		seen[p.Name] = true
		assert.True(t, p.Display != "" || p.RendersUI || p.TestRunner || p.Bundler || p.BrowserSignal || p.Backend,
			"%s has no attribute, so no caller uses it", p.Name)
	}
}

func TestWebPackageNames_FiltersInRegistryOrder(t *testing.T) {
	got := WebPackageNames(func(p WebPackage) bool { return p.TestRunner })
	assert.Equal(t, []string{"@playwright/test", "playwright"}, got)
	assert.Empty(t, WebPackageNames(func(WebPackage) bool { return false }))
	assert.Len(t, WebPackageNames(func(WebPackage) bool { return true }), len(WebPackages), "positive control")
}
