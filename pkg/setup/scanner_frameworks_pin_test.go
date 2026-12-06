package setup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	frameworkdetect "github.com/insajin/autopus-adk/pkg/detect"
)

// The package.json frameworks detectFrameworks names moved to the shared
// web-package registry (pkg/detect). These tables were written against the
// code before the move (the set; the old map gave a random order) and must
// keep passing after it.
func TestDetectFrameworks_PinnedPackageNames(t *testing.T) {
	frameworks := func(deps string, files ...string) []Framework {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"dependencies":{`+deps+`}}`), 0o644))
		for _, f := range files {
			require.NoError(t, os.WriteFile(filepath.Join(dir, f), []byte("module.exports = {}\n"), 0o644))
		}
		return detectFrameworks(dir)
	}
	cases := map[string][]Framework{
		`"next":"14.1.0"`:    {{Name: "Next.js", Version: "14.1.0"}},
		`"express":"4.19.0"`: {{Name: "Express", Version: "4.19.0"}},
		`"nestjs":"10.0.0"`:  {{Name: "NestJS", Version: "10.0.0"}},
		`"angular":"17.0.0"`: {{Name: "Angular", Version: "17.0.0"}},
		// Outside the display set: nothing is named.
		`"@angular/core":"17.0.0"`: nil,
		`"vite":"5.0.0"`:           nil,
		`"solid-js":"1.8.0"`:       nil,
	}
	for deps, want := range cases {
		assert.Equal(t, want, frameworks(deps), deps)
	}
	// A config file makes the framework detector answer first, so React and
	// Vue are named by the registry loop (react or vue alone is named by the
	// detector and would not reach it).
	assert.Equal(t, []Framework{{Name: "Next.js", Version: "14.1.0"}, {Name: "React", Version: "18.2.0"}},
		frameworks(`"react":"18.2.0","next":"14.1.0"`, "next.config.js"))
	assert.Equal(t, []Framework{{Name: "Nuxt.js", Version: ""}, {Name: "Vue", Version: "3.4.0"}},
		frameworks(`"vue":"3.4.0"`, "nuxt.config.js"))
	// Registry order now; the old map's order was random.
	assert.Equal(t, []Framework{{Name: "Next.js", Version: "14.1.0"}, {Name: "Angular", Version: "17.0.0"},
		{Name: "Express", Version: "4.19.0"}}, frameworks(`"next":"14.1.0","express":"4.19.0","angular":"17.0.0"`))
}

// The whole display set, so a registry entry gaining or losing a display
// name fails here even where no fixture above reaches it.
func TestDetectFrameworks_DisplaySetIsPinned(t *testing.T) {
	got := map[string]string{}
	for _, p := range frameworkdetect.WebPackagesWhere(func(p frameworkdetect.WebPackage) bool { return p.Display != "" }) {
		got[p.Name] = p.Display
	}
	assert.Equal(t, map[string]string{"react": "React", "vue": "Vue", "next": "Next.js", "express": "Express",
		"nestjs": "NestJS", "angular": "Angular"}, got)
}
