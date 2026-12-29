package verifygate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const preparedVitest = "npm run astryx:patch && NODE_OPTIONS='--no-deprecation --no-experimental-webstorage' vitest run"

func TestVitestFinalCommand(t *testing.T) {
	for _, s := range []string{"vitest", "./node_modules/.bin/vitest run --config vite.config.ts", preparedVitest, "npm run first&&npm run setup && CI=1 vitest --run"} {
		_, ok := vitestCommand(s)
		require.True(t, ok, s)
	}
	for _, s := range []string{"", "npm run test", "npm run setup ; vitest run", "npm run setup || vitest run", "npm run setup | vitest run", "vitest run && echo ok", "vitest run &", "vitest run # hidden", "vitest run\necho later", "npm run patch && echo vitest run", "vitest run | tee file", "vitest run --outputFile=ignored", "NODE_OPTIONS='bad vitest run", "vitest run $(echo hidden)"} {
		_, ok := vitestCommand(s)
		require.False(t, ok, s)
	}
}

func TestVitestDOMFailureNeedsMatcherEvidence(t *testing.T) {
	for _, m := range []string{
		"Error: expect(element).toHaveAccessibleName()\n\nExpected element to have accessible name:\n  Profile\nReceived:\n  Profile, update available",
		"Error: \x1b[2mexpect(\x1b[31melement\x1b[2m).not.toHaveTextContent()\x1b[22m\n\nExpected element not to have text content:\n  missing\nReceived:\n  present",
	} {
		require.True(t, vitestAssertion(m), m)
	}
	for _, m := range []string{"Error: expect(element).toHaveAccessibleName()", "Error: expect(element).toHaveAccessibleName()\n\nreceived value must be an HTMLElement", "Error: expect(element).toCrash()\n\nExpected element to crash:\n x\nReceived:\n  y", "Error: setup failed: expect(element).toHaveAccessibleName()", "TypeError: Cannot read properties of undefined"} {
		require.False(t, vitestAssertion(m), m)
	}
}

func TestPreparedVitestKeepsDependenciesPrivate(t *testing.T) {
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("npm required")
	}
	root := t.TempDir()
	scratch := t.TempDir()
	pkg := `{"scripts":{"test":"npm run setup && vitest run","setup":"node prepare.cjs"}}`
	writeFiles(t, root, map[string]string{"node_modules/example/state": "original"})
	writeFiles(t, scratch, map[string]string{"package.json": pkg, "prepare.cjs": `require("node:fs").writeFileSync("node_modules/example/state","patched");console.log('{"success":true,"testResults":[]}');process.exitCode=1`})
	require.NoError(t, prepareNodeModules(t.Context(), root, scratch, []string{"sample.test.js"}))
	g := redTarget{language: "web", owner: ".", tests: []string{"sample.test.js"}}
	got, _, _ := g.vitest(context.Background(), nodeProjectAt(scratch), time.Minute)
	require.Equal(t, RedUnavailable, got)
	for dir, want := range map[string]string{root: "original", scratch: "patched"} {
		b, err := os.ReadFile(filepath.Join(dir, "node_modules/example/state"))
		require.NoError(t, err)
		require.Equal(t, want, string(b))
	}
}

func TestVitestDependencyLinks(t *testing.T) {
	root := t.TempDir()
	scratch := t.TempDir()
	writeFiles(t, root, map[string]string{"node_modules/tool/bin": "ok"})
	writeFiles(t, scratch, map[string]string{"package.json": `{"scripts":{"test":"npm run prep && vitest run"}}`})
	link := filepath.Join(root, "node_modules/tool/link")
	if err := os.Symlink("bin", link); err != nil {
		t.Skip("symlinks unavailable")
	}
	require.NoError(t, prepareNodeModules(t.Context(), root, scratch, []string{"a.test.ts"}))
	data, err := os.ReadFile(filepath.Join(scratch, "node_modules/tool/link"))
	require.NoError(t, err)
	require.Equal(t, "ok", string(data))
	require.NoError(t, os.Symlink("../../../outside", link+"2"))
	other := t.TempDir()
	writeFiles(t, other, map[string]string{"package.json": `{"scripts":{"test":"npm run prep && vitest run"}}`})
	require.Error(t, prepareNodeModules(t.Context(), root, other, []string{"a.test.ts"}))
	linked, fresh := t.TempDir(), t.TempDir()
	require.NoError(t, os.Symlink(filepath.Join(scratch, "node_modules"), filepath.Join(linked, "node_modules")))
	writeFiles(t, fresh, map[string]string{"package.json": `{"scripts":{"test":"npm run prep && vitest run"}}`})
	require.Error(t, prepareNodeModules(t.Context(), linked, fresh, []string{"a.test.ts"}))
}

func TestVitestRunGuardSeparatesUnhandledErrors(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node required")
	}
	root := t.TempDir()
	guard, err := newVitestGuard(root)
	require.NoError(t, err)
	for _, tc := range []struct {
		events string
		ok     bool
	}{
		{"r.onTestRunEnd([{}], [], 'failed')", true},
		{"r.onTestRunEnd([{}], [Error('unhandled')], 'failed')", false},
		{"r.onTestRunEnd([{}], [], 'interrupted')", false},
		{"r.onTestRunEnd([], [], 'passed')", false},
		{"console.log('prepared')", false},
	} {
		js := "import { pathToFileURL } from 'node:url'; const {default:Guard}=await import(pathToFileURL(process.argv[1])); const r=new Guard(); " + tc.events
		data, err := exec.Command("node", "--input-type=module", "-e", js, guard.module).CombinedOutput()
		require.NoError(t, err, string(data))
		require.Equal(t, tc.ok, guard.clean(data), tc.events)
	}
}
