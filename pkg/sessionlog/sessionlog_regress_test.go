package sessionlog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regressions found by the QA hunt on the first version.

func claudeResult(session, text string) string {
	b, _ := json.Marshal(map[string]any{"type": "user", "sessionId": session, "timestamp": "2026-12-06T00:00:00Z",
		"message": map[string]any{"content": []map[string]any{{"type": "tool_result", "content": text}}}})
	return string(b) + "\n"
}

// A credential that straddles the cut is recognized before the cut, and the
// cut word is dropped.
func TestRefresh_RedactsBeforeTheCut(t *testing.T) {
	token := "ghp_" + strings.Repeat("Q", 36)
	f := newFixture(t)
	straddle := strings.Repeat("a ", (maxPart-16)/2) + token + " tail"
	f.write(Claude, "proj/s9.jsonl", claudeResult("s9", straddle)+claudeResult("s9", "control "+token))
	assert.Empty(t, f.search(Query{Terms: []string{"ghp_QQQQ"}}))
	hits := f.search(Query{Terms: []string{"control"}})
	require.Len(t, hits, 1)
	assert.Contains(t, hits[0].Snippet, "[REDACTED_SECRET]")
}

func TestRefresh_FollowsASymlinkedRootAndDropsVanishedFiles(t *testing.T) {
	f := newFixture(t)
	real := f.roots[1].Dir
	link := filepath.Join(t.TempDir(), "sessions")
	require.NoError(t, os.Symlink(real, link))
	f.roots[1].Dir = link
	assert.Equal(t, []string{"codex:x1"}, sessions(f.search(Query{Terms: []string{"go test"}})))
	require.NoError(t, os.Remove(filepath.Join(real, "2026/12/02/rollout-x1.jsonl")))
	assert.Empty(t, f.search(Query{Terms: []string{"go test"}}))
}

func TestSearch_SessionIdsAndLogicalDirectories(t *testing.T) {
	f := newFixture(t)
	realDir := t.TempDir()
	logical := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(realDir, logical))
	f.write(OMP, "proj/o2.jsonl", strings.NewReplacer(`"cwd":"/work/app/sub"`, `"cwd":"`+logical+`"`, `"id":"o1"`, `"id":"o2"`).Replace(ompLines))
	resolved, err := filepath.EvalSymlinks(realDir)
	require.NoError(t, err)
	assert.Len(t, f.search(Query{Terms: []string{"omp says"}, CwdPrefixes: []string{resolved}}), 1)
	// Codex and omp are found by the id the transcript records, and still by file name.
	assert.Equal(t, []string{"codex:x1"}, sessions(f.search(Query{Terms: []string{"migration"}, Session: "x1"})))
	assert.Equal(t, []string{"codex:x1"}, sessions(f.search(Query{Terms: []string{"migration"}, Session: "rollout-x"})))
	assert.Equal(t, []string{"claude:c1"}, sessions(f.search(Query{Terms: []string{"migration"}, NotSession: "x1"})))
	hits, err := f.ix.Around("o1", 2, 0)
	require.NoError(t, err)
	require.Len(t, hits, 2)
	_, err = f.ix.Around("o", 2, 0) // o1 and o2: ambiguous at any line
	assert.ErrorContains(t, err, "matches 2 transcripts")
	_, err = f.ix.Around("o", 99, 0)
	assert.ErrorContains(t, err, "matches 2 transcripts")
}

func TestSearch_TermsMatchWhatTheIndexStores(t *testing.T) {
	f := newFixture(t)
	f.write(Claude, "proj/s7.jsonl", claudeResult("s7", "edited /Users/alice/proj/main.go and ÄÖ done"))
	assert.Len(t, f.search(Query{Terms: []string{"/Users/alice/proj/main.go"}}), 1)
	assert.Len(t, f.search(Query{Terms: []string{"äö"}}), 1)
	assert.Len(t, f.search(Query{Terms: []string{"ÄÖ"}}), 1)
	assert.Empty(t, f.search(Query{Terms: []string{"äx"}}))
}

func TestParse_CodexPatchesAndShellArrays(t *testing.T) {
	f := newFixture(t)
	f.write(Codex, "2026/12/03/rollout-x2.jsonl", `{"type":"session_meta","payload":{"id":"x2","cwd":"/w"}}
{"type":"response_item","timestamp":"2026-12-03T00:00:00Z","payload":{"type":"custom_tool_call","name":"apply_patch","input":"*** Begin Patch\n*** Add File: pkg/a.go\n+package-body-text\n*** End Patch"}}
{"type":"response_item","timestamp":"2026-12-03T00:00:01Z","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"bash\",\"-lc\",\"make lint-all\"]}"}}
`)
	assert.Len(t, f.search(Query{Terms: []string{"pkg/a.go"}}), 1)
	assert.Empty(t, f.search(Query{Terms: []string{"package-body-text"}}))
	assert.Len(t, f.search(Query{Terms: []string{"make lint-all"}}), 1)
}

