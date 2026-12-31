package verifygate

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRedReplaysSurvivingTestsAfterDeletion(t *testing.T) {
	for _, staged := range []bool{false, true} {
		name := "worktree"
		if staged {
			name = "staged"
		}
		t.Run(name, func(t *testing.T) {
			dir := redRepo(t, map[string]string{"go.mod": redModule, "add.go": redAddBase, "deleted.go": "package redgate\n", "gone_test.go": redTestWeak}, map[string]string{"add.go": redAddFix})
			if staged {
				gitRun(t, dir, "rm", "-q", "gone_test.go", "deleted.go")
			} else {
				require.NoError(t, os.Remove(filepath.Join(dir, "gone_test.go")))
				require.NoError(t, os.Remove(filepath.Join(dir, "deleted.go")))
			}
			replay := func() RedResult {
				root, changed, ok := StopChanges(t.Context(), dir)
				require.True(t, ok)
				require.Contains(t, changed, "gone_test.go")
				require.Contains(t, changed, "deleted.go")
				return CheckRed(t.Context(), root, changed, time.Minute)
			}
			missing := replay()
			require.Equal(t, RedNoTest, missing.Verdict, missing.Detail)
			// The replacement uses the old test name. Keeping both in the scratch
			// tree would yield a compilation error instead of a behavioral result.
			writeFiles(t, dir, map[string]string{"new_test.go": redTestWeak})
			weak := replay()
			require.Equal(t, RedPassesBefore, weak.Verdict, weak.Detail)
			require.Equal(t, []string{"new_test.go"}, weak.Tests)
			writeFiles(t, dir, map[string]string{"new_test.go": redTestNew})
			strong := replay()
			require.Equal(t, RedProven, strong.Verdict, strong.Detail)
		})
	}
}
