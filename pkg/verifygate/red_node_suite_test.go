package verifygate

import (
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRedNodeSuiteReportsOnlyExecutedAssertions(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node required")
	}
	root := t.TempDir()
	pkg := `{"scripts":{"test":"vitest run","test:node-suites":"node --test --test-concurrency=1 'checks/**/*.test.mjs'"}}`
	writeFiles(t, root, map[string]string{"package.json": pkg})
	files := []string{"checks/a.test.mjs", "ui.test.ts"}
	suite, rest := nodeProjectAt(root).nativeSuite(".", files)
	require.Equal(t, []string{"ui.test.ts"}, rest)
	require.Equal(t, []string{"checks/a.test.mjs"}, suite.files)
	for _, tc := range []struct {
		body string
		want RedVerdict
	}{
		{"test('ok',()=>assert.equal(1,1))", RedPassesBefore},
		{"describe('suite',()=>it('ok',()=>assert.equal(1,1)))", RedPassesBefore},
		{"describe('suite',()=>it('bad',()=>assert.equal(1,2)))", RedProven},
		{"describe('suite',()=>{after(()=>{throw Error('cleanup')});it('ok',()=>{})})", RedUnavailable},
		{"test('wrong',()=>assert.equal(1,2))", RedProven},
		{"test('error',()=>{throw Error('wrong')})", RedUnavailable},
		{"test.skip('skipped',()=>assert.fail())", RedUnavailable},
		{"", RedUnavailable},
	} {
		writeFiles(t, root, map[string]string{files[0]: "import test,{describe,it,after} from 'node:test'; import assert from 'node:assert/strict'; " + tc.body})
		got, detail := suite.replay(t.Context(), time.Minute)
		require.Equal(t, tc.want, got, "%s: %s", tc.body, detail)
	}
}

func TestMixedRunnerPlanTargetsOnlyDeclaredNodeTests(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"package.json":      `{"scripts":{"test":"npm run patch && vitest run","test:node-suites":"node --test 'checks/**/*.test.mjs'"}}`,
		"checks/a.test.mjs": "", "checks/b.test.mjs": "", "view.test.ts": "", "other.test.mjs": "",
	})
	steps := Plan(root, []string{"checks/a.test.mjs", "view.test.ts", "other.test.mjs"})
	require.Len(t, steps, 2)
	require.Equal(t, []string{"node", "--test", "./checks/a.test.mjs"}, steps[1].Argv)
	require.Len(t, Plan(root, []string{"view.test.ts", "other.test.mjs"}), 1)
}
