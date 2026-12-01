package projctx

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// e2eRepo is a repository whose CI runs its e2e tests through a Makefile
// target that builds the binary first and points the tests at it.
func e2eRepo(t *testing.T, test string) Store {
	return gitRepo(t, map[string]string{
		"go.mod":                   goMod,
		"main.go":                  "package main\nfunc main() {}\n",
		"Makefile":                 "build:\n\tgo build -o bin/app .\n\ntest-e2e: build\n\tE2E_BINARY=./bin/app go test -count=1 -tags e2e ./e2e/...\n",
		"e2e/e_test.go":            "//go:build e2e\n\npackage e2e\nimport (\"os\";\"os/exec\";\"testing\")\n" + test,
		".github/workflows/ci.yml": job("      - run: make test-e2e\n"),
	})
}

// AC-10: a test that fails only for lack of CI's preparation is reported as
// that preparation, not as a failure; probe runs no Makefile target.
func TestProbe_CIPreparedTests(t *testing.T) {
	needGo(t)
	s := e2eRepo(t, "func TestApp(t *testing.T) {\n\tbin := os.Getenv(\"E2E_BINARY\")\n\tif bin == \"\" {\n\t\tbin = \"../bin/app\"\n\t}\n"+
		"\tif err := exec.Command(bin).Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n")
	var progress bytes.Buffer
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 5 * time.Minute, Budget: time.Minute, Env: probeEnv(), Progress: &progress})
	assert.Empty(t, res.FailedSteps())
	assert.NotContains(t, progress.String(), "실행: make", "probe runs no Makefile target")
	assert.NoFileExists(t, s.Root+"/bin/app")
	f := byID(res.Proposals)["ci-prepare-e2e"]
	assert.Contains(t, f.Claim, "`make test-e2e`")
	assert.Contains(t, f.Claim, "make build")
	assert.Contains(t, f.Claim, "E2E_BINARY")
	assert.Equal(t, "Makefile:5 (run by .github/workflows/ci.yml:7)", f.Evidence[0])
	assert.Equal(t, RungEliminate, f.Rung)
}

// AC-11: a test that fails for its own reason stays a failure.
func TestProbe_RealFailureStaysAFailure(t *testing.T) {
	needGo(t)
	s := e2eRepo(t, "var _ = exec.Command\nvar _ = os.Getenv\nfunc TestApp(t *testing.T) { t.Fatal(\"want 2, got 3\") }\n")
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 5 * time.Minute, Budget: time.Minute, Env: probeEnv()})
	assert.Equal(t, []string{"go test -tags e2e"}, res.FailedSteps())
	for _, f := range res.Proposals {
		assert.False(t, strings.HasPrefix(f.ID, "ci-prepare"), f.ID)
	}
}
