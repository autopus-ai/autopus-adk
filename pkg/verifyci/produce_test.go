package verifyci

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/verifygate"
	"github.com/stretchr/testify/require"
)

func producerCheckout(t *testing.T) (string, GoTestReceipt) {
	t.Helper()
	local, err := exec.Command("git", "rev-parse", "--local-env-vars").Output()
	require.NoError(t, err)
	for _, name := range strings.Fields(string(local)) {
		t.Setenv(name, "")
		require.NoError(t, os.Unsetenv(name))
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", "-timeout=1m")
	t.Setenv("GITHUB_REPOSITORY", "acme/example")
	t.Setenv("GITHUB_RUN_ID", "123")
	t.Setenv("GITHUB_RUN_ATTEMPT", "2")
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
		return strings.TrimSpace(string(out))
	}
	for path, body := range map[string]string{
		"go.mod":     "module example.com/ci\n\ngo 1.26\n",
		".gitignore": "*.ignored\n",
		"ok/a_test.go": `package ok
import ("testing";"os")
func TestFirst(t *testing.T){t.Attr("suite","smoke");t.Parallel()}
func TestSecond(t *testing.T){
 switch os.Getenv("FIXTURE_MODE") {
 case "fail": t.Fatal("unfiltered test failed")
 case "mutate":
    f,err:=os.CreateTemp(".", "changed")
    if err!=nil {t.Fatal(err)}
    if err=f.Close();err!=nil{t.Fatal(err)}
 }
}
`,
		"some/a_test.go": `package some
import "testing"
func TestOK(t *testing.T){}
func TestSuite(t *testing.T){t.Run("optional",func(t *testing.T){ t.Skip("not supported") })}
`,
		"empty/a.go":        "package empty\n",
		"none/none_test.go": "package none\n",
	} {
		require.NoError(t, harnessfb.WriteFile(root, path, []byte(body)))
	}
	git("init", "-q")
	git("add", ".")
	git("-c", "user.name=CI", "-c", "user.email=ci@example.com", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "commit", "-qm", "fixture")
	sha := git("rev-parse", "HEAD")
	t.Setenv("GITHUB_SHA", sha)
	t.Setenv("FIXTURE_MODE", "")
	return root, GoTestReceipt{Schema: "autopus.stop-go.v1", Repository: "acme/example", SHA: sha, Tree: git("rev-parse", "HEAD^{tree}"), Environment: verifygate.EnvDigest(t.Context(), root), RunID: 123, Attempt: 2, Packages: []string{"example.com/ci/ok"}}
}

func TestProduceWholePackagesOnly(t *testing.T) {
	root, want := producerCheckout(t)
	var diag bytes.Buffer
	got, err := Produce(t.Context(), root, nil, &diag)
	require.NoError(t, err, "%s", diag.String())
	require.Equal(t, want, got, "skipped or empty packages must never count")
	got, err = Produce(t.Context(), root, []string{"./some/..."}, &diag)
	require.NoError(t, err)
	require.Equal(t, []string{}, got.Packages)
	t.Setenv("FIXTURE_MODE", "fail")
	got, err = Produce(t.Context(), root, []string{"./ok"}, &diag)
	require.Error(t, err)
	require.Equal(t, GoTestReceipt{}, got)
	require.Contains(t, diag.String(), "unfiltered test failed")
	t.Setenv("FIXTURE_MODE", "mutate")
	_, err = Produce(t.Context(), root, []string{"./ok"}, io.Discard)
	require.ErrorContains(t, err, "clean")
}

func TestProduceRejectsFiltersAndUnboundCheckouts(t *testing.T) {
	root, _ := producerCheckout(t)
	for _, p := range []string{"-run", "-skip=TestB", "-args", "./../other", "./ok/f.go", "./.../other", "/tmp/a", "./ok -short"} {
		_, err := Produce(t.Context(), root, []string{p}, io.Discard)
		require.ErrorContains(t, err, "pattern", p)
	}
	for key, value := range map[string]string{"GITHUB_SHA": strings.Repeat("0", 40), "GITHUB_RUN_ATTEMPT": "0", "GITHUB_REPOSITORY": "other", "GITHUB_RUN_ID": "-1", "GOFLAGS": "-run=TestFirst"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			_, err := Produce(t.Context(), root, nil, io.Discard)
			require.ErrorContains(t, err, key)
		})
	}
	require.NoError(t, harnessfb.WriteFile(root, "changed.ignored", []byte("untracked")))
	_, err := Produce(t.Context(), root, nil, io.Discard)
	require.ErrorContains(t, err, "clean")
}

// Git status alone can hide a different test body in the checkout.
func TestProduceRejectsHiddenLocalEdits(t *testing.T) {
	for _, mode := range []string{"--assume-unchanged", "--skip-worktree"} {
		t.Run(mode, func(t *testing.T) {
			root, _ := producerCheckout(t)
			cmd := exec.Command("git", "update-index", mode, "ok/a_test.go")
			cmd.Dir = root
			require.NoError(t, cmd.Run())
			require.NoError(t, harnessfb.WriteFile(root, "ok/a_test.go", []byte("package ok\nimport \"testing\"\nfunc TestFake(t *testing.T) {}\n")))
			_, err := Produce(t.Context(), root, nil, io.Discard)
			require.ErrorContains(t, err, "index")
		})
	}
}

func TestProduceRejectsAmbientOverrides(t *testing.T) {
	root, _ := producerCheckout(t)
	work := t.TempDir()
	require.NoError(t, harnessfb.WriteFile(work, "go.work", []byte("go 1.26\nuse "+filepath.ToSlash(root)+"\n")))
	t.Setenv("GOWORK", filepath.Join(work, "go.work"))
	_, err := Produce(t.Context(), root, nil, io.Discard)
	require.ErrorContains(t, err, "GOWORK")
	t.Setenv("GOWORK", "off")
	t.Setenv("GIT_INDEX_FILE", filepath.Join(root, ".git", "index"))
	_, err = Produce(t.Context(), root, nil, io.Discard)
	require.ErrorContains(t, err, "GIT_INDEX_FILE")
}
