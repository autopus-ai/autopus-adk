//go:build e2e

package e2e

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/insajin/autopus-adk/internal/goldenfile"
)

// updateGolden refreshes golden files on this run. Deprecated: use
// UPDATE_GOLDEN=1 (goldenfile.Env), which records every golden in the
// repository; this flag is kept as an alias.
// Use: UPDATE_GOLDEN=1 go test -tags e2e -run TestGolden ./e2e/...
var updateGolden = flag.Bool("update", false, "deprecated alias of UPDATE_GOLDEN=1: update golden files")

// TestGolden validates CLI output against golden files stored in testdata/.
func TestGolden(t *testing.T) {
	t.Parallel()

	bin := buildBinary(t)

	cases := []struct {
		name   string
		args   []string
		golden string
	}{
		{
			name:   "version output",
			args:   []string{"version"},
			golden: "version_output.golden",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := runBinary(t, bin, tc.args...)
			got := normalizeGoldenOutput(tc.golden, r.Stdout+r.Stderr)

			compareGolden(t, filepath.Join("testdata", tc.golden), got)
		})
	}
}

func normalizeGoldenOutput(name, got string) string {
	if name != "version_output.golden" {
		return got
	}

	versionLineRe := regexp.MustCompile(`(?m)^   .+$`)
	summaryLineRe := regexp.MustCompile(`(?m)^auto .+$`)
	pathLineRe := regexp.MustCompile(`(?m)^path: .+$`)
	invokedViaLineRe := regexp.MustCompile(`(?m)^invoked via: .+\n?`)

	got = versionLineRe.ReplaceAllString(got, "   <version>")
	got = summaryLineRe.ReplaceAllString(got, "auto <version> (commit: <commit>, built: <date>)")
	got = pathLineRe.ReplaceAllString(got, "path: <binary>")
	got = invokedViaLineRe.ReplaceAllString(got, "")
	return got
}

// compareGolden compares got with the golden file at goldenPath and records
// it under UPDATE_GOLDEN=1 or -update. A golden not recorded yet skips the
// comparison.
func compareGolden(t *testing.T, goldenPath, got string) {
	t.Helper()
	if _, err := os.Stat(goldenPath); os.IsNotExist(err) && !goldenfile.Updating(t, *updateGolden) {
		t.Skipf("golden file missing: %s (record it with %s=1)", goldenPath, goldenfile.Env)
		return
	}
	goldenfile.Assert(t, goldenPath, []byte(got), *updateGolden)
}
