package cli

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// A person's assessment is tied to a real post-approval hit. A repeat
// decision corrects that sample without adding another one.
func TestHarnessAssess_OnlyVerifiedHitsCount(t *testing.T) {
	root := harnessRepo(t)
	t.Setenv(harnessFeedbackEnv, "")
	stubHarnessProviders(t, "survived")
	day := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	old := harnessNow
	harnessNow = func() time.Time { return day.Add(3 * 24 * time.Hour) }
	t.Cleanup(func() { harnessNow = old })
	tdir := t.TempDir()
	observe := func(i, secs int) {
		id := fmt.Sprintf("s%d", i)
		_, err := runAuto(t, "harness", "observe", "--session-id", id, "--transcript",
			transcriptAt(t, tdir, id, day.Add(time.Duration(i)*24*time.Hour), secs))
		require.NoError(t, err)
		t.Setenv(harnessFeedbackEnv, "")
	}
	for i := 0; i < 3; i++ {
		observe(i, 999)
	}
	_, err := runAuto(t, "harness", "approve", "HL-001")
	require.NoError(t, err)
	harnessNow = func() time.Time { return day.Add(12 * 24 * time.Hour) }
	for i := 4; i < 9; i++ {
		observe(i, 999)
	}
	observe(9, 100)
	report := func(extra ...string) map[string]any {
		out, err := runAuto(t, append([]string{"harness", "report", "--json"}, extra...)...)
		require.NoError(t, err)
		var data struct {
			Effects []map[string]any `json:"effects"`
		}
		require.NoError(t, json.Unmarshal([]byte(out), &data))
		require.Len(t, data.Effects, 1)
		return data.Effects[0]
	}
	e := report()
	assert.Contains(t, e, "false_positive_rate")
	assert.Nil(t, e["false_positive_rate"])
	assert.Equal(t, float64(0), e["assessed"])
	assert.Contains(t, fmt.Sprint(e["recommendations"]), "review_retirement")
	assess := func(id, verdict, evidence string) error {
		_, err := runAuto(t, "harness", "assess", "HL-001", "--session", id, "--verdict", verdict, "--evidence", evidence)
		return err
	}
	for _, id := range []string{"s1", "s9", "missing"} {
		require.Error(t, assess(id, "confirmed", "sample"))
	}
	require.Error(t, assess("s4", "maybe", "not checked"))
	require.Error(t, assess("s4", "false-positive", " "))
	require.NoError(t, assess("s4", "confirmed", "initial assessment"))
	require.NoError(t, assess("s4", "false-positive", "required independent review"))
	require.NoError(t, assess("s5", "confirmed", "same diff reviewed twice"))
	e = report()
	assert.Equal(t, float64(2), e["assessed"])
	assert.Equal(t, float64(1), e["false_positives"])
	assert.Equal(t, 0.5, e["false_positive_rate"])
	assert.Contains(t, fmt.Sprint(e["assessments"]), "required independent review")
	assert.Contains(t, fmt.Sprint(e["recommendations"]), "review_scope")
	assert.Equal(t, float64(4), e["after"].(map[string]any)["hits"])
	out, err := runAuto(t, "harness", "report")
	require.NoError(t, err)
	assert.Contains(t, out, "오탐 1/2")
	assert.Contains(t, out, "required independent review")
	assert.Contains(t, out, "4/6")
	other := report("--platform", "codex")
	assert.Equal(t, float64(0), other["assessed"])
	assert.Nil(t, other["after"].(map[string]any)["rate"])
	c, err := harnessfb.ApprovedCandidate(root, "HL-001")
	require.NoError(t, err)
	assert.Equal(t, harnessfb.StateApproved, c.State)
}
