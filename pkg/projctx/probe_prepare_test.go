package projctx

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// execApp is an e2e test that runs the binary CI builds, from E2E_BINARY
// or the repository's bin directory.
const execApp = "func TestApp(t *testing.T) {\n\tbin := os.Getenv(\"E2E_BINARY\")\n\tif bin == \"\" {\n\t\tbin = \"../bin/app\"\n\t}\n" +
	"\tif err := exec.Command(bin).Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"

// e2eRepo is a repository whose CI runs its e2e tests through a Makefile
// target that builds the binary first and hands the tests its path.
func e2eRepo(t *testing.T, binary, test string, extra map[string]string) Store {
	files := map[string]string{
		"go.mod":                   goMod,
		"main.go":                  "package main\nfunc main() {}\n",
		"Makefile":                 "build:\n\tgo build -o bin/app .\n\ntest-e2e: build\n\tE2E_BINARY=" + binary + " go test -count=1 -tags e2e ./e2e/...\n",
		"e2e/e_test.go":            "//go:build e2e\n\npackage e2e\nimport (\"os\";\"os/exec\";\"testing\")\nvar _ = os.Getenv\nvar _ = exec.Command\n" + test,
		".github/workflows/ci.yml": job("      - run: make test-e2e\n"),
	}
	for k, v := range extra {
		files[k] = v
	}
	return gitRepo(t, files)
}

// AC-10 (p4): a test that fails only for lack of the binary CI builds, with
// a preparation that works, is reported as that preparation; probe runs
// no Makefile target.
func TestProbe_CIPreparedTests(t *testing.T) {
	needGo(t)
	s := e2eRepo(t, "$(CURDIR)/bin/app", execApp, nil)
	var progress bytes.Buffer
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 5 * time.Minute, Budget: time.Minute, Env: probeEnv(), Progress: &progress})
	assert.Empty(t, res.FailedSteps())
	assert.NotContains(t, progress.String(), "실행: make", "probe runs no Makefile target")
	assert.NoFileExists(t, s.Root+"/bin/app")
	f := byID(res.Proposals)["ci-prepare-e2e"]
	assert.Contains(t, f.Claim, "`make test-e2e`")
	assert.Contains(t, f.Claim, "make build")
	assert.Equal(t, "Makefile:5 (run by .github/workflows/ci.yml:7)", f.Evidence[0])
	assert.Equal(t, RungEliminate, f.Rung)
}

// AC-11, F2 (p1-p3): another test failing for its own reason, a missing
// testdata file, or a preparation that hands the tests a relative path
// (which fails even after make) stays a failure.
func TestProbe_RealFailuresStayFailures(t *testing.T) {
	needGo(t)
	cases := map[string]Store{
		"p1 another failing test": e2eRepo(t, "$(CURDIR)/bin/app", execApp+"func TestVersion(t *testing.T) { t.Fatal(\"want 2, got 3\") }\n", nil),
		"p2 missing testdata": e2eRepo(t, "$(CURDIR)/bin/app",
			"func TestData(t *testing.T) {\n\tif _, err := os.ReadFile(\"testdata/golden.json\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n", nil),
		"p3 relative binary path": e2eRepo(t, "./bin/app", execApp, nil),
	}
	for name, s := range cases {
		t.Run(name, func(t *testing.T) {
			res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 5 * time.Minute, Budget: time.Minute, Env: probeEnv()})
			assert.Equal(t, []string{"go test -tags e2e"}, res.FailedSteps())
			for _, f := range res.Proposals {
				assert.False(t, strings.HasPrefix(f.ID, "ci-prepare"), f.ID)
			}
		})
	}
}
