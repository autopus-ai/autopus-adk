package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runVerifyCmd runs `auto verify <args>` through the root command in dir.
func runVerifyCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	t.Chdir(dir)
	root := NewRootCmd()
	root.SetArgs(append([]string{"verify"}, args...))
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	require.NoError(t, root.Execute(), out.String())
	return out.String()
}

func TestVerifyMutateCmd_ReportsSurvivorsAndJSON(t *testing.T) {
	dir := newStopRepo(t, addCapped)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "runs_test.go"), []byte(addRunsTest), 0o644))
	text := runVerifyCmd(t, dir, "mutate", "--max", "3")
	assert.Contains(t, text, "add.go:4: flip comparison")
	assert.Contains(t, text, "Result: mutants survived (report only")

	var r struct {
		Status   string `json:"status"`
		Survived int    `json:"survived"`
		Capped   int    `json:"capped"`
	}
	require.NoError(t, json.Unmarshal([]byte(runVerifyCmd(t, dir, "mutate", "--json", "--max", "1")), &r))
	assert.Equal(t, "survivors", r.Status)
	assert.Positive(t, r.Capped, "--max 1 leaves the rest out")
}

func TestVerifyMutateCmd_UnknownBaseSaysSo(t *testing.T) {
	dir := newStopRepo(t, addCapped)
	assert.Contains(t, runVerifyCmd(t, dir, "mutate", "--base", "no-such-ref"), `base "no-such-ref" is not a commit`)
}

func TestVerifyHostileCmd_NoChangedCommand(t *testing.T) {
	dir := newStopRepo(t, addCapped) // a Go module without any cobra command
	text := runVerifyCmd(t, dir, "hostile")
	assert.True(t, strings.Contains(text, "no new or changed command"), text)
	assert.Contains(t, runVerifyCmd(t, dir, "hostile", "--base", "no-such-ref"), "not checked")
}
