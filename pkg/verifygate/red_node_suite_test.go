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
		got, detail, _ := suite.replayEvidence(t.Context(), time.Minute)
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

func TestRedNodeSuiteIdentifiesReviewableGaps(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node required")
	}
	root := t.TempDir()
	suite := nativeTests{dir: root, flags: []string{"--test"}, files: []string{"live.test.mjs", "other.test.mjs"}}
	writeFiles(t, root, map[string]string{
		"api.mjs":       "export const oldAPI=1",
		"live.test.mjs": "import test from 'node:test'; test('browser', {skip:'no Chrome'}, ()=>{})",
	})
	for _, tc := range []struct {
		name, body, reason string
	}{
		{"skip alone", "import test from 'node:test'; test('ok',()=>{})", "skip"},
		{"skip and assertion", "import test from 'node:test'; import assert from 'node:assert'; test('wrong',()=>assert.fail())", "skip"},
		{"entry missing export", "import {newAPI} from './api.mjs'", "load error: missing export"},
		{"missing module", "import {newAPI} from './missing.mjs'", ""},
		{"spoof", `console.error("SyntaxError: The requested module './api.mjs' does not provide an export named 'newAPI'"); process.exit(1)`, ""},
		{"throw", `throw new SyntaxError("The requested module './api.mjs' does not provide an export named 'newAPI'")`, ""},
		{"synthetic loader stack", `const e=new SyntaxError("The requested module './api.mjs' does not provide an export named 'newAPI'");
e.stack=import.meta.url+":1\nimport {newAPI} from './api.mjs'\n        ^^^^^^\nSyntaxError: "+e.message+
"\n    at #asyncInstantiate (node:internal/modules/esm/module_job:455:21)"; throw e`, ""},
		{"runtime", "import test from 'node:test'; test('error',()=>{throw Error('error')})", ""},
		{"todo", "import test from 'node:test'; test.todo('not yet')", ""},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeFiles(t, root, map[string]string{"other.test.mjs": tc.body})
			got, detail, reviewable := suite.replayEvidence(t.Context(), time.Minute)
			require.Equal(t, RedUnavailable, got)
			require.Equal(t, tc.reason != "", reviewable, detail)
			if reviewable {
				require.Contains(t, detail, tc.reason)
				require.Contains(t, detail, "live.test.mjs")
				if tc.reason == "load error: missing export" {
					require.Contains(t, detail, "other.test.mjs")
				}
			}
		})
	}
}
