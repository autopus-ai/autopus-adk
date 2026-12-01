package projctx

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const skipOnly = "package skippy\nimport (\"os\";\"testing\")\nfunc TestNeeds(t *testing.T) {\n\tif os.Getenv(\"PROBE_DEMO_DSN\") == \"\" {\n\t\tt.Skip(\"PROBE_DEMO_DSN not set\")\n\t}\n}\n"

// probeEnv is this process's environment without the variables the tests
// set themselves; GOFLAGS is dropped so the probe's own flags are tested.
func probeEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GOFLAGS=") && !strings.HasPrefix(kv, "PROBE_DEMO_") {
			env = append(env, kv)
		}
	}
	return env
}

func needGo(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH")
	}
}

func byID(facts []Fact) map[string]Fact {
	out := map[string]Fact{}
	for _, f := range facts {
		out[f.ID] = f
	}
	return out
}

// AC-4, AC-5, C5, C7, C11: probe prints what it runs, reports packages
// whose tests all skip (a table whose cases all skip, a TestMain that runs
// nothing), a package slower than the budget, and the failing step; a
// second run, with the test cache warm, finds the same facts with the same
// claims.
func TestProbe_SkipsSlownessAndFailure(t *testing.T) {
	needGo(t)
	s := gitRepo(t, map[string]string{
		"go.mod":           goMod,
		"skippy/s_test.go": skipOnly,
		"table/t_test.go":  "package table\nimport \"testing\"\nfunc TestTable(t *testing.T) {\n\tfor _, c := range []string{\"a\", \"b\"} {\n\t\tt.Run(c, func(t *testing.T) { t.Skip(\"needs a server\") })\n\t}\n}\n",
		"main/m_test.go":   "package main_test\nimport (\"os\";\"testing\")\nfunc TestMain(m *testing.M) { os.Exit(0) }\nfunc TestReal(t *testing.T) {}\n",
		"slow/s_test.go":   "package slow\nimport (\"testing\";\"time\")\nfunc TestSlow(t *testing.T) { time.Sleep(700 * time.Millisecond) }\n",
		"bad/b_test.go":    "package bad\nimport \"testing\"\nfunc TestBad(t *testing.T) { t.Fatal(\"broken on purpose\") }\n",
	})
	before := tree(t, filepath.Join(s.Root, FactsDir))
	var progress bytes.Buffer
	opts := ProbeOptions{Timeout: 5 * time.Minute, Budget: 500 * time.Millisecond, Env: probeEnv(), Progress: &progress}
	res := Probe(t.Context(), s.Root, opts)
	assert.Contains(t, progress.String(), "실행: go build ./...")
	assert.Contains(t, progress.String(), "실행: go test -json -count=1 -timeout 5m0s ./bad ./main ./skippy ./slow ./table")
	assert.Equal(t, []string{"go test"}, res.FailedSteps())

	facts := byID(res.Proposals)
	skip := facts["probe-all-skip-example-com-m-skippy"]
	assert.Contains(t, strings.Join(skip.Evidence, "\n"), "PROBE_DEMO_DSN not set")
	assert.Equal(t, "skip:example.com/m/skippy", skip.Check)
	assert.Equal(t, ScopeRepo, skip.Scope)
	assert.Contains(t, facts, "probe-all-skip-example-com-m-table", "every subtest skipped")
	assert.Contains(t, facts["probe-all-skip-example-com-m-main"].Claim, "TestMain exits")
	slow := facts["probe-slow-example-com-m-slow"]
	assert.Contains(t, slow.Claim, "than the 500ms Stop-hook verify budget")
	assert.NotContains(t, slow.Claim, "ms under", "the measurement stays out of the claim")
	assert.Contains(t, slow.Evidence[0], "measured")
	assert.Equal(t, before, tree(t, filepath.Join(s.Root, FactsDir)))

	again := byID(Probe(t.Context(), s.Root, opts).Proposals)
	for _, id := range []string{"probe-all-skip-example-com-m-skippy", "probe-all-skip-example-com-m-table", "probe-slow-example-com-m-slow"} {
		assert.Equal(t, facts[id].Claim, again[id].Claim, "uncached second run: %s", id)
	}

	ok, detail := RunCheck(t.Context(), s.Root, skip, probeEnv())
	assert.True(t, ok, detail)
	ok, _ = RunCheck(t.Context(), s.Root, skip, append(probeEnv(), "PROBE_DEMO_DSN=x"))
	assert.False(t, ok, "with the variable set the tests run: the fact no longer holds")
}

// LEAD-2, LEAD-3: a module below the root is probed in its own directory,
// and the tests CI builds with a tag are run with it.
func TestProbe_NestedModuleAndCITags(t *testing.T) {
	needGo(t)
	tagged := "//go:build integration\n\n" + strings.Replace(skipOnly, "package skippy", "package store", 1)
	s := gitRepo(t, map[string]string{
		"go.work":                  "go 1.22\n\nuse ./backend\n",
		"backend/go.mod":           "module example.com/backend\n\ngo 1.22\n",
		"backend/store/s_test.go":  tagged,
		"backend/store/u_test.go":  "//go:build !integration\n\npackage store\nimport \"testing\"\nfunc TestUnit(t *testing.T) {}\n",
		".github/workflows/ci.yml": workflow("  t:\n    runs-on: ubuntu-latest\n    defaults:\n      run:\n        working-directory: backend\n    steps:\n      - run: go test -tags integration ./...\n"),
	})
	var progress bytes.Buffer
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 5 * time.Minute, Budget: time.Minute, Env: probeEnv(), Progress: &progress})
	assert.Empty(t, res.Notes)
	assert.Contains(t, progress.String(), "-tags integration ./store (in backend)")
	f := byID(res.Proposals)["probe-all-skip-example-com-backend-store-integration"]
	assert.Contains(t, f.Claim, "`go test -tags integration` reports example.com/backend/store ok")
	assert.Equal(t, "skip:example.com/backend/store -tags integration in backend", f.Check)
	ok, detail := RunCheck(t.Context(), s.Root, f, probeEnv())
	assert.True(t, ok, detail)
}

