package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"

	"github.com/stretchr/testify/require"
)

func TestPostCIChecks(t *testing.T) {
	for _, tc := range []struct {
		head, checks string
		want         bool
	}{
		{"abc", `{"status":"COMPLETED","conclusion":"SUCCESS"},{"state":"SUCCESS"}`, true},
		{"def", `{"state":"SUCCESS"}`, false},
		{"abc", `{"state":"SUCCESS"},{"status":"IN_PROGRESS"}`, false},
		{"abc", `{"state":"SUCCESS"},{"status":"COMPLETED","conclusion":"FAILURE"}`, false},
		{"abc", `{"status":"COMPLETED","conclusion":"SKIPPED"}`, false},
		{"abc", "", false},
	} {
		data := fmt.Sprintf(`{"headRefOid":%q,"statusCheckRollup":[%s]}`, tc.head, tc.checks)
		require.Equal(t, tc.want, greenChecks([]byte(data), "abc"), data)
	}
}

func TestPostCIReviewDelivery(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX gh fixture")
	}
	dir := newStopRepo(t, "")
	reviewGitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	head := writeAndCommit(t, dir, "x.go", "package stopgate\n")
	putReview(t, dir, head, verdictPass)
	t.Chdir(dir)
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "gh"), []byte("#!/bin/sh\necho \"$CHECKS\"\n"), 0755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(harnessFeedbackEnv, "")
	t.Setenv("CHECKS", fmt.Sprintf(`{"headRefOid":"%s","statusCheckRollup":[{"state":"SUCCESS"}]}`, head))
	old := launchProposals
	t.Cleanup(func() { launchProposals = old })
	runs := 0
	launchProposals = func(string) { runs++ }
	for _, id := range []string{"one", "two", "three"} {
		_, code := checkReview(t, dir)
		require.Equal(t, 0, code)
		require.Zero(t, runs)
		data := fmt.Sprintf(`{"session_id":"%s","end":"%s","review_findings":[{"file":"x.go","line":2,"class":"symptom-fix"}]}`, id, time.Now().UTC().Format(time.RFC3339))
		require.NoError(t, harnessfb.WritePrivateFile(dir, harnessfb.SessionsDir+"/"+id+".json", []byte(data)))
	}
	_, code := checkReview(t, dir)
	require.Equal(t, 0, code)
	require.Equal(t, 1, runs)
	t.Setenv("CHECKS", fmt.Sprintf(`{"headRefOid":"%s","statusCheckRollup":[{"state":"PENDING"}]}`, head))
	_, code = checkReview(t, dir)
	require.Equal(t, 0, code)
	require.Equal(t, 1, runs)
}
