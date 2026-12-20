package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/experiment"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/stretchr/testify/require"
)

func TestTelemetryModelsExample(t *testing.T) {
	path := filepath.Join("..", "..", "docs", "examples", "model-comparison.json")
	run := func(flags ...string) string {
		cmd := newTelemetryCmd()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"models", "--input", path}, flags...))
		require.NoError(t, cmd.Execute())
		return out.String()
	}
	var report experiment.ModelReport
	require.NoError(t, json.Unmarshal([]byte(run("--json")), &report))
	require.True(t, report.Complete)
	require.Len(t, report.Rows, 4)
	require.Equal(t, 10., *report.Rows[3].Delta.Quality)
	require.Contains(t, run(), "quality_per_usd=")
}
func TestTelemetryModelsStrictInput(t *testing.T) {
	dir := t.TempDir()
	test := func(path string) error {
		cmd := newTelemetryModelsCmd()
		cmd.SetOut(io.Discard)
		cmd.SetArgs([]string{"--input", path})
		cmd.SilenceErrors = true
		cmd.SilenceUsage = true
		return cmd.Execute()
	}
	example, err := filepath.Abs("../../docs/examples/model-comparison.json")
	require.NoError(t, err)
	require.NoError(t, test(example))
	content, err := os.ReadFile(example)
	require.NoError(t, err)
	valid := string(content)
	for _, raw := range []string{
		strings.Replace(valid, `"quality":`, `"quality": 0, "quality":`, 1),
		strings.Replace(valid, `"quality":`, `"quality": 0, "Quality":`, 1),
		valid + " {}",
		strings.Replace(valid, "{", `{"unexpected":"PRIVATE-RAW",`, 1),
	} {
		require.NoError(t, harnessfb.WriteFile(dir, "invalid.json", []byte(raw)))
		err := test(filepath.Join(dir, "invalid.json"))
		require.Error(t, err)
		require.NotContains(t, err.Error(), "PRIVATE-RAW")
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(example, link); err != nil {
		t.Skip(err)
	}
	require.Error(t, test(link))
}

func TestTelemetryModelsPreserveCaseSensitiveMetadata(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "input.json")
	var input struct {
		Metadata map[string]int `json:"metadata"`
	}
	require.NoError(t, harnessfb.WriteFile(dir, "input.json", []byte(`{"metadata":{"A":1,"a":2}}`)))
	require.NoError(t, readTelemetryEvidence(file, &input))
	require.Equal(t, map[string]int{"A": 1, "a": 2}, input.Metadata)
	require.NoError(t, harnessfb.WriteFile(dir, "input.json", []byte(`{"metadata":{"A":1},"Metadata":{"a":2}}`)))
	require.Error(t, readTelemetryEvidence(file, &input))
}
