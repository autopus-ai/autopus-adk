package cli_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/projctx"
)

// A project with an approved context fact gets the AUTOPUS:CONTEXT block in
// its adapter-managed root documents; a second `auto update` must still
// change nothing, the adapters' manifests included.
func TestStaleHookFixtures_SecondUpdateWithContextFactsChangesNothing(t *testing.T) {
	for _, ws := range staleHookRetractionWorkspaces {
		if ws.name != "W-codex" && ws.name != "W-agy" && ws.name != "W-oc1" {
			continue
		}
		t.Run(ws.name, func(t *testing.T) {
			gitPath, err := exec.LookPath("git")
			require.NoError(t, err)
			useStaleHookEnv(t, ws.opencode)
			// The context store needs git; only git joins the fixture's PATH.
			gitDir := t.TempDir()
			require.NoError(t, os.Symlink(gitPath, filepath.Join(gitDir, "git")))
			t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+gitDir)
			writeUserLevelClaudeSettings(t)
			root := copyStaleHookWorkspace(t, ws.name)
			for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "base"}} {
				cmd := exec.Command(gitPath, args...)
				cmd.Dir = root
				out, err := cmd.CombinedOutput()
				require.NoError(t, err, string(out))
			}
			store, err := projctx.Open(context.Background(), root)
			require.NoError(t, err)

			require.NoError(t, err)
			fact := projctx.Fact{ID: "integration-tests-need-a-tag", Claim: "Integration tests run only with -tags integration.",
				Evidence: []string{"Makefile:3"}, ObservedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)}
			_, err = store.Record([]projctx.Fact{fact}, projctx.SourcePerson, projctx.RecordParams{})
			require.NoError(t, err)
			_, err = store.Approve(fact.ID, projctx.AdmittedByPerson, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
			require.NoError(t, err)

			out, err := runStaleHookUpdate(t, root)
			require.NoError(t, err, out)
			doc := "AGENTS.md"
			if ws.name == "W-agy" {
				doc = "GEMINI.md"
			}
			data, err := os.ReadFile(filepath.Join(root, doc))
			require.NoError(t, err)
			require.True(t, strings.Contains(string(data), "AUTOPUS:CONTEXT:BEGIN"), "positive control: the context block is there")
			first, firstFiles := staleHookHash(t, root), staleHookFiles(t, root)

			out, err = runStaleHookUpdate(t, root)
			require.NoError(t, err, out)
			assert.Equal(t, first, staleHookHash(t, root), "H(w) after the second update")
			assert.Equal(t, firstFiles, staleHookFiles(t, root))
		})
	}
}
