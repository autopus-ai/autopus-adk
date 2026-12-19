package cli

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/projctx"

	"github.com/stretchr/testify/require"
)

func TestHarnessFeedbackSources(t *testing.T) {
	harnessRepo(t)
	_, err := runAuto(t, "checklist", "record", "--source", "user", "--cause", "test:TestShared", "--resolution", "Use shared parser", "--pattern", "caller skipped validation", "--missed-by", "unit", "--when-path", "pkg/**", "--commit", "abc")
	require.NoError(t, err)
	out, err := runAuto(t, "learn", "feedback", "--json")
	require.NoError(t, err)
	require.Contains(t, out, "test:TestShared")
	require.Contains(t, out, "Use shared parser")
	require.Contains(t, out, "\"source\": \"user\"")
	_, err = runAuto(t, "checklist", "record", "--source", "user", "--pattern", "unsafe", "--missed-by", "unit", "--when-path", "pkg/**")
	require.Error(t, err)
}

func TestHarnessFeedbackGroupsEvidence(t *testing.T) {
	root := harnessRepo(t)
	git, err := harnessfb.GitDir(root)
	require.NoError(t, err)
	head := strings.Repeat("a", 40)
	r := feedbackRun{Head: head, Findings: []projctx.CITransition{{Failed: head, Key: "1/1", Cause: "test:Shared", State: "open"}}}
	require.NoError(t, r.save(git, "waiting", nil))
	_, err = runAuto(t, "checklist", "record", "--source", "user", "--cause", "test:Shared", "--resolution", "Reused owner", "--pattern", "Wrong fallback", "--missed-by", "test", "--when-path", "pkg/**", "--commit", head)
	require.NoError(t, err)
	rec := fmt.Sprintf(`{"session_id":"s","end":"%s","review_findings":[{"file":"pkg/a.go","line":1,"cause":"test:Shared","summary":"reproduced"},{"file":"pkg/a.go","line":3,"cause":"other","summary":"different"}]}`, time.Now().UTC().Format(time.RFC3339))
	require.NoError(t, harnessfb.WritePrivateFile(root, harnessfb.SessionsDir+"/s.json", []byte(rec)))
	got, err := feedbackCases(t.Context(), root, git, head, "harness")
	require.NoError(t, err)
	require.Len(t, got.Cases["test:Shared"], 3)
	require.Len(t, got.Cases["other"], 1)
	open, err := feedbackCases(t.Context(), root, git, head, "debt")
	require.NoError(t, err)
	require.Len(t, open.Cases["test:Shared"], 2)
}
