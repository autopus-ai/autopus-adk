package verifygate

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRunNodeFailuresBeforeOutputTail(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node required")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"check.test.mjs": `import {test} from "node:test";
import assert from "node:assert/strict";
test("first failure", ()=>assert.fail("diagnostic"));
test("passes", ()=>{});
test("second failure", ()=>assert.fail("noise\n".repeat(80)));`})
	step := Step{Dir: dir, Name: "node --test", Argv: []string{"node", "--test", "check.test.mjs"}}
	f, skips := Run(t.Context(), []Step{step}, time.Minute)
	require.NotNil(t, f, "%v", skips)
	require.Contains(t, f.Reason, "first failure")
	require.Contains(t, f.Reason, "second failure")
	require.NotContains(t, f.Reason, "passes")
	require.NotContains(t, f.Reason, "diagnostic")
	require.Equal(t, 1, strings.Count(f.Reason, "first failure"))
}

func TestRunVitestFailureNames(t *testing.T) {
	header := "\033[41m FAIL \033[49m \033[2msrc/views/\033[22mInbox.test.tsx > Inbox > retries"
	credential := strings.Repeat("x", 24)
	log := header + "\n FAIL  src/Menu.test.ts > Menu > password=" + credential + "\n" + strings.Repeat("diagnostic\n", 80)
	step := Step{Dir: t.TempDir(), Name: "npm run test", Argv: []string{"sh", "-c", `printf %s "$1"; exit 1`, "sh", log}}
	f, skips := Run(t.Context(), []Step{step}, time.Minute)
	require.NotNil(t, f, "%v", skips)
	require.Contains(t, f.Reason, "Inbox.test.tsx > Inbox > retries")
	require.Contains(t, f.Reason, "Menu.test.ts > Menu")
	require.NotContains(t, f.Reason, credential)
	require.NotContains(t, f.Reason, "diagnostic")
}
