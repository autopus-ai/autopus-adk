package live_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Run with NODE_PATH pointing at a project with Playwright and its Chromium
// installation. The page deliberately exposes credentials in form values.
func TestLiveBrowserInteraction(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("requires Node")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	probe := exec.CommandContext(ctx, node, "-e", `
let pw
try { pw = require('@playwright/test') } catch { pw = require('playwright/test') }
pw.chromium.launch().then(browser => browser.close())`)
	if output, err := probe.CombinedOutput(); err != nil {
		t.Skipf("requires Playwright and Chromium: %s", output)
	}
	var outsideHits atomic.Int32
	outside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		outsideHits.Add(1)
		fmt.Fprint(w, "external")
	}))
	defer outside.Close()
	// Verify the external host can record a hit before exercising the guard.
	control, err := outside.Client().Get(outside.URL + "/control")
	require.NoError(t, err)
	require.NoError(t, control.Body.Close())
	require.Equal(t, int32(1), outsideHits.Swap(0))
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/start":
			fmt.Fprintf(w, `<!doctype html><title>Counter [1]</title>
<label>Name<input value="secret-in-form"></label>
<label>Consent<input type=checkbox></label>
<label>Color<select><option>Red</option><option>Blue</option></select></label>
<button onclick="submitForm()">Save</button>
<script>
console.error('secret-in-console');
fetch('/jump').catch(() => {});
function submitForm() {
 if (document.querySelector('input').value === 'Alice' &&
 document.querySelector('[type=checkbox]').checked && document.querySelector('select').value === 'Blue') {
 history.pushState(null, '', '/saved?token=secret-in-url');
 document.body.innerHTML = '<h1>Saved [1]</h1>';
 }
}
</script><img src="%s/image">`, outside.URL)
		case "/jump":
			http.Redirect(w, r, outside.URL+"/redirect", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer app.Close()
	script, err := os.ReadFile("browser.cjs")
	require.NoError(t, err)
	dir := t.TempDir()
	cmd := exec.CommandContext(ctx, node, "-e", string(script), app.URL, "/start", dir)
	const steps = `{"fill":{"label":"Name","value":"Alice"}}
{"press":{"key":"Tab"}}
{"check":{"label":"Consent"}}
{"select":{"label":"Color","option":"Blue"}}
{"expect_title":"[1]"}
{"click":{"role":"button","name":"Save","exact":true}}
{"wait_url":"/saved"}
{"expect_url":"/saved"}
{"expect_role":{"role":"heading","name":"Saved [1]"}}
{"expect_text":"Saved [1]"}
{"expect_count":{"role":"heading","count":1}}
{"expect_count":{"role":"heading","count":2}}
`
	cmd.Stdin = strings.NewReader(steps)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	require.NoError(t, err, "%s", stderr.String())
	require.NotContains(t, string(out), "secret-in-")
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	require.Len(t, lines, 1+strings.Count(steps, "\n"), "%s", out)
	for i, line := range lines {
		var step struct {
			Path, DOM, Screenshot, Error  string
			ConsoleErrors, FailedRequests int
			AssertionFailed               bool
		}
		require.NoError(t, json.Unmarshal(line, &step))
		if i == len(lines)-1 {
			require.True(t, step.AssertionFailed, "%s", line)
			require.NotEmpty(t, step.Error)
			continue
		}
		require.Empty(t, step.Error)
		if i == 0 {
			require.Contains(t, step.DOM, "Name")
			require.Contains(t, step.DOM, "Save")
			require.Positive(t, step.ConsoleErrors)
		}
		if i >= 6 {
			require.Equal(t, "/saved", step.Path)
			require.Contains(t, step.DOM, "Saved [1]")
			require.Positive(t, step.FailedRequests)
		}
		require.Equal(t, fmt.Sprintf("step-%d.png", i), step.Screenshot)
		raw, err := os.ReadFile(filepath.Join(dir, step.Screenshot))
		require.NoError(t, err)
		_, err = png.DecodeConfig(bytes.NewReader(raw))
		require.NoError(t, err)
	}
	require.Zero(t, outsideHits.Load())
}
