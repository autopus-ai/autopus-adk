package projctx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

const managedDoc = "# Notes a person wrote\n\nkeep this\n\n" + adapter.MarkerBegin + "\n# Autopus-ADK Harness\n" + adapter.MarkerEnd + "\n\n## After\n\nmore of theirs\n"

func read(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	require.NoError(t, err)
	return string(data)
}

// AC-9: Codex and OpenCode (AGENTS.md), Antigravity (GEMINI.md) and OMP
// (an alwaysApply rule) get the index from the start of a session. The
// person's text stays; a root document an adapter does not manage, or a
// block a person edited, is left alone; machine facts never reach a
// committed document.
func TestPlatforms_GetTheIndex(t *testing.T) {
	s := gitRepo(t, map[string]string{"AGENTS.md": managedDoc, "GEMINI.md": managedDoc, "CLAUDE.md": "# no markers\n",
		".omp/rules/autopus-x.md": "generated", ".gitignore": "/.claude/\n.omp/rules/\n"})
	_, err := s.Record([]Fact{proposal("fact-a", "", "a:1"), proposal("env-x", "env:X", EvidenceEnv+"X")}, SourceScan, scanOpts())
	require.NoError(t, err)
	for _, id := range []string{"fact-a", "env-x"} {
		_, err := s.Approve(id, AdmittedByPerson, day)
		require.NoError(t, err)
	}
	for _, doc := range []string{"AGENTS.md", "GEMINI.md"} {
		text := read(t, s.Root, doc)
		assert.Contains(t, text, "- [fact-a](.autopus/context/fact-a.md): Claim of fact-a.", doc)
		assert.NotContains(t, text, "env-x", "machine facts stay out of a committed document")
		assert.Contains(t, text, "keep this")
		assert.Contains(t, text, "more of theirs")
		assert.Less(t, strings.Index(text, adapter.MarkerEnd), strings.Index(text, contextBegin))
	}
	assert.Equal(t, "# no markers\n", read(t, s.Root, "CLAUDE.md"))
	omp := read(t, s.Root, OMPRuleFile)
	assert.True(t, strings.HasPrefix(omp, "---\ndescription:"))
	assert.Contains(t, omp, "alwaysApply: true")
	assert.Contains(t, omp, "fact-a")
	assert.Contains(t, omp, "env-x", "the OMP rule is ignored by git here, so machine lines may go in")
	assert.Equal(t, "generated", read(t, s.Root, ".omp/rules/autopus-x.md"))

	// A person edits the block in GEMINI.md: it is theirs from then on.
	edited := strings.Replace(read(t, s.Root, "GEMINI.md"), "Claim of fact-a.", "Claim of fact-a, as I read it.", 1)
	require.NoError(t, os.WriteFile(filepath.Join(s.Root, "GEMINI.md"), []byte(edited), 0o644))
	_, err = s.Reject("fact-a", day)
	require.NoError(t, err)
	assert.NotContains(t, read(t, s.Root, "AGENTS.md"), contextBegin, "the last fact gone, the block goes")
	assert.Equal(t, managedDoc, read(t, s.Root, "AGENTS.md"))
	assert.Equal(t, edited, read(t, s.Root, "GEMINI.md"))
}

// The Stop hook's sync never edits a committed root document.
func TestPlatforms_StopSyncLeavesRootDocs(t *testing.T) {
	s := gitRepo(t, map[string]string{"AGENTS.md": managedDoc,
		FactsDir + "/fact-a.md": "---\nid: fact-a\nclaim: A.\nscope: repo\nsource: person\nevidence: [x]\n---\n"})
	require.NoError(t, s.SyncRule(s.Root))
	assert.Equal(t, managedDoc, read(t, s.Root, "AGENTS.md"))
}

// F6: a fact approved before labels and root-document blocks existed gets
// both from an explicit refresh (list, check, auto update), not on a stop.
func TestRefresh_BringsOldFactsAlong(t *testing.T) {
	old := "---\nid: fact-a\nclaim: A.\nscope: repo\nsource: person\nevidence: [x]\n---\n"
	s := gitRepo(t, map[string]string{"AGENTS.md": managedDoc, FactsDir + "/fact-a.md": old})
	require.NoError(t, s.SyncRule(s.Root))
	assert.Equal(t, old, read(t, s.Root, FactsDir+"/fact-a.md"), "a stop changes no committed file")
	require.NoError(t, s.Refresh())
	assert.Contains(t, read(t, s.Root, FactsDir+"/fact-a.md"), "\nrung: inform")
	assert.Contains(t, read(t, s.Root, "AGENTS.md"), "- [fact-a](.autopus/context/fact-a.md): A.")
}

// F7, F8: a root document keeps its mode, and our block is still kept in
// step after the adapter's section is gone (the platform was removed).
func TestRootDocs_ModeAndOrphanBlock(t *testing.T) {
	s := gitRepo(t, map[string]string{"AGENTS.md": managedDoc, "GEMINI.md": managedDoc})
	require.NoError(t, os.Chmod(filepath.Join(s.Root, "AGENTS.md"), 0o664))
	_, err := s.Record([]Fact{proposal("fact-a", "", "a:1"), proposal("fact-b", "", "b:1")}, SourceScan, scanOpts())
	require.NoError(t, err)
	_, err = s.Approve("fact-a", AdmittedByPerson, day)
	require.NoError(t, err)
	info, err := os.Stat(filepath.Join(s.Root, "AGENTS.md"))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o664), info.Mode().Perm())

	gem := read(t, s.Root, "GEMINI.md")
	section := gem[strings.Index(gem, adapter.MarkerBegin) : strings.Index(gem, adapter.MarkerEnd)+len(adapter.MarkerEnd)]
	require.NoError(t, os.WriteFile(filepath.Join(s.Root, "GEMINI.md"), []byte(strings.Replace(gem, section, "", 1)), 0o644))
	_, err = s.Approve("fact-b", AdmittedByPerson, day)
	require.NoError(t, err)
	assert.Contains(t, read(t, s.Root, "GEMINI.md"), "fact-b", "the orphan block still follows the facts")
	for _, id := range []string{"fact-a", "fact-b"} {
		_, err = s.Reject(id, day)
		require.NoError(t, err)
	}
	assert.NotContains(t, read(t, s.Root, "GEMINI.md"), contextBegin, "and leaves with the last fact")
}
