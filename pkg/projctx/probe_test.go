package projctx

import (
	"bytes"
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

func probeEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GOFLAGS=") && !strings.HasPrefix(kv, "PROBE_DEMO_") {
			env = append(env, kv)
		}
	}
	return env
}

// AC-4, AC-5: probe prints the commands it runs, and reports a package
// whose tests all skip, a package slower than the budget, and the failing
// step, with the observed evidence.
func TestProbe_SkipsSlownessAndFailure(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH")
	}
	s := gitRepo(t, map[string]string{
		"go.mod":           goMod,
		"skippy/s_test.go": skipOnly,
		"slow/s_test.go":   "package slow\nimport (\"testing\";\"time\")\nfunc TestSlow(t *testing.T) { time.Sleep(700 * time.Millisecond) }\n",
		"bad/b_test.go":    "package bad\nimport \"testing\"\nfunc TestBad(t *testing.T) { t.Fatal(\"broken on purpose\") }\n",
	})
	before := tree(t, filepath.Join(s.Root, FactsDir))
	var progress bytes.Buffer
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 5 * time.Minute, Budget: 500 * time.Millisecond,
		Env: append(probeEnv(), "GOFLAGS=-count=1"), Progress: &progress})
	assert.Contains(t, progress.String(), "실행: go build ./...")
	assert.Contains(t, progress.String(), "실행: go test -json ./bad ./skippy ./slow")
	assert.Equal(t, []string{"go test"}, res.FailedSteps())

	byID := map[string]Fact{}
	for _, f := range res.Proposals {
		byID[f.ID] = f
	}
	skip := byID["probe-all-skip-example-com-m-skippy"]
	assert.Contains(t, strings.Join(skip.Evidence, "\n"), "PROBE_DEMO_DSN not set")
	assert.Equal(t, "skip:example.com/m/skippy", skip.Check)
	slow := byID["probe-slow-example-com-m-slow"]
	assert.Contains(t, slow.Claim, "over the 500ms Stop-hook verify budget")
	assert.Contains(t, slow.Evidence[0], "measured")
	env := byID["probe-env-goflags"]
	assert.Equal(t, ScopeMachine, env.Scope, "the shell's environment is this machine's")
	assert.Equal(t, ScopeRepo, skip.Scope)
	assert.Equal(t, before, tree(t, filepath.Join(s.Root, FactsDir)))

	ok, detail := RunCheck(t.Context(), s.Root, skip, probeEnv())
	assert.True(t, ok, detail)
	ok, _ = RunCheck(t.Context(), s.Root, skip, append(probeEnv(), "PROBE_DEMO_DSN=x"))
	assert.False(t, ok, "with the variable set the tests run: the fact no longer holds")
}

// AC-5: a run cut off by the time limit still reports what it saw, and the
// step's whole process group is gone.
func TestProbe_TimeoutKeepsObservations(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH")
	}
	s := gitRepo(t, map[string]string{
		"go.mod":           goMod,
		"skippy/s_test.go": skipOnly,
		"hang/h_test.go":   "package hang\nimport (\"testing\";\"time\")\nfunc TestHang(t *testing.T) { time.Sleep(10 * time.Minute) }\n",
	})
	// Build the test binaries first so the limit is spent running them.
	build := exec.Command("go", "test", "-count=1", "-run", "^$", "./...")
	build.Dir = s.Root
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))
	start := time.Now()
	res := Probe(t.Context(), s.Root, ProbeOptions{Timeout: 8 * time.Second, Budget: time.Minute, Env: probeEnv()})
	assert.Less(t, time.Since(start), 40*time.Second)
	assert.True(t, res.TimedOut)
	var sawSkip bool
	for _, f := range res.Proposals {
		sawSkip = sawSkip || f.ID == "probe-all-skip-example-com-m-skippy"
	}
	assert.True(t, sawSkip, "the package that finished before the limit is still reported")
}

func TestToolAndAmbientFacts(t *testing.T) {
	root := writeRepo(t, map[string]string{
		".autopus/claude-code-manifest.json": `{"generator": "2.3.0"}`,
		"autopus.yaml":                       "mode: full\nnot_a_key_anyone_knows: 1\n",
	})
	facts := toolFacts(root, "2.1.0")
	assert.Equal(t, []string{"probe-tool-auto-older", "probe-tool-auto-config"}, ids(facts))
	for _, f := range facts {
		assert.Equal(t, ScopeMachine, Classify(f, ""))
	}
	assert.Empty(t, toolFacts(root, "dev"))

	env := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=x", "GIT_CONFIG_VALUE_0=secret", "GOWORK=off", "MY_TEST_VAR=1", "HOME=/h"}
	got := ambientFacts(env, map[string][]string{"MY_TEST_VAR": {"./a"}, "NOT_SET_HERE": {"./b"}})
	assert.Equal(t, []string{"probe-env-git", "probe-env-my-test-var"}, ids(got))
	for _, f := range got {
		assert.NotContains(t, strings.Join(f.Evidence, " "), "secret", "values of git and test variables are not recorded")
	}
}
