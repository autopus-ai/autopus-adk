package hunt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
)

func TestCaptureOnlyConfirmedAndKeepFirstOracle(t *testing.T) {
	root := t.TempDir()
	secret := "sk-ant-" + "api03-" + strings.Repeat("example123", 5)
	f := Finding{Schema: FindingSchema, ID: "render", Title: "unexpected " + secret, Expected: "shows label", Actual: "empty", Severity: "major", Oracle: "invariant", Status: Flaky}
	require.NoError(t, CaptureRegression(root, f))
	files, err := testscenario.ActiveFiles(root)
	require.NoError(t, err)
	require.Empty(t, files)
	f.Status = Confirmed
	require.NoError(t, CaptureRegression(root, f))
	require.NoError(t, CaptureRegression(root, f))
	f.Expected = "changed"
	require.ErrorContains(t, CaptureRegression(root, f), "already exists")
	docs, err := testscenario.LoadDir(root)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	c := docs[0].Cases[0]
	require.Equal(t, "shows label", c.Then)
	require.Contains(t, c.Title, "unexpected")
	require.NotContains(t, c.Title, secret)
	require.Equal(t, "manual", c.Automation.Type)
}

func TestCaptureRefusesLinkedTargetAndParent(t *testing.T) {
	f := Finding{Schema: FindingSchema, ID: "render", Title: "wrong label", Expected: "shows label", Actual: "empty", Severity: "major", Oracle: "invariant", Status: Confirmed}
	for _, parent := range []bool{true, false} {
		root := t.TempDir()
		dest := filepath.Join(root, "qa", "regressions")
		if !parent {
			dest = filepath.Join(dest, "hunt-render.yaml")
		}
		require.NoError(t, os.MkdirAll(filepath.Dir(dest), 0755))
		require.NoError(t, os.Symlink(t.TempDir(), dest))
		require.Error(t, CaptureRegression(root, f))
	}
}