// AC-5, C4, LEAD-1: a run cut off by the time limit, or stopped by the
// caller, still reports what it saw, and the step's process group is gone;
// a package still running past the budget is reported over budget.
func TestProbe_StopKeepsObservations(t *testing.T) {
	needGo(t)
	s := gitRepo(t, map[string]string{
		"go.mod":            goMod,
		"skippy/s_test.go":  skipOnly,
		"hangq7z/h_test.go": "package hangq7z\nimport (\"testing\";\"time\")\nfunc TestHang(t *testing.T) { time.Sleep(10 * time.Minute) }\n",
	})
	build := exec.Command("go", "test", "-count=1", "-run", "^$", "./...")
	build.Dir = s.Root
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))

	start := time.Now()
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 8 * time.Second, Budget: 2 * time.Second, Env: probeEnv()})
	assert.Less(t, time.Since(start), 40*time.Second)
	assert.True(t, res.TimedOut)
	facts := byID(res.Proposals)
	assert.Contains(t, facts, "probe-all-skip-example-com-m-skippy", "the package that finished before the limit is still reported")
	assert.Contains(t, facts["probe-slow-example-com-m-hangq7z"].Evidence[0], "still running")
	if psOut, err := exec.Command("pgrep", "-x", "hangq7z.test").Output(); err == nil {
		t.Errorf("test binaries outlived the time limit: %s", psOut)
	}

	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(4*time.Second, cancel)
	start = time.Now()
	res = Probe(ctx, s.Root, ProbeOptions{Timeout: time.Minute, Budget: time.Minute, Env: probeEnv()})
	assert.Less(t, time.Since(start), 30*time.Second)
	assert.True(t, res.Interrupted)
	if psOut, err := exec.Command("pgrep", "-x", "hangq7z.test").Output(); err == nil {
		t.Errorf("test binaries outlived the stop: %s", psOut)
	}
}

// C13: a step whose dependencies are missing is the machine's problem,
// reported as an environment fact, not a failed verification.
func TestProbe_MissingDependenciesAreEnvironment(t *testing.T) {
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("npm is not on PATH")
	}
	s := gitRepo(t, map[string]string{"package.json": `{"scripts": {"test": "node -e 0"}}`, "src/a.js": "1\n"})
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: time.Minute, Budget: time.Minute, Env: probeEnv()})
	assert.Empty(t, res.FailedSteps())
	f := byID(res.Proposals)["probe-env-cannot-run-npm-run-test"]
	assert.Contains(t, f.Claim, "npm ci")
	assert.Equal(t, ScopeMachine, f.Scope)
}

func TestToolAndAmbientFacts(t *testing.T) {
	root := writeRepo(t, map[string]string{
		".autopus/claude-code-manifest.json": `{"generator": "2.3.0"}`,
		"autopus.yaml":                       "mode: full\nnot_a_key_anyone_knows: 1\n",
	})
	facts := toolFacts(root, "2.1.0")
	assert.Equal(t, []string{"probe-tool-auto-older", "probe-tool-auto-config"}, ids(facts))
	for _, f := range facts {
		assert.Equal(t, ScopeMachine, Classify(f, nil))
	}
	assert.Empty(t, toolFacts(root, "dev"))

	env := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=x", "GIT_CONFIG_VALUE_0=secret", "GOWORK=off", "MY_TEST_VAR=1", "HOME=/h"}
	goenv := map[string]string{"GOTMPDIR": "/nonexistent-tmp", "GOEXPERIMENT": "rangefunc"}
	got := ambientFacts(env, goenv, map[string][]string{"MY_TEST_VAR": {"./a"}, "NOT_SET_HERE": {"./b"}})
	assert.Equal(t, []string{"probe-env-git", "probe-env-goexperiment", "probe-env-my-test-var"}, ids(got))
	assert.Contains(t, byID(got)["probe-env-goexperiment"].Claim, "go env -w")
	for _, f := range got {
		assert.NotContains(t, strings.Join(f.Evidence, " "), "secret", "values of git and test variables are not recorded")
	}
}

// C9: this machine's paths in a step's command are rewritten, and a skip
// line naming the temporary directory makes the fact the machine's.
func TestProbe_LocalPaths(t *testing.T) {
	root := "/work/repo"
	exe, err := os.Executable()
	require.NoError(t, err)
	assert.Equal(t, filepath.Base(exe)+" qa exec --project-dir .", localize(exe+" qa exec --project-dir /work/repo", root))
	f := Fact{Claim: "x", Evidence: []string{"output: open " + filepath.Join(os.TempDir(), "x") + ": denied"}}
	assert.Equal(t, ScopeMachine, Classify(f, MachinePaths(root)))
}
