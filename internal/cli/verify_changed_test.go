package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVerifyChangedReuseAndInvalidation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("GOWORK", "off")
	cmd := exec.Command("git", "init", "-q", dir)
	require.NoError(t, cmd.Run())
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0600))
	}
	write("go.mod", "module changed\n\ngo 1.22\n")
	write("value.go", "package changed\nconst Value = 2")
	write("value_test.go", "package changed\nimport \"testing\"\nfunc TestValue(t *testing.T){if Value!=2{t.Fatal(Value)}}")
	check := func(extra ...string) (string, error) {
		var out bytes.Buffer
		c := newVerifyCmd()
		c.SetOut(&out)
		c.SilenceErrors = true
		c.SetArgs(append([]string{"--dir", dir, "--changed"}, extra...))
		err := c.Execute()
		return out.String(), err
	}
	out, err := check("--explain")
	require.NoError(t, err)
	require.Contains(t, out, "PLAN")
	for _, expect := range []string{"RUN", "REUSE"} {
		out, err = check()
		require.NoError(t, err, out)
		require.Contains(t, out, expect)
	}
	t.Setenv("APP_ENV", "test")
	out, err = check()
	require.NoError(t, err, out)
	require.Contains(t, out, "environment")
	out, err = check("--explain", "--force")
	require.NoError(t, err, out)
	require.Contains(t, out, "RUN")
	require.Contains(t, out, "forced")
	write("value.go", "package changed\nconst Value = 3")
	out, err = check()
	require.Error(t, err, out)
	require.Contains(t, out, "RUN")
}

func TestImpactCommandDetectsContracts(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", root).Run())
	require.NoError(t, os.WriteFile(filepath.Join(root, "openapi.yaml"), []byte("paths:\n  /users/{id}:\n    get: {}"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "migration.sql"), []byte("CREATE TABLE users (id int)"), 0600))
	var out bytes.Buffer
	c := newImpactCmd()
	c.SetArgs([]string{"--dir", root, "--json"})
	c.SetOut(&out)
	require.NoError(t, c.Execute())
	require.True(t, json.Valid(out.Bytes()))
	require.Contains(t, out.String(), "/users/{id}")
	require.Contains(t, out.String(), "\"users\"")
}

func TestVerifyChangedCacheRefusesLinkAndNonOwnedEvidence(t *testing.T) {
	parent := t.TempDir()
	outside := t.TempDir()
	dir := filepath.Join(parent, "state", "cache")
	if err := os.Symlink(outside, filepath.Dir(dir)); err != nil {
		t.Skip(err)
	}
	c := changedCache{dir: dir, name: "test.json"}
	e := changedEvidence{Schema: changedEvidenceVersion}
	require.Error(t, c.write(e))
	require.NoDirExists(t, filepath.Join(outside, "cache"))
	c.dir = outside
	require.NoError(t, c.write(e))
	c.name = "user.json"
	user := filepath.Join(outside, c.name)
	require.NoError(t, os.WriteFile(user, []byte("notes"), 0600))
	require.Error(t, c.write(e))
	c.name = "link.json"
	require.NoError(t, os.Symlink(user, filepath.Join(outside, c.name)))
	require.Error(t, c.write(e))
	data, err := os.ReadFile(user)
	require.NoError(t, err)
	require.Equal(t, "notes", string(data))
}

func TestVerifyChangedRunsIgnoredNodeDependencies(t *testing.T) {
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("npm required")
	}
	root := t.TempDir()
	t.Setenv("npm_config_offline", "true")
	t.Setenv("npm_config_update_notifier", "false")
	require.NoError(t, exec.Command("git", "init", "-q", root).Run())
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(body), 0600))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(root, "node_modules", "dep"), 0700))
	write(".gitignore", "node_modules/\n")
	write("package.json", `{"scripts":{"test":"node check.js"}}`)
	write("check.js", "process.exit(require('dep'));")
	run := func() (string, error) {
		var out bytes.Buffer
		c := newVerifyCmd()
		c.SetOut(&out)
		c.SilenceErrors = true
		c.SetArgs([]string{"--changed", "--dir", root})
		err := c.Execute()
		return out.String(), err
	}
	write("node_modules/dep/index.js", "module.exports=0")
	out, err := run()
	require.NoError(t, err, out)
	require.Contains(t, out, "PASS")
	write("node_modules/dep/index.js", "module.exports=1")
	out, err = run()
	require.Error(t, err, out)
	require.Contains(t, out, "RUN")
}

func TestVerifyChangedFeedback(t *testing.T) {
	dir := newStopRepo(t, "package stopgate\nfunc Add(a,b int) int{return a-b}\n")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("GOWORK", "off")
	t.Chdir(dir)
	verify := func() (string, error) {
		_, err := runAuto(t, "verify", "--changed", "--force")
		out, readErr := runAuto(t, "harness", "feedback", "--json")
		require.NoError(t, readErr)
		return out, err
	}
	out, err := verify()
	require.Error(t, err)
	require.Contains(t, out, "\"changed_verification\": \"fail\"")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "add.go"), []byte("package stopgate\nfunc Add(a,b int)int{return b+a}\n"), 0644))
	out, err = runAuto(t, "harness", "feedback", "--json")
	require.NoError(t, err)
	require.Contains(t, out, "\"changed_verification\": \"stale\"")
	out, err = verify()
	require.NoError(t, err)
	require.Contains(t, out, "\"changed_verification\": \"pass\"")
}
