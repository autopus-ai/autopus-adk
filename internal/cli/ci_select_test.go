package cli

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCISelectShadow(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q")
	writeFile(t, dir, "src/price.ts", "export const price = 2\n")
	writeFile(t, dir, "test/price.test.ts", "import {price} from '../src/price'\n")
	writeFile(t, dir, "test/other.test.ts", "export {}\n")
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-qm", "base")
	t.Chdir(dir)
	writeFile(t, dir, ".autopus/observed.json", `{"commit":"`+reviewGitT(t, dir, "rev-parse", "HEAD")+`","complete":true,"tests":[{"id":"price","file":"test/price.test.ts","status":"pass"},{"id":"other","file":"test/other.test.ts","status":"pass"}]}`)
	run := func(failed bool, args ...string) string {
		t.Helper()
		cmd := newCISelectCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(args)
		err := cmd.Execute()
		if failed {
			require.ErrorContains(t, err, "missed")
		} else {
			require.NoError(t, err, out.String())
		}
		return out.String()
	}
	recorded := run(false, "record", "--observations", ".autopus/observed.json")
	writeFile(t, dir, ".autopus/index.json", recorded)
	writeFile(t, dir, "src/price.ts", "export const price = 3\n")
	gitRun(t, dir, "add", "src/price.ts")
	gitRun(t, dir, "commit", "-qm", "price")
	writeFile(t, dir, ".autopus/results.json", `{"commit":"`+reviewGitT(t, dir, "rev-parse", "HEAD")+`","complete":true,"tests":[{"id":"price","status":"pass"},{"id":"other","status":"fail"}]}`)
	out := run(true, "--index", ".autopus/index.json", "--base", "HEAD^", "--results", ".autopus/results.json", "--json")
	var report struct {
		Selected     []string `json:"selected"`
		Missed       []string `json:"missed_failures"`
		FullRequired bool     `json:"full_suite_required"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.Equal(t, []string{"price"}, report.Selected)
	require.Equal(t, []string{"other"}, report.Missed)
	require.True(t, report.FullRequired)
}
