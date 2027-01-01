package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// A named candidate is evidence only after the same defect triggers its
// assertion in an otherwise passing test.
func TestPlanBeforeWritingUsesFailureEvidence(t *testing.T) {
	dir := newManifestRepo(t, map[string]string{
		"go.mod":  "module example.org/rules\n\ngo 1.22\n",
		"rule.go": "package rules\nfunc Allows(n int) bool{return n>=3}\n",
		"rule_test.go": `package rules
import "testing"
func TestBoundary(t *testing.T){if !Allows(3){t.Fatal("minimum rejected")}}
func TestBelow(t *testing.T){if Allows(1){t.Fatal("too low")}}
func TestForm(t *testing.T){if !Allows(3){t.Fatal("minimum rejected on form")}}
`,
	}, nil)
	bad := filepath.Join(t.TempDir(), "broken.go")
	writeTestFile(t, filepath.Dir(bad), "broken.go", "package rules\nfunc Allows(n int) bool{return n>3}\n")
	t.Chdir(dir)
	check := func(args ...string) map[string]any {
		t.Helper()
		var stdout bytes.Buffer
		cmd := NewRootCmd()
		cmd.SetOut(&stdout)
		cmd.SetArgs(append([]string{"verify", "test-plan", "Allows", "--layer", "unit", "--json"}, args...))
		require.NoError(t, cmd.ExecuteContext(t.Context()))
		var report map[string]any
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &report))
		return report
	}
	find := check()
	require.Equal(t, "inspect", find["decision"])
	require.Contains(t, find["candidates"].([]any)[0].(map[string]any)["file"], "rule_test.go")
	flags := []string{"--overlay", "rule.go=" + bad, "--expect", "minimum rejected"}
	noMatch := check(append(flags, "--case", "unit:.:TestBelow")...)
	require.Equal(t, "add", noMatch["decision"])
	require.Equal(t, "unit", noMatch["layer"])
	proof := check(append(flags, "--case", "http:.:TestForm", "--case", "unit:.:TestBoundary")...)
	require.Equal(t, "reuse", proof["decision"])
	require.Equal(t, "unit:.:TestBoundary", proof["reuse"])
	require.Equal(t, []any{"http:.:TestForm"}, proof["overlap_candidates"])
	unknown := check(append(flags, "--case", "unit:.:TestMissing")...)
	require.Equal(t, "unverified", unknown["decision"])
}
