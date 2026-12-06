package setup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The package.json frameworks detectFrameworks names moved to the shared
// web-package registry (pkg/detect). This table was written against the
// code before the move and must keep passing after it.
func TestDetectFrameworks_PinnedPackageNames(t *testing.T) {
	frameworks := func(deps string) []Framework {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"dependencies":{`+deps+`}}`), 0o644))
		return detectFrameworks(dir)
	}
	cases := map[string][]Framework{
		`"next":"14.1.0"`:    {{Name: "Next.js", Version: "14.1.0"}},
		`"express":"4.19.0"`: {{Name: "Express", Version: "4.19.0"}},
		`"nestjs":"10.0.0"`:  {{Name: "NestJS", Version: "10.0.0"}},
		`"angular":"17.0.0"`: {{Name: "Angular", Version: "17.0.0"}},
		`"react":"18.2.0"`:   {{Name: "React", Version: "18.2.0"}},
		`"vue":"3.4.0"`:      {{Name: "Vue", Version: "3.4.0"}},
		// Outside the display set: nothing is named.
		`"@angular/core":"17.0.0"`: nil,
		`"vite":"5.0.0"`:           nil,
		`"solid-js":"1.8.0"`:       nil,
	}
	for deps, want := range cases {
		assert.Equal(t, want, frameworks(deps), deps)
	}
	assert.ElementsMatch(t, []Framework{{Name: "Next.js", Version: "14.1.0"}, {Name: "Express", Version: "4.19.0"},
		{Name: "Angular", Version: "17.0.0"}}, frameworks(`"next":"14.1.0","express":"4.19.0","angular":"17.0.0"`))
}