func TestSearch_SinceKeepsFractionsOfTheBoundarySecond(t *testing.T) {
	f := newFixture(t)
	f.write(Claude, "proj/s8.jsonl", strings.Replace(claudeResult("s8", "fraction-entry"), "2026-12-06T00:00:00Z", "2026-12-06T00:00:00.500Z", 1))
	assert.Len(t, f.search(Query{Terms: []string{"fraction-entry"}, Since: "2026-12-06T00:00:00Z"}), 1)
	assert.Empty(t, f.search(Query{Terms: []string{"fraction-entry"}, Since: "2026-12-06T00:00:01Z"}))
}

func TestRefresh_RereadsASameSizeRewrite(t *testing.T) {
	f := newFixture(t)
	p := f.path(Claude, "proj/s6.jsonl")
	f.write(Claude, "proj/s6.jsonl", claudeResult("s6", "old-words"))
	assert.Len(t, f.search(Query{Terms: []string{"old-words"}}), 1)
	f.write(Claude, "proj/s6.jsonl", claudeResult("s6", "new-words"))
	later := time.Now().Add(time.Minute)
	require.NoError(t, os.Chtimes(p, later, later))
	assert.Empty(t, f.search(Query{Terms: []string{"old-words"}}))
	assert.Len(t, f.search(Query{Terms: []string{"new-words"}}), 1)
}

// Parallel first searches on an empty index directory all succeed.
func TestOpen_ParallelFirstRuns(t *testing.T) {
	f := newFixture(t)
	dir := filepath.Join(t.TempDir(), "fresh")
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ix, err := Open(t.Context(), dir)
			if err != nil {
				errs[i] = err
				return
			}
			defer func() { _ = ix.Close() }()
			_, errs[i] = ix.Refresh(t.Context(), f.roots)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		assert.NoError(t, err)
	}
}

// Regressions found by the independent review.

func TestRefresh_RedactsAJSONSecretAcrossTheCut(t *testing.T) {
	f := newFixture(t)
	pad := strings.Repeat("x ", (maxPart-14)/2)
	f.write(Claude, "proj/s5.jsonl", claudeResult("s5", pad+`{"password": "FAKEPASSWORDcorrecthorsebatterystaple42"}`))
	assert.Empty(t, f.search(Query{Terms: []string{"FAKEPASSWORDcorrect"}}))
}

func TestParse_OMPPlainContentAndTaskTranscripts(t *testing.T) {
	f := newFixture(t)
	f.write(OMP, "proj/o3.jsonl", `{"type":"session","id":"o3","cwd":"/w"}
{"type":"message","timestamp":"2026-12-03T09:00:00Z","message":{"role":"user","content":"plain-string-question"}}
`)
	f.write(OMP, "proj/o3/FixLint.jsonl", `{"type":"message","timestamp":"2026-12-03T09:00:01Z","message":{"role":"user","content":"task-only-words"}}
`)
	assert.Len(t, f.search(Query{Terms: []string{"plain-string-question"}}), 1)
	assert.Empty(t, f.search(Query{Terms: []string{"task-only-words"}}))
}

func TestOpen_RefusesALinkedDatabase(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "idx")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	victim := filepath.Join(t.TempDir(), "victim.db")
	require.NoError(t, os.WriteFile(victim, nil, 0o600))
	require.NoError(t, os.Symlink(victim, filepath.Join(dir, "sessions.db")))
	_, err := Open(t.Context(), dir)
	assert.ErrorContains(t, err, "not a regular file")
	info, err := os.Stat(victim)
	require.NoError(t, err)
	assert.Zero(t, info.Size())
	// The control: an ordinary directory opens.
	ix, err := Open(t.Context(), filepath.Join(t.TempDir(), "ok"))
	require.NoError(t, err)
	require.NoError(t, ix.Close())
}

// A rewrite that is not shorter (different content where reading stopped)
// is read again from the start, with the new session's directory.
func TestRefresh_RereadsALongerRewrite(t *testing.T) {
	f := newFixture(t)
	f.write(Claude, "proj/s4.jsonl", `{"type":"user","sessionId":"s4","cwd":"/old","timestamp":"2026-12-06T00:00:00Z","message":{"content":"first-version"}}`+"\n")
	assert.Len(t, f.search(Query{Terms: []string{"first-version"}}), 1)
	f.write(Claude, "proj/s4.jsonl", `{"type":"user","sessionId":"s4","cwd":"/new","timestamp":"2026-12-06T00:00:00Z","message":{"content":"second-version, now a good deal longer than before"}}`+"\n")
	assert.Empty(t, f.search(Query{Terms: []string{"first-version"}}))
	hits := f.search(Query{Terms: []string{"second-version"}, CwdPrefixes: []string{"/new"}})
	require.Len(t, hits, 1)
	assert.Equal(t, 1, hits[0].Line)
	// An append to it is still read incrementally.
	file, err := os.OpenFile(f.path(Claude, "proj/s4.jsonl"), os.O_APPEND|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	_, err = file.WriteString(`{"type":"user","sessionId":"s4","timestamp":"2026-12-06T00:00:01Z","message":{"content":"third-line"}}` + "\n")
	require.NoError(t, err)
	require.NoError(t, file.Close())
	hits = f.search(Query{Terms: []string{"third-line"}})
	require.Len(t, hits, 1)
	assert.Equal(t, 2, hits[0].Line)
	assert.Len(t, f.search(Query{Terms: []string{"second-version"}}), 1)
}
