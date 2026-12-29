package verifygate

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedMixedCannotBorrowGoPass(t *testing.T) {
	root := redRepo(t, map[string]string{
		"go.mod": redModule, "add.go": redAddFix,
		"package.json":          `{"scripts":{"typecheck":"tsc"}}`,
		"pnpm-workspace.yaml":   "packages: ['apps/*']\n",
		"apps/web/package.json": `{"name":"web"}`,
		"apps/web/page.ts":      "export const amount=10",
	}, map[string]string{"add_test.go": redTestWeak, "apps/web/page.ts": "export const amount=21", "apps/web/a.test.ts": "import './page'"})
	result := checkRed(t, root)
	require.Equal(t, RedUnavailable, result.Verdict, "no evidence for Vitest")
	require.Contains(t, result.Detail, "apps/web/a.test.ts")
	require.Contains(t, result.Detail, "Go")
}

func TestPlanWorkspaceRunsOwnerOnce(t *testing.T) {
	onPath(t, "pnpm")
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"package.json":            `{"scripts":{"typecheck":"tsc"}}`,
		"pnpm-workspace.yaml":     "packages: ['apps/*']\n",
		"apps/web/package.json":   `{"scripts":{"test":"vitest run"}}`,
		"apps/other/package.json": `{"scripts":{"test":"vitest run"}}`,
	})
	steps := Plan(root, []string{"apps/web/page.ts", "apps/web/a.test.ts", "apps/web/b.test.ts"})
	require.Len(t, steps, 2, "root typecheck and the one affected package")
	require.Equal(t, []string{"pnpm", "run", "typecheck"}, steps[0].Argv)
	require.Equal(t, filepath.Join(root, "apps", "web"), steps[1].Dir)
	require.Equal(t, []string{"pnpm", "run", "test"}, steps[1].Argv)
}

func TestVitestFileEvidence(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	files := []string{"web/a.test.ts", "web/b.test.ts"}
	for _, tc := range []struct {
		name, status, message string
		exit                  int
		want                  RedVerdict
	}{
		{"already passes", "passed", "", 0, RedPassesBefore},
		{"amount mismatch", "failed", "AssertionError: expected 10 to be 21", 1, RedProven},
		{"missing amount", "failed", "TestingLibraryElementError: Unable to find an element", 1, RedProven},
		{"runner failed", "passed", "", 1, RedUnavailable},
		{"fixture error", "failed", "TypeError: invalid setup", 1, RedUnavailable},
		{"nested error", "failed", "Error: importing AssertionError: bad configuration", 1, RedUnavailable},
		{"skipped", "pending", "", 0, RedUnavailable},
		{"missing file", "absent", "", 0, RedUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := func(file, status, message string) string {
				return fmt.Sprintf(`{"name":%q,"assertionResults":[{"status":%q,"failureMessages":[%q]}]}`, filepath.Join(root, file), status, message)
			}
			results := entry(files[0], "passed", "")
			if tc.status != "absent" {
				results += "," + entry(files[1], tc.status, tc.message)
			}
			report := fmt.Sprintf(`{"success":%t,"testResults":[%s]}`, tc.exit == 0, results)
			got, detail := vitestEvidence(root, files, Captured{Output: []byte(report), Exit: tc.exit})
			require.Equal(t, tc.want, got, detail)
		})
	}
}

// A failing afterAll hook can coexist with a real assertion failure.
// The exit code alone cannot prove that the suite completed reliably.
func TestVitestSuiteErrorWithAssertion(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	report := fmt.Sprintf(`{"success":false,"testResults":[{"name":%q,"status":"failed","message":"afterAll: missing fixture","assertionResults":[{"status":"failed","failureMessages":["AssertionError: expected 10 to be 21"]}]}]}`, filepath.Join(root, "a.test.ts"))
	got, _ := vitestEvidence(root, []string{"a.test.ts"}, Captured{Exit: 1, Output: []byte(report)})
	require.Equal(t, RedUnavailable, got)
}

func TestWeakTargetDoesNotMakeAnotherRunnerReviewable(t *testing.T) {
	root := redRepo(t, map[string]string{
		"go.mod": redModule, "add.go": redAddFix,
		"package.json": `{"scripts":{"typecheck":"tsc"}}`,
		"page.ts":      "export const amount=10",
	}, map[string]string{"add.go": redAddBase, "add_test.go": redTestWeak, "page.ts": "export const amount=21", "a.test.ts": "import './page'"})
	result := checkRed(t, root)
	require.Equal(t, RedPassesBefore, result.Verdict)
	require.Contains(t, result.Detail, "no test script")
	require.False(t, result.Reviewable)
}
