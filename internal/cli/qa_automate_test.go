package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/qa/hunt"
	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
)

func runAutomationQA(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newQACmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestAutomateConfirmedRegression(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) { t.Helper(); require.NoError(t, harnessfb.WriteFile(root, name, []byte(body))) }
	findings := hunt.Dir + "/findings/bad-render/"
	write(findings+"finding.json", `{"schema":"autopus.qa.hunt.finding.v1","id":"bad-render","severity":"major","oracle":"invariant","title":"Broken page","steps":["load the page"],"expected":"welcome","actual":"blank"}`)
	write(findings+"repro.sh", "grep -q welcome page || exit 1\n")
	write("page", "blank")
	verify := func() {
		t.Helper()
		_, err := runAutomationQA(t, "hunt", "verify", "--dir", root)
		require.NoError(t, err)
	}
	verify()
	docPath := filepath.Join(root, "qa", "regressions", "hunt-bad-render.yaml")
	body, err := os.ReadFile(docPath)
	require.NoError(t, err)
	require.Contains(t, string(body), "load the page")
	require.NotContains(t, string(body), "grep -q")
	write("page", "welcome")
	verify()
	current, err := os.ReadFile(docPath)
	require.NoError(t, err)
	require.Equal(t, body, current)
	write("map.yaml", `bad-render:
  type: exec
  exec:
    argv: [python3, -c, "import sys; print(open(sys.argv[1]).read())", "$PROJECT/page"]
    expect: {stdout_contains: [welcome]}
`)
	convert := []string{"scenario", "automate", "--source", "hunt-bad-render.yaml", "--project-dir", root, "--map", filepath.Join(root, "map.yaml")}
	before, err := qaScope(context.Background(), root)
	require.NoError(t, err)
	_, err = runAutomationQA(t, convert...)
	require.NoError(t, err)
	doc, err := testscenario.LoadFile(docPath)
	require.NoError(t, err)
	require.Equal(t, "manual", doc.Cases[0].Automation.Type)
	_, err = runAutomationQA(t, append(convert, "--apply")...)
	require.NoError(t, err)
	after, err := qaScope(context.Background(), root)
	require.NoError(t, err)
	require.NotEqual(t, before, after)
	// Only checked-in QA definitions survive a fresh checkout. No finding,
	// historical proof, repro command or generated harness output is copied.
	fresh := t.TempDir()
	require.NoError(t, os.CopyFS(filepath.Join(fresh, "qa"), os.DirFS(filepath.Join(root, "qa"))))
	root = fresh
	write("page", "welcome")
	run := []string{"exec", "--all", "--project-dir", root, "--json"}
	out, err := runAutomationQA(t, run...)
	require.NoError(t, err, out)
	var report qaExecReport
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.Len(t, report.Cases, 1)
	require.Equal(t, "bad-render", report.Cases[0].ID)
	require.Equal(t, "passed", report.Cases[0].Status)
	write("page", "blank")
	out, err = runAutomationQA(t, run...)
	require.Error(t, err, out)
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.Len(t, report.Cases, 1)
	require.Equal(t, "failed", report.Cases[0].Status)
}
