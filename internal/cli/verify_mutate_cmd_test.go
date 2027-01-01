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

	"github.com/insajin/autopus-adk/pkg/harnessfb"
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

func TestVerifyMutateCmd_TestValueLinksFailuresToOutcomes(t *testing.T) {
	dir := newStopRepo(t, "package stopgate\nfunc Add(a, b int) int { return b + a }\n")
	require.NoError(t, harnessfb.WriteFile(dir, "sample_test.go", []byte(`package stopgate
import "testing"
func TestSum(t *testing.T) { if Add(1,3) != 4 { t.Fatal("sum") } }
func TestZero(t *testing.T) { if Add(0,0) != 0 { t.Fatal("zero") } }
`)))
	var result struct {
		Outcomes []struct{ File string }
		Value    struct {
			Complete bool
			Tests    []struct {
				Test, Baseline           string
				Detected, Missed, Unique []int
			}
		} `json:"test_value"`
	}
	out := runVerifyCmd(t, dir, "mutate", "--test-value", "--json")
	require.NoError(t, json.Unmarshal([]byte(out), &result))
	require.True(t, result.Value.Complete, out)
	require.NotEmpty(t, result.Outcomes)
	assert.Equal(t, "add.go", result.Outcomes[0].File)
	require.Len(t, result.Value.Tests, 2)
	sum, zero := result.Value.Tests[0], result.Value.Tests[1]
	assert.Equal(t, "stopgate.TestSum", sum.Test)
	assert.Equal(t, "pass", sum.Baseline)
	assert.Contains(t, sum.Detected, 1)
	assert.Contains(t, sum.Unique, 1)
	assert.Equal(t, "stopgate.TestZero", zero.Test)
	assert.Contains(t, zero.Missed, 1)
}

func TestVerifyMutateCmd_CompareExisting(t *testing.T) {
	dir := newStopRepo(t, "package stopgate\nfunc Add(a,b int) int { return b+a }\n")
	require.NoError(t, harnessfb.WriteFile(dir, "extra_test.go", []byte(`package stopgate
import "testing"
func TestSame(t *testing.T) { if Add(3,4)!=7 { t.Fatal("sum") } }
`)))
	var report struct {
		Value struct {
			Tests []struct {
				Test, Origin string
				Candidate    bool `json:"review_candidate"`
			}
		} `json:"test_value"`
	}
	out := runVerifyCmd(t, dir, "mutate", "--compare-existing", "--json")
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.Len(t, report.Value.Tests, 2, out)
	require.Equal(t, "stopgate.TestSame", report.Value.Tests[1].Test)
	require.Equal(t, "new", report.Value.Tests[1].Origin)
	require.True(t, report.Value.Tests[1].Candidate)
}
