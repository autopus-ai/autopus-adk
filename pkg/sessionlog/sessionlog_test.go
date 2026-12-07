package sessionlog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Lines in the shape each agent writes (checked against real transcripts:
// Claude Code 2.1, Codex rollout files, omp 18).
const (
	claudeLines = `{"type":"user","sessionId":"c1","cwd":"/work/app","timestamp":"2026-12-01T10:00:00Z","message":{"role":"user","content":"배포 체크리스트 deploy-checklist 확인해줘"}}
{"type":"assistant","sessionId":"c1","cwd":"/work/app","timestamp":"2026-12-01T10:00:05Z","message":{"role":"assistant","content":[{"type":"text","text":"migration 먼저 봅니다"},{"type":"tool_use","name":"Bash","input":{"command":"curl -H 'Authorization: Bearer abcdefghijklmnopqrstuvwx123456' https://api.example.com"}}]}}
{"type":"user","sessionId":"c1","timestamp":"2026-12-01T10:00:06Z","message":{"role":"user","content":[{"type":"tool_result","content":"key sk-ant-api03-EXAMPLESECRET found"}]}}
{"type":"summary","summary":"not an entry"}
`
	codexLines = `{"type":"session_meta","timestamp":"2026-12-02T09:00:00Z","payload":{"id":"x1","cwd":"/work/svc"}}
{"type":"response_item","timestamp":"2026-12-02T09:00:01Z","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"run the migration"}]}}
{"type":"response_item","timestamp":"2026-12-02T09:00:02Z","payload":{"type":"function_call","name":"exec_command","arguments":"{\"cmd\":\"go test ./...\"}"}}
{"type":"response_item","timestamp":"2026-12-02T09:00:03Z","payload":{"type":"reasoning","summary":[]}}
`
	ompLines = `{"type":"session","id":"o1","cwd":"/work/app/sub","timestamp":"2026-12-03T08:00:00Z"}
{"type":"message","timestamp":"2026-12-03T08:00:01Z","message":{"role":"assistant","content":[{"type":"thinking","thinking":"hidden"},{"type":"text","text":"omp says hello"},{"type":"toolCall","name":"bash","arguments":{"command":"ls"}}]}}
{"type":"message","timestamp":"2026-12-03T08:00:02Z","message":{"role":"toolResult","content":[{"type":"text","text":"README.md"}]}}
`
)

type fixture struct {
	t     *testing.T
	roots []TranscriptDir
	ix    *SessionIndex
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	base := t.TempDir()
	f := &fixture{t: t, roots: []TranscriptDir{
		{Source: Claude, Dir: filepath.Join(base, "claude")},
		{Source: Codex, Dir: filepath.Join(base, "codex")},
		{Source: OMP, Dir: filepath.Join(base, "omp")},
	}}
	f.write(Claude, "proj/c1.jsonl", claudeLines)
	f.write(Codex, "2026/12/02/rollout-x1.jsonl", codexLines)
	f.write(OMP, "proj/o1.jsonl", ompLines)
	ix, err := Open(filepath.Join(base, "index"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = ix.Close() })
	f.ix = ix
	return f
}

func (f *fixture) path(src Source, rel string) string {
	for _, r := range f.roots {
		if r.Source == src {
			return filepath.Join(r.Dir, rel)
		}
	}
	return ""
}

func (f *fixture) write(src Source, rel, body string) {
	p := f.path(src, rel)
	require.NoError(f.t, os.MkdirAll(filepath.Dir(p), 0o700))
	require.NoError(f.t, os.WriteFile(p, []byte(body), 0o600))
}

func (f *fixture) search(q Query) []SessionHit {
	f.t.Helper()
	_, err := f.ix.Refresh(f.t.Context(), f.roots)
	require.NoError(f.t, err)
	hits, err := f.ix.Search(q)
	require.NoError(f.t, err)
	return hits
}

func sessions(hits []SessionHit) []string {
	var out []string
	for _, h := range hits {
		out = append(out, string(h.Source)+":"+h.Session)
	}
	return out
}

func TestSearch_FindsEachSourceOnlyWhereTheTermIs(t *testing.T) {
	f := newFixture(t)
	assert.Equal(t, []string{"claude:c1"}, sessions(f.search(Query{Terms: []string{"deploy-checklist"}})))
	assert.Equal(t, []string{"codex:rollout-x1"}, sessions(f.search(Query{Terms: []string{"go test"}})))
	assert.Equal(t, []string{"omp:o1"}, sessions(f.search(Query{Terms: []string{"omp says"}})))
	// Reasoning and thinking blocks are not indexed.
	assert.Empty(t, f.search(Query{Terms: []string{"hidden"}}))
}

// Substring matching as grep does: inside Korean words and identifiers, and
// for terms shorter than a trigram.
func TestSearch_MatchesInsideWordsAndShortTerms(t *testing.T) {
	f := newFixture(t)
	assert.Len(t, f.search(Query{Terms: []string{"체크리"}}), 1)
	assert.Len(t, f.search(Query{Terms: []string{"배포"}}), 1)
	assert.Len(t, f.search(Query{Terms: []string{"DEPLOY", "확인"}}), 1)
	assert.Empty(t, f.search(Query{Terms: []string{"deploy", "zzz"}}))
}

func TestSearch_RedactsBeforeIndexing(t *testing.T) {
	f := newFixture(t)
	hits := f.search(Query{Terms: []string{"curl"}})
	require.Len(t, hits, 1)
	assert.Contains(t, hits[0].Snippet, "[REDACTED_SECRET]")
	assert.NotContains(t, hits[0].Snippet, "abcdefghijklmnopqrstuvwx123456")
	// The secret itself is not searchable: it was never stored.
	assert.Empty(t, f.search(Query{Terms: []string{"sk-ant-api03-EXAMPLESECRET"}}))
	assert.Empty(t, f.search(Query{Terms: []string{"EXAMPLESECRET"}}))
	// The control: the same line's other words are.
	assert.Len(t, f.search(Query{Terms: []string{"found"}}), 1)
}

func TestSearch_Filters(t *testing.T) {
	f := newFixture(t)
	assert.Equal(t, []string{"codex:rollout-x1", "claude:c1"}, sessions(f.search(Query{Terms: []string{"migration"}})))
	assert.Equal(t, []string{"codex:rollout-x1"}, sessions(f.search(Query{Terms: []string{"migration"}, Sources: []Source{Codex}})))
	assert.Equal(t, []string{"claude:c1"}, sessions(f.search(Query{Terms: []string{"migration"}, Session: "c"})))
	assert.Equal(t, []string{"codex:rollout-x1"}, sessions(f.search(Query{Terms: []string{"migration"}, NotSession: "c1"})))
	assert.Equal(t, []string{"codex:rollout-x1"}, sessions(f.search(Query{Terms: []string{"migration"}, Since: "2026-12-02T00:00:00Z"})))
	assert.Equal(t, []string{"claude:c1"}, sessions(f.search(Query{Terms: []string{"migration"}, Kinds: []string{KindAssistant}})))
	// --here: the session's own directory and below, not a sibling with the same prefix.
	assert.Equal(t, []string{"omp:o1", "claude:c1"}, sessions(f.search(Query{Terms: []string{"o"}, CwdPrefix: "/work/app", Kinds: []string{KindAssistant}})))
	assert.Empty(t, f.search(Query{Terms: []string{"migration"}, CwdPrefix: "/work/ap"}))
}

// A line still being written is left for the next refresh; appended lines
// are found without any other step; a rewritten file is read again.
func TestRefresh_IsIncremental(t *testing.T) {
	f := newFixture(t)
	p := f.path(Claude, "proj/c1.jsonl")
	f.search(Query{Terms: []string{"x"}})
	partial := `{"type":"user","sessionId":"c1","timestamp":"2026-12-04T00:00:00Z","message":{"role":"user","content":"fresh-marker-123"}}`
	file, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	_, err = file.WriteString(partial)
	require.NoError(t, err)
	assert.Empty(t, f.search(Query{Terms: []string{"fresh-marker-123"}}))
	_, err = file.WriteString("\n")
	require.NoError(t, err)
	require.NoError(t, file.Close())
	hits := f.search(Query{Terms: []string{"fresh-marker-123"}})
	require.Len(t, hits, 1)
	assert.Equal(t, 5, hits[0].Line)
	// Nothing is indexed twice.
	assert.Len(t, f.search(Query{Terms: []string{"deploy-checklist"}}), 1)

	f.write(Claude, "proj/c1.jsonl", `{"type":"user","sessionId":"c1","timestamp":"2026-12-05T00:00:00Z","message":{"role":"user","content":"rewritten"}}`+"\n")
	assert.Len(t, f.search(Query{Terms: []string{"rewritten"}}), 1)
	assert.Empty(t, f.search(Query{Terms: []string{"deploy-checklist"}}))
}

func TestRefresh_ReportsMissingRootsAndKeepsTheRest(t *testing.T) {
	f := newFixture(t)
	require.NoError(t, os.RemoveAll(f.roots[2].Dir))
	st, err := f.ix.Refresh(t.Context(), f.roots)
	require.NoError(t, err)
	require.Len(t, st.Missing, 1)
	assert.Equal(t, OMP, st.Missing[0].Source)
	assert.Len(t, f.search(Query{Terms: []string{"deploy-checklist"}}), 1)
	// An empty directory is reported the same way.
	require.NoError(t, os.MkdirAll(f.roots[2].Dir, 0o700))
	st, err = f.ix.Refresh(t.Context(), f.roots)
	require.NoError(t, err)
	require.Len(t, st.Missing, 1)
	assert.Equal(t, OMP, st.Missing[0].Source)
}

func TestAround_PrintsNeighboursOfOneSession(t *testing.T) {
	f := newFixture(t)
	f.search(Query{Terms: []string{"x"}})
	hits, err := f.ix.Around("c1", 2, 1)
	require.NoError(t, err)
	var lines []int
	for _, h := range hits {
		lines = append(lines, h.Line)
	}
	assert.Equal(t, []int{1, 2, 2, 3}, lines)
	assert.True(t, strings.Contains(hits[2].Snippet, "[REDACTED_SECRET]"))
}

// Sub-agent sidechains and the content a Write call carried are not
// indexed; the Write call's path is.
func TestRefresh_SkipsSidechainsAndFileContent(t *testing.T) {
	f := newFixture(t)
	f.write(Claude, "proj/c1/subagents/agent-a.jsonl", strings.ReplaceAll(claudeLines, "deploy-checklist", "sidechain-only"))
	f.write(Claude, "proj/c2.jsonl", `{"type":"assistant","sessionId":"c2","timestamp":"2026-12-05T00:00:00Z","message":{"content":[{"type":"tool_use","name":"Write","input":{"file_path":"/w/notes.md","content":"body-of-the-file"}}]}}`+"\n")
	assert.Empty(t, f.search(Query{Terms: []string{"sidechain-only"}}))
	assert.Empty(t, f.search(Query{Terms: []string{"body-of-the-file"}}))
	hits := f.search(Query{Terms: []string{"notes.md"}})
	require.Len(t, hits, 1)
	assert.Equal(t, "Write /w/notes.md", hits[0].Snippet)
	// Codex keeps its shell command under cmd.
	assert.Equal(t, "exec_command go test ./...", f.search(Query{Terms: []string{"go test"}})[0].Snippet)
}

func TestSearch_NeedsATerm(t *testing.T) {
	f := newFixture(t)
	_, err := f.ix.Search(Query{})
	assert.Error(t, err)
}
